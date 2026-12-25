package server

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"diffractllm/internal/config"
	"diffractllm/internal/core/hooks"
	"diffractllm/internal/core/reqctx"
	"diffractllm/internal/logging"
)

// The OpenAI dialect lives under /openai: base_url <host>/openai/v1 and <host>/openai both work; bare /v1 stays free.
func TestOpenAIRoutesStayUnderTheOpenAIPrefix(t *testing.T) {
	ds := &DiffractLLMServer{
		logger: zap.NewNop(), config: &config.ServerConfig{MaxBodySize: 1024},
		governance: syncedGovernance(t), CtxPool: reqctx.NewDiffractLLMContextPool(),
		HookEngine: hooks.NewHookEngine(logging.For("hooks")),
	}
	h, err := ds.routeHandlers()
	require.NoError(t, err)

	for path, want := range map[string]int{
		"/openai/v1/chat/completions": http.StatusUnauthorized, // reaches the handler; no key gives 401
		"/openai/chat/completions":    http.StatusUnauthorized,
		"/v1/chat/completions":        http.StatusNotFound, // reserved for a future native API
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, bytes.NewReader([]byte(`{}`))))
		assert.Equal(t, want, rec.Code, path)
	}
}

// The console has one address, and mounting it leaves the API paths and their JSON errors alone.
func TestConsoleRoutes(t *testing.T) {
	console := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("console " + r.URL.Path)) })
	h, err := (&DiffractLLMServer{logger: zap.NewNop(), config: &config.ServerConfig{}}).routeHandlers()
	require.NoError(t, err)
	call := func(method, path string) (int, string, string) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
		return rec.Code, rec.Header().Get("Location"), rec.Body.String()
	}

	for _, path := range []string{"/", "/ui", "/ui/"} { // server.ui: false
		code, _, _ := call(http.MethodGet, path)
		assert.Equal(t, http.StatusNotFound, code, path)
	}

	mountConsole(h.(*gin.Engine), console)
	const unknown = `{"error":"unknown or unsupported endpoint"}`
	for _, tc := range []struct {
		method, path   string
		status         int
		location, body string
	}{
		{"HEAD", "/", 302, "/ui/", ""},
		{"HEAD", "/ui", 302, "/ui/", ""},
		{"GET", "/ui/", 200, "", "console /ui/"},
		{"GET", "/ui/governance/budgets", 200, "", "console /ui/governance/budgets"},
		{"GET", "/health", 200, "", `{"status":"ok"}`},
		{"GET", "/diffractllm", 404, "", unknown},
		{"GET", "/v1/admin/nothing", 404, "", unknown},
		{"POST", "/ui/", 405, "", `{"error":"method not allowed"}`},
	} {
		code, location, body := call(tc.method, tc.path)
		assert.Equal(t, []any{tc.status, tc.location, tc.body}, []any{code, location, body}, tc.method+" "+tc.path)
	}
	code, location, _ := call(http.MethodGet, "/")
	assert.Equal(t, []any{302, "/ui/"}, []any{code, location})
}

func TestAdminRefusesOtherSites(t *testing.T) {
	h, err := (&DiffractLLMServer{logger: zap.NewNop(), config: &config.ServerConfig{}}).routeHandlers()
	require.NoError(t, err)
	for _, tc := range []struct {
		method, site string
		refused      bool
	}{
		{"POST", "cross-site", true}, {"DELETE", "same-site", true},
		{"POST", "same-origin", false}, {"POST", "", false}, {"GET", "cross-site", false},
	} {
		req := httptest.NewRequest(tc.method, "/v1/admin/governance/jobs/none/run", nil)
		if tc.method == "DELETE" {
			req.URL.Path = "/v1/admin/budgets/b1"
		}
		if tc.site != "" {
			req.Header.Set("Sec-Fetch-Site", tc.site)
		}
		rec := httptest.NewRecorder()
		func() {
			defer func() { _ = recover() }() // no store here: only the refusal matters
			h.ServeHTTP(rec, req)
		}()
		assert.Equal(t, tc.refused, rec.Code == http.StatusForbidden, "%s from %q", tc.method, tc.site)
	}
}
