package selection

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"diffractllm/internal/core/errs"
	"diffractllm/internal/core/kinds"
	"diffractllm/internal/core/reqctx"
	"diffractllm/internal/credential"
	"diffractllm/internal/engine/affinity"
	vkeypkg "diffractllm/internal/governance/vkey"
	"diffractllm/internal/settings"
)

const (
	gpt4o = "gpt-4o"
	vkID  = "vk-1"
)

func ptr[T any](v T) *T { return &v }

func chatKey(provider kinds.Provider, model string) kinds.CatalogKey {
	return kinds.CatalogKey{Provider: provider, ModelName: model, ModelType: kinds.ModelTypeChat}
}

func cred(id string, provider kinds.Provider) *credential.Credential {
	return &credential.Credential{
		ID: id, Provider: provider, Name: id, APIKey: "sk-test", Enabled: true,
		Endpoint: "https://example.test", AllowedModels: []string{"*"},
	}
}

// SelectionEngine takes the CredentialSource interface, so a test needs no
// plane: this returns whatever the case asks for, per provider.
type fakeSource struct {
	byProvider map[kinds.Provider][]*credential.Credential
	calls      []kinds.CatalogKey
}

func (f *fakeSource) Candidates(key kinds.CatalogKey) []*credential.Credential {
	f.calls = append(f.calls, key)
	return f.byProvider[key.Provider]
}

func source(creds ...*credential.Credential) *fakeSource {
	f := &fakeSource{byProvider: make(map[kinds.Provider][]*credential.Credential)}
	for _, c := range creds {
		f.byProvider[c.Provider] = append(f.byProvider[c.Provider], c)
	}
	return f
}

func vkey(lb vkeypkg.LBKind, configs ...vkeypkg.ProviderConfig) *vkeypkg.VirtualKey {
	compiled, err := vkeypkg.CompileProviderConfigs(vkeypkg.VKWeighted, configs)
	if err != nil {
		panic(err)
	}
	return &vkeypkg.VirtualKey{ID: vkID, LoadBalancer: lb, Mode: vkeypkg.VKWeighted, ProviderConfigs: compiled}
}

func pconfig(provider kinds.Provider, weight float32) vkeypkg.ProviderConfig {
	return vkeypkg.ProviderConfig{Provider: provider, AllowedModels: []string{"*"}, Weight: weight}
}

func rctxFor(key kinds.CatalogKey, vk *vkeypkg.VirtualKey) *reqctx.DiffractLLMContext {
	rc := reqctx.NewDiffractLLMContextPool().Acquire(context.Background(), nil, nil)
	rc.Modelkey = key
	if vk != nil {
		rc.VirtualKeyID = vk.ID
		rc.VirtualKeyPolicy = vk
	}
	return rc
}

func engine(t *testing.T, f *fakeSource) *SelectionEngine {
	t.Helper()
	return NewSelectionEngine(f, nil)
}

// ---------- Resolve: session affinity ----------

type affinityOn struct{}

func (affinityOn) GetSettingOverrides(string) ([]byte, error) {
	return []byte(`{"session_affinity":true}`), nil
}
func (affinityOn) SaveSettingOverrides(string, []byte) error { return nil }
func (affinityOn) DeleteSettingOverrides(string) error       { return nil }

func resolveSession(t *testing.T, se *SelectionEngine, vk *vkeypkg.VirtualKey, session string) *reqctx.DiffractLLMContext {
	t.Helper()
	rc := rctxFor(chatKey("", gpt4o), vk)
	rc.Request, rc.Writer = httptest.NewRequest(http.MethodPost, "/", nil), httptest.NewRecorder()
	rc.Request.Header.Set(affinity.HeaderSession, session)
	rc.RequestKind, rc.RequestedModel = kinds.ChatRequest, gpt4o
	_, derr := se.Resolve(rc)
	require.Nil(t, derr)
	rc.UpstreamStatus = http.StatusOK
	se.affinity.Execute(rc)
	return rc
}

