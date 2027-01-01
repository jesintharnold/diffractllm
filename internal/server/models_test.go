package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bytedance/sonic"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"diffractllm/internal/catalog"
	"diffractllm/internal/config"
	"diffractllm/internal/core/hooks"
	"diffractllm/internal/core/kinds"
	"diffractllm/internal/core/reqctx"
	"diffractllm/internal/governance"
	"diffractllm/internal/governance/vkey"
	"diffractllm/internal/providers/openai"
)

func TestModels(t *testing.T) {
	gateway, key := modelsGateway(t, nil)

	t.Run("served types", func(t *testing.T) {
		assert.True(t, openai.ServesModelType(kinds.ModelTypeChat))
		assert.True(t, openai.ServesModelType(kinds.ModelTypeEmbedding))
		assert.False(t, openai.ServesModelType(kinds.ModelTypeRerank))
		assert.False(t, openai.ServesModelType(kinds.ModelTypeUnknown))
		assert.True(t, (&catalog.ModelCatalog{}).LastSyncAt().IsZero())
	})

	t.Run("list", func(t *testing.T) {
		for _, path := range []string{"/openai/v1/models", "/openai/models", "/openai/v1/models?provider=openai"} {
			code, body := modelsGet(t, gateway, path, key)
			require.Equal(t, http.StatusOK, code, path)
			var list openai.OpenAIModelList
			require.NoError(t, sonic.Unmarshal(body, &list))
			assert.Equal(t, "list", list.Object)
			require.NotEmpty(t, list.Data, path)
			for _, m := range list.Data {
				assert.Equal(t, "model", m.Object)
				assert.Equal(t, "openai", m.OwnedBy)
				assert.Positive(t, m.Created)
			}
			assert.Contains(t, string(body), `"id":"openai/gpt-4o"`)
		}
	})

	t.Run("retrieve", func(t *testing.T) {
		for _, path := range []string{"/openai/v1/models/openai/gpt-4o", "/openai/models/openai/gpt-4o", "/openai/v1/models/openai%2Fgpt-4o"} {
			code, body := modelsGet(t, gateway, path, key)
			require.Equal(t, http.StatusOK, code, path)
			var m openai.OpenAIModel
			require.NoError(t, sonic.Unmarshal(body, &m))
			assert.Equal(t, openai.OpenAIModel{ID: "openai/gpt-4o", Object: "model", Created: m.Created, OwnedBy: "openai"}, m)
			assert.Positive(t, m.Created)
		}
	})

	t.Run("errors", func(t *testing.T) {
		for path, want := range map[string]int{
			"/openai/v1/models?provider=azure":  http.StatusOK,
			"/openai/v1/models?provider=nosuch": http.StatusBadRequest,
			"/openai/v1/models/openai/nope":     http.StatusNotFound,
			"/openai/v1/models/nosuch/gpt-4o":   http.StatusNotFound,
			"/openai/v1/models/azure/gpt-4o":    http.StatusNotFound,
			"/openai/v1/models/gpt-4o":          http.StatusNotFound,
			"/openai/v1/models/":                http.StatusNotFound,
		} {
			code, body := modelsGet(t, gateway, path, key)
			require.Equal(t, want, code, path)
			switch want {
			case http.StatusOK:
				assert.JSONEq(t, `{"object":"list","data":[]}`, string(body))
			case http.StatusBadRequest:
				assert.Contains(t, string(body), `"code":"invalid_parameter"`)
			case http.StatusNotFound:
				assert.Contains(t, string(body), `"code":"model_not_found"`)
				assert.Contains(t, string(body), `"type":"invalid_request_error"`)
				assert.Contains(t, string(body), `"param":"model"`)
			}
		}
		code, _ := modelsGet(t, gateway, "/openai/v1/models", "")
		assert.Equal(t, http.StatusUnauthorized, code)
	})

	t.Run("blocked model", func(t *testing.T) {
		blocked, key := modelsGateway(t, []string{"gpt-4o"})
		_, body := modelsGet(t, blocked, "/openai/v1/models", key)
		assert.NotContains(t, string(body), `"id":"openai/gpt-4o"`)
		code, _ := modelsGet(t, blocked, "/openai/v1/models/openai/gpt-4o", key)
		assert.Equal(t, http.StatusNotFound, code)
	})
}

// A real HTTP server over the full router, with one key that allows every OpenAI model except blocked.
func modelsGateway(t *testing.T, blocked []string) (*httptest.Server, string) {
	t.Helper()
	g, err := governance.NewGovernance(testStore(t), governance.DefaultSettings())
	require.NoError(t, err)
	apikey, _, _, err := vkey.GenerateVirtualKey()
	require.NoError(t, err)
	compiled, err := vkey.CompileProviderConfigs(vkey.VKDirect, []vkey.ProviderConfig{
		{Provider: kinds.ProviderOpenAI, AllowedModels: []string{"*"}, BlockedModels: blocked},
	})
	require.NoError(t, err)
	g.KeyCache.LoadVirtualKeys([]*vkey.VirtualKey{{ID: "vk-models", Key: apikey, IsActive: true, ProviderConfigs: compiled}})

	ds := &DiffractLLMServer{
		logger: zap.NewNop(), config: &config.ServerConfig{MaxBodySize: 1024},
		governance: g, CtxPool: reqctx.NewDiffractLLMContextPool(),
		HookEngine: hooks.NewHookEngine(zap.NewNop()), ModelCatalog: loadedCatalog(t),
	}
	h, err := ds.routeHandlers()
	require.NoError(t, err)
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return srv, apikey
}

func modelsGet(t *testing.T, srv *httptest.Server, path, key string) (int, []byte) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, srv.URL+path, nil)
	require.NoError(t, err)
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	res, err := srv.Client().Do(req)
	require.NoError(t, err)
	defer res.Body.Close()
	assert.Equal(t, "application/json; charset=utf-8", res.Header.Get("Content-Type"))
	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	return res.StatusCode, body
}
