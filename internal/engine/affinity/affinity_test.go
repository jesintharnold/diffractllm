package affinity

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"diffractllm/internal/core/errs"
	"diffractllm/internal/core/kinds"
	"diffractllm/internal/core/reqctx"
	"diffractllm/internal/credential"
	"diffractllm/internal/governance/vkey"
)

const session = "sess-1"

var pool = reqctx.NewDiffractLLMContextPool()

func newEngine() (*Engine, *Memory) {
	store := NewMemory()
	e := &Engine{store: store}
	e.cfg.Store(&Settings{Enabled: true, TTLSeconds: 3600})
	return e, store
}

func request(headers ...string) *reqctx.DiffractLLMContext {
	req := httptest.NewRequest(http.MethodPost, "/openai/v1/responses", nil)
	for i := 0; i < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	rctx := pool.Acquire(context.Background(), req, httptest.NewRecorder())
	rctx.RequestKind, rctx.VirtualKeyID, rctx.RequestedModel = kinds.ResponsesRequest, "vk-1", "openai/gpt-4.1"
	return rctx
}

func creds(ids ...string) map[kinds.Provider][]*credential.Credential {
	out := map[kinds.Provider][]*credential.Credential{}
	for _, id := range ids {
		out[kinds.ProviderOpenAI] = append(out[kinds.ProviderOpenAI], &credential.Credential{ID: id, Provider: kinds.ProviderOpenAI})
	}
	return out
}

// call runs one request: resolve, serve with the choice (or fallback), observe.
func call(e *Engine, rctx *reqctx.DiffractLLMContext, viable map[kinds.Provider][]*credential.Credential, status int) *credential.Credential {
	chosen := e.Resolve(rctx, &vkey.VirtualKey{}, viable)
	rctx.SelectedCredential, rctx.UpstreamStatus = chosen, status
	if chosen == nil {
		rctx.SelectedCredential = viable[kinds.ProviderOpenAI][0]
	}
	if status >= 400 {
		rctx.Error = &errs.DiffractLLMError{StatusCode: status}
	}
	e.Execute(rctx)
	return chosen
}

func TestSessionSource(t *testing.T) {
	tests := []struct {
		name            string
		headers         []string
		session, source string
	}{
		{"no header", nil, "", ""},
		{"ours", []string{"x-diffract-session-id", "a"}, "a", HeaderSession},
		{"claude code", []string{"x-claude-code-session-id", "a"}, "a", "X-Claude-Code-Session-Id"},
		{"opencode affinity", []string{"x-session-affinity", "a"}, "a", "X-Session-Affinity"},
		{"opencode", []string{"x-session-id", "a"}, "a", "X-Session-Id"},
		{"codex", []string{"session-id", "a", "thread-id", "b"}, "a", "Session-Id"},
		{"codex old", []string{"session_id", "a", "conversation_id", "b"}, "a", "Session_id"},
		{"codex thread", []string{"thread-id", "a"}, "a", "Thread-Id"},
		{"codex conversation", []string{"conversation_id", "a"}, "a", "Conversation_id"},
		{"ours wins", []string{"x-session-id", "b", "x-diffract-session-id", "a"}, "a", HeaderSession},
		{"ours invalid stops", []string{"x-diffract-session-id", "a b", "x-session-id", "b"}, "", ""},
		{"other invalid is skipped", []string{"x-session-affinity", "a b", "x-session-id", "b"}, "b", "X-Session-Id"},
		{"256 bytes", []string{"x-session-id", strings.Repeat("a", 256)}, strings.Repeat("a", 256), "X-Session-Id"},
		{"257 bytes", []string{"x-session-id", strings.Repeat("a", 257)}, "", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e, _ := newEngine()
			rctx := request(tc.headers...)
			chosen := e.Resolve(rctx, &vkey.VirtualKey{}, creds("a", "b"))
			assert.Equal(t, tc.session, rctx.Affinity.Session)
			assert.Equal(t, tc.source, rctx.Affinity.Source)
			assert.Equal(t, tc.session == "", chosen == nil)
			if tc.session == "" {
				assert.Equal(t, reqctx.AffinityNone, rctx.Affinity.Outcome)
			}
		})
	}
}