func TestResolveKeepsASessionAcrossProviders(t *testing.T) {
	aff, err := affinity.New(affinity.NewMemory(), settings.NewRegistry(affinityOn{}))
	require.NoError(t, err)
	se := NewSelectionEngine(source(cred("a", kinds.ProviderOpenAI), cred("b", kinds.ProviderOpenAI), cred("az", kinds.ProviderAzure)), aff)
	vk := vkey(vkeypkg.LBRoundRobin, pconfig(kinds.ProviderOpenAI, 0.5), pconfig(kinds.ProviderAzure, 0.5))

	seen := map[kinds.Provider]bool{}
	for _, session := range []string{"s1", "s2", "s3", "s4", "s5", "s6", "s7", "s8", "s9", "s10", "s11", "s12"} {
		first := resolveSession(t, se, vk, session)
		assert.Equal(t, first.SelectedCredential.Provider, first.Modelkey.Provider)
		seen[first.Modelkey.Provider] = true
		for range 5 {
			next := resolveSession(t, se, vk, session)
			assert.Equal(t, reqctx.AffinityHit, next.Affinity.Outcome)
			assert.Equal(t, first.SelectedCredential.ID, next.SelectedCredential.ID)
		}
	}
	assert.Len(t, seen, 2, "sessions spread over both providers")
}

func TestResolveSkipsAProviderThatBlocksTheModel(t *testing.T) {
	aff, err := affinity.New(affinity.NewMemory(), settings.NewRegistry(affinityOn{}))
	require.NoError(t, err)
	creds := source(cred("oa", kinds.ProviderOpenAI), cred("az", kinds.ProviderAzure))
	se := NewSelectionEngine(creds, aff)

	blocked := pconfig(kinds.ProviderAzure, 1)
	blocked.BlockedModels = []string{gpt4o}
	before := vkey(vkeypkg.LBRoundRobin, pconfig(kinds.ProviderOpenAI, 0), pconfig(kinds.ProviderAzure, 1))
	after := vkey(vkeypkg.LBRoundRobin, pconfig(kinds.ProviderOpenAI, 0), blocked)

	require.Equal(t, "az", resolveSession(t, se, before, "s1").SelectedCredential.ID)
	assert.Equal(t, "oa", resolveSession(t, se, after, "s1").SelectedCredential.ID, "old session")
	assert.Equal(t, "oa", resolveSession(t, se, after, "s2").SelectedCredential.ID, "new session")

	_, derr := engine(t, creds).Resolve(pinned(chatKey("", gpt4o), after, "az", kinds.ChatRequest))
	require.NotNil(t, derr)
	assert.Equal(t, http.StatusBadRequest, derr.StatusCode, "pinned credential")
}

// ---------- Resolve: rejections ----------

func TestResolveRejections(t *testing.T) {
	full := vkey(vkeypkg.LBRoundRobin, pconfig(kinds.ProviderOpenAI, 1))

	tests := []struct {
		name     string
		rctx     func() *reqctx.DiffractLLMContext
		wantCode int
	}{
		{
			name:     "nil context",
			rctx:     func() *reqctx.DiffractLLMContext { return nil },
			wantCode: http.StatusUnauthorized,
		},
		{
			name: "no virtual key id",
			rctx: func() *reqctx.DiffractLLMContext {
				rc := rctxFor(chatKey(kinds.ProviderOpenAI, gpt4o), full)
				rc.VirtualKeyID = ""
				return rc
			},
			wantCode: http.StatusUnauthorized,
		},
		{
			name: "no policy",
			rctx: func() *reqctx.DiffractLLMContext {
				rc := rctxFor(chatKey(kinds.ProviderOpenAI, gpt4o), nil)
				rc.VirtualKeyID = vkID
				return rc
			},
			wantCode: http.StatusUnauthorized,
		},
		{
			name: "policy with no provider configs",
			rctx: func() *reqctx.DiffractLLMContext {
				return rctxFor(chatKey(kinds.ProviderOpenAI, gpt4o), &vkeypkg.VirtualKey{ID: vkID})
			},
			wantCode: http.StatusUnauthorized,
		},
		{
			name: "no model name",
			rctx: func() *reqctx.DiffractLLMContext {
				return rctxFor(kinds.CatalogKey{Provider: kinds.ProviderOpenAI}, full)
			},
			wantCode: http.StatusBadRequest,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, derr := engine(t, source(cred("a", kinds.ProviderOpenAI))).Resolve(tc.rctx())
			require.NotNil(t, derr)
			assert.Equal(t, tc.wantCode, derr.StatusCode)
		})
	}
}

// ---------- Resolve: explicit provider ----------

