package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"diffractllm/internal/catalog"
	"diffractllm/internal/config"
	"diffractllm/internal/core/kinds"
	"diffractllm/internal/providers"
	"diffractllm/internal/providers/openai"
	"diffractllm/internal/transport"
)

// Settings can be removed again, 0 retries is a value, and a wrong body never removes anything.
func TestUpdateProviderSettings(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := testStore(t) // shared by the package, so the provider goes back to defaults at the end
	t.Cleanup(func() { _ = store.UpdateProviderConfig(kinds.ProviderOpenAI, transport.NetworkConfig{}, nil) })

	live := transport.NewTransport(config.UpstreamConfig{MaxRetries: 3},
		map[kinds.Provider]*transport.Upstream{kinds.ProviderOpenAI: {Provider: kinds.ProviderOpenAI}})
	registry := providers.NewProviderInstance()
	registry.Register(openai.New(live))
	ds := &DiffractLLMServer{logger: zap.NewNop(), config: &config.ServerConfig{}, dbStore: store,
		Transport: live, ProviderRegistry: registry, ModelCatalog: catalog.NewModelCatalog(store, config.ModelCatalogConfig{})}
	h, err := ds.routeHandlers()
	require.NoError(t, err)

	const url = "/v1/admin/providers/openai/settings"
	put := func(body string) (int, map[string]any) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, url, strings.NewReader(body)))
		var out map[string]any
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out), rec.Body.String())
		return rec.Code, out
	}

	for _, tc := range []struct {
		name, body string
		status     int
		configured bool           // in the answer of the PUT
		overrides  map[string]any // what a GET shows after it
		retries    float64        // the value in use
	}{
		{"no retries", `{"network_config":{"max_retries":0}}`, 200, true, map[string]any{"max_retries": 0.0}, 0},
		{"misspelled key", `{"netwrk_config":{}}`, 400, false, map[string]any{"max_retries": 0.0}, 0},
		{"empty body", `{}`, 400, false, map[string]any{"max_retries": 0.0}, 0},
		{"null", `{"network_config":null}`, 400, false, map[string]any{"max_retries": 0.0}, 0},
		{"negative retries", `{"network_config":{"max_retries":-1}}`, 400, false, map[string]any{"max_retries": 0.0}, 0},
		{"back to defaults", `{"network_config":{}}`, 200, false, map[string]any{}, 3},
		{"only a proxy", `{"proxy_config":{"type":"environment"}}`, 200, true, map[string]any{}, 3},
	} {
		code, body := put(tc.body)
		require.Equal(t, tc.status, code, tc.name)
		if tc.status == http.StatusOK {
			assert.Equal(t, tc.configured, body["is_configured"], tc.name)
		} else {
			assert.NotEmpty(t, body["error"], tc.name)
		}
		_, got := get(t, h, url)
		assert.Equal(t, tc.overrides, got["overrides"], tc.name)
		assert.Equal(t, tc.retries, got["network_config"].(map[string]any)["max_retries"], tc.name)
	}
}