func TestAffinityOff(t *testing.T) {
	var none *Engine
	assert.Nil(t, none.Resolve(request(HeaderSession, session), &vkey.VirtualKey{}, creds("a")))

	e, store := newEngine()
	rctx := request(HeaderSession, session)
	rctx.RequestKind = kinds.ResponsesRetrieveRequest
	assert.Nil(t, call(e, rctx, creds("a"), 200))
	assert.Empty(t, rctx.Affinity.Outcome)

	e.cfg.Store(&Settings{TTLSeconds: 3600})
	rctx = request(HeaderSession, session)
	assert.Nil(t, call(e, rctx, creds("a"), 200))
	assert.Empty(t, rctx.Affinity.Outcome)
	assert.Empty(t, store.m)
}

func TestOptOut(t *testing.T) {
	for _, v := range []string{"off", "OFF", "false", "0"} {
		e, store := newEngine()
		rctx := request(HeaderSession, session, HeaderOptOut, v)
		assert.Nil(t, call(e, rctx, creds("a"), 200), v)
		assert.Equal(t, reqctx.AffinitySkipped, rctx.Affinity.Outcome, v)
		assert.Equal(t, reqctx.ReasonOptOut, rctx.Affinity.Reason, v)
		assert.Empty(t, store.m, v)
	}
	e, _ := newEngine()
	assert.NotNil(t, call(e, request(HeaderSession, session, HeaderOptOut, "on"), creds("a"), 200))
}

func TestSessionLifecycle(t *testing.T) {
	e, _ := newEngine()
	all := creds("a", "b", "c")
	step := func(viable map[kinds.Provider][]*credential.Credential, status int, want reqctx.AffinityOutcome, reason reqctx.AffinityReason) string {
		t.Helper()
		rctx := request(HeaderSession, session)
		chosen := call(e, rctx, viable, status)
		assert.Equal(t, want, rctx.Affinity.Outcome)
		assert.Equal(t, reason, rctx.Affinity.Reason)
		require.NotNil(t, chosen)
		return chosen.ID
	}

	first := step(all, 200, reqctx.AffinityNew, "")
	assert.Equal(t, first, step(all, 200, reqctx.AffinityHit, ""))
	assert.Equal(t, first, step(all, 400, reqctx.AffinityHit, ""), "a client error keeps the binding")
	assert.Equal(t, first, step(all, 429, reqctx.AffinityHit, ""), "the failing request itself used the binding")

	second := step(all, 200, reqctx.AffinityRebound, reqctx.ReasonUpstreamFailure)
	assert.NotEqual(t, first, second)
	assert.Equal(t, second, step(all, 200, reqctx.AffinityHit, ""))

	third := step(creds(first), 200, reqctx.AffinityRebound, reqctx.ReasonIneligible)
	assert.Equal(t, first, third)
	assert.Equal(t, first, step(all, 200, reqctx.AffinityHit, ""))
}

func TestOnlyCredentialFailed(t *testing.T) {
	e, _ := newEngine()
	call(e, request(HeaderSession, session), creds("a"), 500)
	rctx := request(HeaderSession, session)
	assert.Nil(t, call(e, rctx, creds("a"), 200), "every candidate is avoided: the normal pick runs")
	assert.Equal(t, reqctx.AffinityRebound, rctx.Affinity.Outcome)
}

