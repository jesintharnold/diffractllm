package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"diffractllm/internal/buildinfo"
	"diffractllm/internal/core/hooks"
	"diffractllm/internal/engine/providerplane"
	"diffractllm/internal/governance"
	"diffractllm/internal/providers"
)

// /v1/info is public (no admin prefix) and reports the stamped build.
func TestInfoReportsVersionAndLicense(t *testing.T) {
	defer func(v, l string) { buildinfo.Version, buildinfo.License = v, l }(buildinfo.Version, buildinfo.License)
	buildinfo.Version, buildinfo.License = "0.4.2", buildinfo.LicenseCommercial

	code, body := get(t, metricsServer(t, false), "/v1/info")
	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, map[string]any{"version": "0.4.2", "license": "commercial"}, body)
}

// Calls the handler directly: readiness must not depend on the route tree, so
// the check is testable before a listener exists.
func callReady(t *testing.T, ds *DiffractLLMServer) (int, gin.H) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodGet, "/ready", nil)

	ds.handleReady(c)

	var body gin.H
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body))
	return recorder.Code, body
}

// Liveness says only that the process answers, so it is 200 even with nothing
// loaded. That is the distinction from readiness.
func TestHealthIsAlwaysOK(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodGet, "/health", nil)

	(&DiffractLLMServer{}).handleHealth(c)

	assert.Equal(t, http.StatusOK, recorder.Code)
	assert.JSONEq(t, `{"status":"ok"}`, recorder.Body.String())
}

// Readiness is the gate that keeps traffic away while the catalog is empty. A
// request served then would pass ModelAccessHook without a catalog check and
// bill zero, so every check has to be able to fail the probe on its own.
func TestReadyRequiresEveryCheck(t *testing.T) {
	tests := []struct {
		name    string
		build   func(*DiffractLLMServer)
		failing string
	}{
		{
			name:    "listener not up",
			build:   func(ds *DiffractLLMServer) { ds.isReady.Store(false) },
			failing: "listening",
		},
		{
			name: "catalog not loaded",
			build: func(ds *DiffractLLMServer) {
				ds.ModelCatalog = emptyCatalog(t)
			},
			failing: "catalog",
		},
		{
			name: "no adapter in this build",
			build: func(ds *DiffractLLMServer) {
				ds.ProviderRegistry = providers.NewProviderInstance()
			},
			failing: "adapters",
		},
		{
			name: "governance never synced",
			build: func(ds *DiffractLLMServer) {
				g, err := governance.NewGovernance(testStore(t), governance.DefaultSettings())
				require.NoError(t, err)
				ds.governance = g
			},
			failing: "governance",
		},
		{
			name: "no hooks registered",
			build: func(ds *DiffractLLMServer) {
				ds.HookEngine = hooks.NewHookEngine(zap.NewNop())
			},
			failing: "hooks",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ds := readyServer(t)
			tc.build(ds)

			code, body := callReady(t, ds)
			assert.Equal(t, http.StatusServiceUnavailable, code)
			assert.Equal(t, "not ready", body["status"])

			checks, ok := body["checks"].(map[string]any)
			require.True(t, ok)
			assert.Equal(t, false, checks[tc.failing], "the failing check must be reported")
		})
	}
}

func TestReadyWhenEverythingIsLoaded(t *testing.T) {
	code, body := callReady(t, readyServer(t))

	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, "ready", body["status"])

	checks, ok := body["checks"].(map[string]any)
	require.True(t, ok)
	for name, value := range checks {
		assert.Equal(t, true, value, name)
	}
}

// The probe reports every check, not just the first failure, so an operator can
// see at a glance what is missing.
func TestReadyReportsAllChecks(t *testing.T) {
	ds := readyServer(t)
	ds.isReady.Store(false)
	ds.ProviderRegistry = providers.NewProviderInstance()

	code, body := callReady(t, ds)
	require.Equal(t, http.StatusServiceUnavailable, code)

	checks, ok := body["checks"].(map[string]any)
	require.True(t, ok)
	assert.Len(t, checks, 5)
	assert.Equal(t, false, checks["listening"])
	assert.Equal(t, false, checks["adapters"])
	assert.Equal(t, true, checks["catalog"])
	assert.Equal(t, true, checks["governance"])
	assert.Equal(t, true, checks["hooks"])
}

// Credentials and virtual keys arrive from the console after install. Gating on
// them would leave a fresh gateway permanently unroutable, including to the
// admin API needed to add them.
func TestReadyDoesNotGateOnRuntimeConfig(t *testing.T) {
	ds := readyServer(t)
	ds.CredentialPlane = providerplane.NewProviderPlane(nil)

	code, body := callReady(t, ds)

	assert.Equal(t, http.StatusOK, code, "no credentials must not block readiness")
	assert.Equal(t, "ready", body["status"])

	checks, ok := body["checks"].(map[string]any)
	require.True(t, ok)
	assert.NotContains(t, checks, "credentials", "credentials must not be a gating check")

	// The probe carries the verdict and nothing else.
	assert.Len(t, body, 2, "only status and checks belong in a readiness response")
}
