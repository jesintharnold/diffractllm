package governance

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"diffractllm/internal/core/errs"
	"diffractllm/internal/core/kinds"
	"diffractllm/internal/core/reqctx"
	"diffractllm/internal/governance/vkey"
)

// ---------- fixtures (copied from hooks_test.go: ValidatevKeyAuth is a governance method) ----------

const (
	hModel  = "gpt-4o"
	hClient = "client-1"
	hBudget = "budget-1"
)

func hptr[T any](v T) *T { return &v }

func hKey(id, key string, opts ...func(*vkey.VirtualKey)) *vkey.VirtualKey {
	compiled, err := vkey.CompileProviderConfigs(vkey.VKDirect, []vkey.ProviderConfig{
		{Provider: kinds.ProviderOpenAI, AllowedModels: []string{"*"}},
	})
	if err != nil {
		panic(err)
	}
	vk := &vkey.VirtualKey{
		ID: id, Key: key, ClientID: hClient, BudgetID: hBudget,
		IsActive: true, Mode: vkey.VKDirect, LoadBalancer: vkey.LBRoundRobin,
		ProviderConfigs: compiled,
	}
	for _, opt := range opts {
		opt(vk)
	}
	return vk
}

func hConfigs(mode vkey.VKMode, configs ...vkey.ProviderConfig) func(*vkey.VirtualKey) {
	return func(vk *vkey.VirtualKey) {
		compiled, err := vkey.CompileProviderConfigs(mode, configs)
		if err != nil {
			panic(err)
		}
		vk.Mode = mode
		vk.ProviderConfigs = compiled
	}
}

func hKeys(t *testing.T, keys ...*vkey.VirtualKey) *vkey.VirtualkeyCache {
	t.Helper()
	kc := &vkey.VirtualkeyCache{}
	kc.LoadVirtualKeys(keys)
	return kc
}

func hRctx(t *testing.T, headers map[string]string) *reqctx.DiffractLLMContext {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/openai/v1/chat/completions", nil)
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	rc := reqctx.NewDiffractLLMContextPool().Acquire(context.Background(), req, httptest.NewRecorder())
	rc.RequestKind = kinds.ChatRequest
	return rc
}

// ModelLookup is an interface, so the hooks need no real catalog.
func mintedKey(t *testing.T) string {
	t.Helper()
	key, _, _, err := vkey.GenerateVirtualKey()
	require.NoError(t, err)
	require.True(t, vkey.ValidateKeySignature(key))
	return key
}

func authGovernance(t *testing.T, keys ...*vkey.VirtualKey) *Governance {
	t.Helper()
	return &Governance{KeyCache: hKeys(t, keys...), logger: zap.NewNop()}
}

// ---------- ValidatevKeyAuth ----------

func TestValidatevKeyAuthSuccessPopulatesTheContext(t *testing.T) {
	key := mintedKey(t)
	vk := hKey("id-1", key)
	g := authGovernance(t, vk)

	rctx := hRctx(t, map[string]string{"x-diffract-key": key})
	require.Nil(t, g.ValidatevKeyAuth(rctx))

	assert.Equal(t, hClient, rctx.ClientID)
	assert.Equal(t, "id-1", rctx.VirtualKeyID)
	assert.Equal(t, hBudget, rctx.BudgetRef)
	assert.Same(t, vk, rctx.VirtualKeyPolicy, "the shared policy is passed by pointer, not copied")
	assert.True(t, rctx.AuthFrozen)
}