func TestFailureClasses(t *testing.T) {
	code := func(c errs.ErrorCode) *errs.DiffractLLMError { return &errs.DiffractLLMError{Code: c} }
	tests := []struct {
		name   string
		status int
		err    *errs.DiffractLLMError
		moves  bool
	}{
		{"401", 401, code(""), true}, {"403", 403, code(""), true}, {"404", 404, code(""), true},
		{"408", 408, code(""), true}, {"429", 429, code(""), true}, {"503", 503, code(""), true},
		{"timeout", 0, code(errs.CodeUpstreamTimeout), true},
		{"unavailable", 0, code(errs.CodeUpstreamUnavailable), true},
		{"400", 400, code(""), false},
		{"client cancel", 200, code(errs.CodeClientCancelled), false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e, store := newEngine()
			call(e, request(HeaderSession, session), creds("a", "b"), 200)
			rctx := request(HeaderSession, session)
			rctx.SelectedCredential = e.Resolve(rctx, &vkey.VirtualKey{}, creds("a", "b"))
			rctx.UpstreamStatus, rctx.Error = tc.status, tc.err
			e.Execute(rctx)
			b, ok := store.Get(rctx.Affinity.Key, time.Now().Unix())
			require.True(t, ok)
			assert.Equal(t, tc.moves, b.CredentialID == "")
		})
	}
}

func TestPinned(t *testing.T) {
	e, store := newEngine()
	pinned := func(id string, status int) *reqctx.DiffractLLMContext {
		rctx := request(HeaderSession, session)
		rctx.RequestedCredentialID = id
		call(e, rctx, creds(id), status)
		assert.Equal(t, reqctx.AffinityPinned, rctx.Affinity.Outcome)
		return rctx
	}
	bound := func(k [16]byte) string {
		b, _ := store.Get(k, time.Now().Unix())
		return b.CredentialID
	}
	k := pinned("a", 200).Affinity.Key
	assert.Equal(t, "a", bound(k), "a pin binds a free session")
	pinned("b", 200)
	assert.Equal(t, "a", bound(k), "a pin never moves a session")
	pinned("a", 429)
	assert.Equal(t, "a", bound(k), "a pinned failure leaves the binding")
}

func TestTTL(t *testing.T) {
	for v, want := range map[string]int64{
		"": 3600, "1800": 1800, "30m": 1800, "2h": 7200, "1": 60, "999999": 86400, "0": 3600, "-5": 3600, "junk": 3600,
	} {
		e, store := newEngine()
		rctx := request(HeaderSession, session, HeaderTTL, v)
		call(e, rctx, creds("a"), 200)
		assert.InDelta(t, time.Now().Unix()+want, store.m[rctx.Affinity.Key].Expires, 2, "ttl %q", v)
	}
}

func TestKeySeparatesTenantModelAndSession(t *testing.T) {
	e, _ := newEngine()
	key := func(vk, model, s string) [16]byte {
		rctx := request(HeaderSession, s)
		rctx.VirtualKeyID, rctx.RequestedModel = vk, model
		e.Resolve(rctx, &vkey.VirtualKey{}, creds("a"))
		return rctx.Affinity.Key
	}
	base := key("vk", "m", "s")
	assert.Equal(t, base, key("vk", "m", "s"))
	for _, other := range [][16]byte{key("vk2", "m", "s"), key("vk", "m2", "s"), key("vk", "m", "s2"), key("vkm", "", "s")} {
		assert.NotEqual(t, base, other)
	}
}

func TestPlacementFollowsWeights(t *testing.T) {
	configs, err := vkey.CompileProviderConfigs(vkey.VKWeighted, []vkey.ProviderConfig{
		{Provider: kinds.ProviderOpenAI, AllowedModels: []string{"*"}, Weight: 0.7},
		{Provider: kinds.ProviderAzure, AllowedModels: []string{"*"}, Weight: 0.3},
	})
	require.NoError(t, err)
	vk := &vkey.VirtualKey{ProviderConfigs: configs}
	viable := creds("a", "b")
	viable[kinds.ProviderAzure] = []*credential.Credential{{ID: "az", Provider: kinds.ProviderAzure}}

	const n = 10_000
	got := map[string]int{}
	one, _ := newEngine()
	two, _ := newEngine()
	for i := range n {
		s := fmt.Sprintf("s-%d", i)
		c := one.Resolve(request(HeaderSession, s), vk, viable)
		got[c.ID]++
		require.Equal(t, c.ID, two.Resolve(request(HeaderSession, s), vk, viable).ID, "two pods agree")
	}
	assert.InDelta(t, 0.35, float64(got["a"])/n, 0.03)
	assert.InDelta(t, 0.35, float64(got["b"])/n, 0.03)
	assert.InDelta(t, 0.30, float64(got["az"])/n, 0.03)
}