func TestResolveExplicit(t *testing.T) {
	f := source(cred("a", kinds.ProviderOpenAI))
	rc := rctxFor(chatKey(kinds.ProviderOpenAI, gpt4o), vkey(vkeypkg.LBRoundRobin, pconfig(kinds.ProviderOpenAI, 1)))

	got, derr := engine(t, f).Resolve(rc)
	require.Nil(t, derr)
	require.NotNil(t, got)
	assert.Equal(t, "a", got.ID)

	assert.Same(t, got, rc.SelectedCredential, "commit must publish the choice on the context")
	assert.Equal(t, kinds.ProviderOpenAI, rc.Modelkey.Provider)

	require.Len(t, f.calls, 1, "an explicit provider asks the plane once")
	assert.Equal(t, kinds.ProviderOpenAI, f.calls[0].Provider)
}

// A provider the client named but the key does not carry is 403, not 503: the
// difference is "you may not" against "nothing is up".
func TestResolveExplicitProviderNotOnTheKey(t *testing.T) {
	f := source(cred("a", kinds.ProviderAzure))
	rc := rctxFor(chatKey(kinds.ProviderAzure, gpt4o), vkey(vkeypkg.LBRoundRobin, pconfig(kinds.ProviderOpenAI, 1)))

	_, derr := engine(t, f).Resolve(rc)
	require.NotNil(t, derr)
	assert.Equal(t, http.StatusForbidden, derr.StatusCode)
	assert.Empty(t, f.calls, "the plane must not be consulted for a provider the key lacks")
}

func TestResolveExplicitNoCandidates(t *testing.T) {
	rc := rctxFor(chatKey(kinds.ProviderOpenAI, gpt4o), vkey(vkeypkg.LBRoundRobin, pconfig(kinds.ProviderOpenAI, 1)))

	_, derr := engine(t, source()).Resolve(rc)
	require.NotNil(t, derr)
	assert.Equal(t, http.StatusServiceUnavailable, derr.StatusCode)
	assert.Nil(t, rc.SelectedCredential, "a failed resolve must not commit")
}

// ---------- Resolve: weighted ----------

func TestResolveWeightedPicksAViableProvider(t *testing.T) {
	f := source(cred("openai-1", kinds.ProviderOpenAI), cred("azure-1", kinds.ProviderAzure))
	vk := vkey(vkeypkg.LBRoundRobin, pconfig(kinds.ProviderOpenAI, 0.5), pconfig(kinds.ProviderAzure, 0.5))
	rc := rctxFor(kinds.CatalogKey{ModelName: gpt4o, ModelType: kinds.ModelTypeChat}, vk)

	got, derr := engine(t, f).Resolve(rc)
	require.Nil(t, derr)
	require.NotNil(t, got)

	assert.Contains(t, []kinds.Provider{kinds.ProviderOpenAI, kinds.ProviderAzure}, got.Provider)
	assert.Equal(t, got.Provider, rc.Modelkey.Provider, "the chosen provider must land on the key")
	assert.Len(t, f.calls, 2, "every configured provider is probed")
}

// A provider with no live credential is dropped before weighting, so a zero
// weight on the only viable provider still resolves.
func TestResolveWeightedSkipsProvidersWithNoCandidates(t *testing.T) {
	f := source(cred("azure-1", kinds.ProviderAzure))
	vk := vkey(vkeypkg.LBRoundRobin, pconfig(kinds.ProviderOpenAI, 1), pconfig(kinds.ProviderAzure, 0))
	rc := rctxFor(kinds.CatalogKey{ModelName: gpt4o, ModelType: kinds.ModelTypeChat}, vk)

	got, derr := engine(t, f).Resolve(rc)
	require.Nil(t, derr)
	require.NotNil(t, got)
	assert.Equal(t, "azure-1", got.ID)
	assert.Equal(t, kinds.ProviderAzure, rc.Modelkey.Provider)
}

func TestResolveWeightedNoViableProvider(t *testing.T) {
	vk := vkey(vkeypkg.LBRoundRobin, pconfig(kinds.ProviderOpenAI, 0.5), pconfig(kinds.ProviderAzure, 0.5))
	rc := rctxFor(kinds.CatalogKey{ModelName: gpt4o, ModelType: kinds.ModelTypeChat}, vk)

	_, derr := engine(t, source()).Resolve(rc)
	require.NotNil(t, derr)
	assert.Equal(t, http.StatusServiceUnavailable, derr.StatusCode)
}