// Four header forms are accepted, in this order.
func TestValidatevKeyAuthHeaderSources(t *testing.T) {
	key := mintedKey(t)

	tests := []struct {
		name    string
		headers map[string]string
		wantOK  bool
	}{
		{name: "x-diffract-key", headers: map[string]string{"x-diffract-key": key}, wantOK: true},
		{name: "authorization bearer", headers: map[string]string{"Authorization": "Bearer " + key}, wantOK: true},
		{name: "x-api-key", headers: map[string]string{"x-api-key": key}, wantOK: true},
		{name: "x-goog-api-key", headers: map[string]string{"x-goog-api-key": key}, wantOK: true},
		{
			name:    "bearer with extra whitespace",
			headers: map[string]string{"Authorization": "Bearer   " + key + "  "},
			wantOK:  true,
		},
		{name: "no headers at all"},
		{
			name:    "authorization without the bearer prefix falls through",
			headers: map[string]string{"Authorization": key},
		},
		{
			name:    "lowercase bearer is not accepted",
			headers: map[string]string{"Authorization": "bearer " + key},
		},
		{name: "blank header", headers: map[string]string{"x-diffract-key": "   "}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := authGovernance(t, hKey("id-1", key))
			derr := g.ValidatevKeyAuth(hRctx(t, tc.headers))

			if tc.wantOK {
				assert.Nil(t, derr)
				return
			}
			require.NotNil(t, derr)
			assert.Equal(t, errs.CodeAuthFailed, derr.Code)
			assert.Equal(t, http.StatusUnauthorized, derr.StatusCode)
		})
	}
}

// x-diffract-key wins over the other three.
func TestValidatevKeyAuthHeaderPrecedence(t *testing.T) {
	primary := mintedKey(t)
	secondary := mintedKey(t)
	require.NotEqual(t, primary, secondary)

	g := authGovernance(t, hKey("id-primary", primary), hKey("id-secondary", secondary))

	rctx := hRctx(t, map[string]string{
		"x-diffract-key": primary,
		"Authorization":  "Bearer " + secondary,
		"x-api-key":      secondary,
	})
	require.Nil(t, g.ValidatevKeyAuth(rctx))
	assert.Equal(t, "id-primary", rctx.VirtualKeyID)

	// Drop the winner and the next source takes over.
	rctx2 := hRctx(t, map[string]string{
		"Authorization": "Bearer " + secondary,
		"x-api-key":     primary,
	})
	require.Nil(t, g.ValidatevKeyAuth(rctx2))
	assert.Equal(t, "id-secondary", rctx2.VirtualKeyID)
}

func TestValidatevKeyAuthRejections(t *testing.T) {
	key := mintedKey(t)
	other := mintedKey(t)

	tests := []struct {
		name   string
		keys   []*vkey.VirtualKey
		header string
	}{
		{name: "malformed key", keys: []*vkey.VirtualKey{hKey("id-1", key)}, header: "not-a-diffract-key"},
		{name: "well formed but unknown", keys: []*vkey.VirtualKey{hKey("id-1", key)}, header: other},
		{
			name:   "inactive key",
			keys:   []*vkey.VirtualKey{hKey("id-1", key, func(vk *vkey.VirtualKey) { vk.IsActive = false })},
			header: key,
		},
		{
			name: "expired key",
			keys: []*vkey.VirtualKey{hKey("id-1", key, func(vk *vkey.VirtualKey) {
				vk.ExpiresAt = hptr(time.Now().Add(-time.Hour))
			})},
			header: key,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := authGovernance(t, tc.keys...)
			rctx := hRctx(t, map[string]string{"x-diffract-key": tc.header})

			derr := g.ValidatevKeyAuth(rctx)
			require.NotNil(t, derr)
			assert.Equal(t, errs.CodeAuthFailed, derr.Code)

			assert.Empty(t, rctx.VirtualKeyID, "a rejected request must carry no identity")
			assert.Empty(t, rctx.ClientID)
			assert.Nil(t, rctx.VirtualKeyPolicy)
			assert.False(t, rctx.AuthFrozen)
		})
	}
}

// An expiry in the future is fine; only a past one rejects.
func TestValidatevKeyAuthFutureExpiryIsAccepted(t *testing.T) {
	key := mintedKey(t)
	g := authGovernance(t, hKey("id-1", key, func(vk *vkey.VirtualKey) {
		vk.ExpiresAt = hptr(time.Now().Add(time.Hour))
	}))

	assert.Nil(t, g.ValidatevKeyAuth(hRctx(t, map[string]string{"x-diffract-key": key})))
}