func TestMemory(t *testing.T) {
	k := [16]byte{1}
	bind := func(id string, exp int64) Binding { return Binding{CredentialID: id, Expires: exp} }

	t.Run("first claim wins, the same credential extends, expiry frees", func(t *testing.T) {
		s := NewMemory()
		assert.True(t, s.Claim(k, bind("a", 100), 0))
		assert.True(t, s.Claim(k, bind("b", 200), 0))
		b, _ := s.Get(k, 0)
		assert.Equal(t, bind("a", 100), b)
		s.Claim(k, bind("a", 150), 0)
		_, ok := s.Get(k, 149)
		assert.True(t, ok)
		_, ok = s.Get(k, 150)
		assert.False(t, ok)
		s.Claim(k, bind("b", 300), 150)
		b, _ = s.Get(k, 150)
		assert.Equal(t, "b", b.CredentialID)
	})
	t.Run("a tombstone refuses its credential for 60 s only", func(t *testing.T) {
		s := NewMemory()
		s.Forget(k, "a", 0)
		s.Claim(k, bind("a", 500), 59)
		b, ok := s.Get(k, 59)
		assert.True(t, ok)
		assert.Equal(t, Binding{Avoid: "a", Expires: 60}, b)
		_, ok = s.Get(k, 60)
		assert.False(t, ok)
		s.Claim(k, bind("b", 500), 1)
		b, _ = s.Get(k, 1)
		assert.Equal(t, "b", b.CredentialID)
	})
	t.Run("a full table drops expired rows, then refuses", func(t *testing.T) {
		s := NewMemory()
		for i := range maxBindings {
			exp := int64(1000)
			if i == 0 {
				exp = 10
			}
			s.m[[16]byte{byte(i), byte(i >> 8), byte(i >> 16), 1}] = bind("a", exp)
		}
		assert.False(t, s.Claim([16]byte{15: 1}, bind("a", 1000), 5))
		assert.True(t, s.Claim([16]byte{15: 1}, bind("a", 1000), 10))
		assert.False(t, s.Claim([16]byte{15: 2}, bind("a", 1000), 10))
		assert.True(t, s.Claim([16]byte{15: 1}, bind("a", 2000), 10), "a bound session still extends")
	})
	t.Run("concurrent claims agree on one credential", func(t *testing.T) {
		s := NewMemory()
		var wg sync.WaitGroup
		for i := range 50 {
			wg.Go(func() {
				s.Claim(k, bind(fmt.Sprint(i), 100), 0)
				s.Get(k, 0)
			})
		}
		wg.Wait()
		first, _ := s.Get(k, 0)
		s.Claim(k, bind("late", 100), 0)
		again, _ := s.Get(k, 0)
		assert.Equal(t, first, again)
	})
}

func BenchmarkResolve(b *testing.B) {
	viable := creds("a", "b", "c")
	for name, headers := range map[string][]string{"no_session": nil, "hit": {HeaderSession, session}} {
		b.Run(name, func(b *testing.B) {
			e, _ := newEngine()
			call(e, request(headers...), viable, 200)
			rctx := request(headers...)
			vk := &vkey.VirtualKey{}
			b.ReportAllocs()
			for b.Loop() {
				rctx.Affinity = reqctx.Affinity{}
				e.Resolve(rctx, vk, viable)
			}
		})
	}
}