// The probe carries the model and type from the request but the provider from
// the key's config - that is what makes a bare model name routable.
func TestResolveWeightedProbeKeys(t *testing.T) {
	f := source(cred("openai-1", kinds.ProviderOpenAI))
	vk := vkey(vkeypkg.LBRoundRobin, pconfig(kinds.ProviderOpenAI, 0.5), pconfig(kinds.ProviderAzure, 0.5))
	rc := rctxFor(kinds.CatalogKey{ModelName: gpt4o, ModelType: kinds.ModelTypeEmbedding}, vk)

	_, derr := engine(t, f).Resolve(rc)
	require.Nil(t, derr)

	require.Len(t, f.calls, 2)
	for _, call := range f.calls {
		assert.Equal(t, gpt4o, call.ModelName)
		assert.Equal(t, kinds.ModelTypeEmbedding, call.ModelType)
	}
}

// Weight decides the share. With 0/1 the zero-weight provider never wins, which
// is the only weighting claim a test can make without being flaky.
func TestResolveWeightedRespectsAZeroWeight(t *testing.T) {
	f := source(cred("openai-1", kinds.ProviderOpenAI), cred("azure-1", kinds.ProviderAzure))
	vk := vkey(vkeypkg.LBRoundRobin, pconfig(kinds.ProviderOpenAI, 0), pconfig(kinds.ProviderAzure, 1))

	for range 200 {
		rc := rctxFor(kinds.CatalogKey{ModelName: gpt4o, ModelType: kinds.ModelTypeChat}, vk)
		got, derr := engine(t, f).Resolve(rc)
		require.Nil(t, derr)
		require.Equal(t, kinds.ProviderAzure, got.Provider)
	}
}

// A 50/50 split over 400 draws must land near the middle. The bounds are wide
// because selection is random, but they still reject a distribution that
// ignores weight - 399/1 would pass a "both were seen" assertion.
func TestResolveWeightedDistributionIsBounded(t *testing.T) {
	f := source(cred("openai-1", kinds.ProviderOpenAI), cred("azure-1", kinds.ProviderAzure))
	vk := vkey(vkeypkg.LBRoundRobin, pconfig(kinds.ProviderOpenAI, 0.5), pconfig(kinds.ProviderAzure, 0.5))
	se := engine(t, f)

	const draws = 400
	seen := make(map[kinds.Provider]int)
	for range draws {
		rc := rctxFor(kinds.CatalogKey{ModelName: gpt4o, ModelType: kinds.ModelTypeChat}, vk)
		got, derr := se.Resolve(rc)
		require.Nil(t, derr)
		seen[got.Provider]++
	}

	require.Equal(t, draws, seen[kinds.ProviderOpenAI]+seen[kinds.ProviderAzure])
	for _, provider := range []kinds.Provider{kinds.ProviderOpenAI, kinds.ProviderAzure} {
		assert.Greater(t, seen[provider], 120, "%s is starved: %v", provider, seen)
		assert.Less(t, seen[provider], 280, "%s is over-selected: %v", provider, seen)
	}
}

// A 90/10 split must be visibly skewed, so weight is actually applied rather
// than the providers being picked uniformly.
func TestResolveWeightedHonoursTheRatio(t *testing.T) {
	f := source(cred("openai-1", kinds.ProviderOpenAI), cred("azure-1", kinds.ProviderAzure))
	vk := vkey(vkeypkg.LBRoundRobin, pconfig(kinds.ProviderOpenAI, 0.9), pconfig(kinds.ProviderAzure, 0.1))
	se := engine(t, f)

	const draws = 400
	seen := make(map[kinds.Provider]int)
	for range draws {
		rc := rctxFor(kinds.CatalogKey{ModelName: gpt4o, ModelType: kinds.ModelTypeChat}, vk)
		got, derr := se.Resolve(rc)
		require.Nil(t, derr)
		seen[got.Provider]++
	}

	assert.Greater(t, seen[kinds.ProviderOpenAI], 300, "the 0.9 provider must dominate: %v", seen)
	assert.Less(t, seen[kinds.ProviderAzure], 100, "the 0.1 provider must stay rare: %v", seen)
}

// An explicit provider is a pin, not a preference. If it has no live credential
// the request fails even though another configured provider could serve it.
func TestResolveExplicitNeverFallsBack(t *testing.T) {
	f := source(cred("azure-1", kinds.ProviderAzure))
	vk := vkey(vkeypkg.LBRoundRobin, pconfig(kinds.ProviderOpenAI, 0.5), pconfig(kinds.ProviderAzure, 0.5))
	rc := rctxFor(chatKey(kinds.ProviderOpenAI, gpt4o), vk)

	_, derr := engine(t, f).Resolve(rc)
	require.NotNil(t, derr)
	assert.Equal(t, errs.CodeNoHealthyBackends, derr.Code)
	assert.Equal(t, http.StatusServiceUnavailable, derr.StatusCode)
	assert.Nil(t, rc.SelectedCredential, "azure must not be substituted for the pinned provider")

	require.Len(t, f.calls, 1, "only the pinned provider is probed")
	assert.Equal(t, kinds.ProviderOpenAI, f.calls[0].Provider)
}

// The error names the model that could not be served, so an operator can tell
// which key/model pair is dark.
func TestResolveNoCandidatesNamesTheModel(t *testing.T) {
	vk := vkey(vkeypkg.LBRoundRobin, pconfig(kinds.ProviderOpenAI, 1))

	explicit := rctxFor(chatKey(kinds.ProviderOpenAI, gpt4o), vk)
	_, derr := engine(t, source()).Resolve(explicit)
	require.NotNil(t, derr)
	assert.Contains(t, derr.Message, gpt4o)
	assert.Equal(t, "openai/"+gpt4o, derr.Backend, "the explicit path reports provider/model")

	weighted := rctxFor(kinds.CatalogKey{ModelName: gpt4o, ModelType: kinds.ModelTypeChat}, vk)
	_, derr = engine(t, source()).Resolve(weighted)
	require.NotNil(t, derr)
	assert.Equal(t, gpt4o, derr.Backend, "the weighted path has no provider yet, so it reports the model")
}

// ---------- Resolve: pinned credential ----------

// The pin wins over round robin and over the provider weights, in both modes, and a pin that does not fit is a
// client error, never a fallback.
func TestResolvePinned(t *testing.T) {
	f := source(cred("a", kinds.ProviderOpenAI), cred("b", kinds.ProviderOpenAI), cred("az", kinds.ProviderAzure))
	weighted := vkey(vkeypkg.LBRoundRobin, pconfig(kinds.ProviderOpenAI, 1), pconfig(kinds.ProviderAzure, 0))
	se := engine(t, f)

	for range 3 {
		for _, key := range []kinds.CatalogKey{chatKey("", gpt4o), chatKey(kinds.ProviderOpenAI, gpt4o)} {
			rc := pinned(key, weighted, "b", kinds.ResponsesRequest)
			got, derr := se.Resolve(rc)
			require.Nil(t, derr)
			assert.Equal(t, "b", got.ID)
			assert.Equal(t, kinds.ProviderOpenAI, rc.Modelkey.Provider)
		}
	}

	rc := pinned(chatKey("", gpt4o), weighted, "az", kinds.ResponsesRequest)
	got, derr := se.Resolve(rc)
	require.Nil(t, derr)
	assert.Equal(t, "az", got.ID, "a zero-weight provider is chosen when its credential is pinned")
	assert.Equal(t, kinds.ProviderAzure, rc.Modelkey.Provider)

	openaiOnly := vkey(vkeypkg.LBRoundRobin, pconfig(kinds.ProviderOpenAI, 1))
	for name, tc := range map[string]struct {
		rc   *reqctx.DiffractLLMContext
		code int
	}{
		"unknown id":              {pinned(chatKey("", gpt4o), openaiOnly, "nope", kinds.ResponsesRequest), http.StatusBadRequest},
		"provider not on key":     {pinned(chatKey("", gpt4o), openaiOnly, "az", kinds.ResponsesRequest), http.StatusBadRequest},
		"explicit other provider": {pinned(chatKey(kinds.ProviderOpenAI, gpt4o), weighted, "az", kinds.ResponsesRequest), http.StatusBadRequest},
	} {
		_, derr := se.Resolve(tc.rc)
		require.NotNil(t, derr, name)
		assert.Equal(t, tc.code, derr.StatusCode, name)
		assert.Equal(t, reqctx.HeaderCredentialID, *derr.Parameter, name)
		assert.Nil(t, tc.rc.SelectedCredential, name)
	}
}

// A call on a stored response has no model; it resolves only by its pin, through the same pick.
func TestResolvePinnedWithoutAModel(t *testing.T) {
	f := source(cred("a", kinds.ProviderOpenAI), cred("b", kinds.ProviderOpenAI))
	vk := vkey(vkeypkg.LBRoundRobin, pconfig(kinds.ProviderOpenAI, 1))
	se := engine(t, f)

	rc := pinned(kinds.CatalogKey{}, vk, "b", kinds.ResponsesRetrieveRequest)
	got, derr := se.Resolve(rc)
	require.Nil(t, derr)
	assert.Equal(t, "b", got.ID)
	assert.Equal(t, kinds.ProviderOpenAI, rc.Modelkey.Provider)

	for name, id := range map[string]string{"no pin": "", "unknown": "nope"} {
		_, derr := se.Resolve(pinned(kinds.CatalogKey{}, vk, id, kinds.ResponsesDeleteRequest))
		require.NotNil(t, derr, name)
		assert.Equal(t, http.StatusBadRequest, derr.StatusCode, name)
		assert.Equal(t, reqctx.HeaderCredentialID, *derr.Parameter, name)
	}

	_, derr = se.Resolve(pinned(kinds.CatalogKey{}, vk, "a", kinds.ResponsesRequest))
	require.NotNil(t, derr, "a create still needs a model")
	assert.Equal(t, "model", *derr.Parameter)
}

func pinned(key kinds.CatalogKey, vk *vkeypkg.VirtualKey, credentialID string, kind kinds.RequestKind) *reqctx.DiffractLLMContext {
	rc := rctxFor(key, vk)
	rc.RequestKind = kind
	rc.RequestedCredentialID = credentialID
	return rc
}

// ---------- selector fallback ----------

// Only round robin is implemented. An unimplemented kind must fall back rather
// than return a nil selector and panic.
func TestUnimplementedLoadBalancerFallsBackToRoundRobin(t *testing.T) {
	f := source(cred("a", kinds.ProviderOpenAI))
	se := engine(t, f)

	for _, lb := range []vkeypkg.LBKind{vkeypkg.LBLeastConnection, vkeypkg.LBLatencyBased, vkeypkg.LBKind(99)} {
		rc := rctxFor(chatKey(kinds.ProviderOpenAI, gpt4o), vkey(lb, pconfig(kinds.ProviderOpenAI, 1)))
		got, derr := se.Resolve(rc)
		require.Nil(t, derr, lb.String())
		assert.Equal(t, "a", got.ID)
	}

	assert.Same(t, se.selectors[vkeypkg.LBRoundRobin], se.kind(vkeypkg.LBKind(99)))
}

// ---------- round robin ----------

func TestRoundRobinRotates(t *testing.T) {
	rr := newRoundRobin()
	creds := []*credential.Credential{
		cred("a", kinds.ProviderOpenAI), cred("b", kinds.ProviderOpenAI), cred("c", kinds.ProviderOpenAI),
	}
	key := chatKey(kinds.ProviderOpenAI, gpt4o)

	seen := make(map[string]int)
	for range 30 {
		seen[rr.Pick(key, creds).ID]++
	}
	assert.Equal(t, map[string]int{"a": 10, "b": 10, "c": 10}, seen)
}

func TestRoundRobinEdgeCases(t *testing.T) {
	rr := newRoundRobin()
	key := chatKey(kinds.ProviderOpenAI, gpt4o)

	assert.Nil(t, rr.Pick(key, nil))
	assert.Nil(t, rr.Pick(key, []*credential.Credential{}))

	only := cred("a", kinds.ProviderOpenAI)
	assert.Same(t, only, rr.Pick(key, []*credential.Credential{only}))
	assert.Same(t, only, rr.Pick(key, []*credential.Credential{only}), "a single credential needs no cursor")
}

// Cursors are per CatalogKey, so two models do not share a rotation.
func TestRoundRobinCursorIsPerKey(t *testing.T) {
	rr := newRoundRobin()
	creds := []*credential.Credential{cred("a", kinds.ProviderOpenAI), cred("b", kinds.ProviderOpenAI)}

	first := rr.Pick(chatKey(kinds.ProviderOpenAI, gpt4o), creds)
	other := rr.Pick(chatKey(kinds.ProviderOpenAI, "gpt-4o-mini"), creds)
	assert.Equal(t, first.ID, other.ID, "a fresh key starts its own cursor")

	assert.NotEqual(t, first.ID, rr.Pick(chatKey(kinds.ProviderOpenAI, gpt4o), creds).ID)
}

func TestRoundRobinIsConcurrencySafe(t *testing.T) {
	rr := newRoundRobin()
	creds := []*credential.Credential{cred("a", kinds.ProviderOpenAI), cred("b", kinds.ProviderOpenAI)}
	key := chatKey(kinds.ProviderOpenAI, gpt4o)

	done := make(chan struct{})
	for range 8 {
		go func() {
			for range 200 {
				require.NotNil(t, rr.Pick(key, creds))
			}
			done <- struct{}{}
		}()
	}
	for range 8 {
		<-done
	}
}
