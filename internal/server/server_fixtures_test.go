package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"diffractllm/internal/catalog"
	"diffractllm/internal/config"
	"diffractllm/internal/core/errs"
	"diffractllm/internal/core/hooks"
	"diffractllm/internal/core/kinds"
	"diffractllm/internal/core/reqctx"
	"diffractllm/internal/credential"
	"diffractllm/internal/engine/providerplane"
	"diffractllm/internal/governance"
	"diffractllm/internal/providers"
	"diffractllm/internal/providers/openai"
	"diffractllm/internal/storage/sqlstore"
)

// A one-model feed, enough for the catalog to publish a non-empty snapshot.
const testFeed = `{
  "gpt-4o": {
    "mode": "chat", "provider": "openai",
    "max_tokens": 128000,
    "input_cost_per_token": 0.0000025, "output_cost_per_token": 0.00001
  }
}`

func testStore(t testing.TB) *sqlstore.Store {
	t.Helper()

	path := filepath.Join(os.TempDir(), "diffractllm_server_test.db")
	s, err := sqlstore.NewStore(path, strings.Repeat("s", 32))
	require.NoError(t, err)
	require.NoError(t, s.Migrate())
	require.NoError(t, s.Seed(false))
	return s
}

// A catalog with a store but never started, so no snapshot is published.
func emptyCatalog(t *testing.T) *catalog.ModelCatalog {
	t.Helper()
	return catalog.NewModelCatalog(testStore(t), config.ModelCatalogConfig{})
}

// A catalog that has actually synced. Ready() reads unexported snapshots, so
// there is no way to fake it from this package - which makes this the real
// integration path rather than a stub.
func loadedCatalog(t *testing.T) *catalog.ModelCatalog {
	t.Helper()
	return loadedCatalogFeed(t, testFeed)
}

func loadedCatalogFeed(t testing.TB, rows string) *catalog.ModelCatalog {
	t.Helper()

	feed := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(rows))
	}))
	t.Cleanup(feed.Close)

	catalog := catalog.NewModelCatalog(testStore(t), config.ModelCatalogConfig{
		SourceURL: feed.URL, SyncInterval: time.Hour,
	})

	ctx, cancel := context.WithCancel(context.Background())
	require.NoError(t, catalog.Start(ctx))
	t.Cleanup(func() {
		shutdownCtx, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		_ = catalog.Shutdown(shutdownCtx)
		cancel()
	})

	require.Eventually(t, catalog.Ready, 5*time.Second, 20*time.Millisecond,
		"the catalog must publish before the readiness test runs")
	return catalog
}

func liveCredential() *credential.Credential {
	return &credential.Credential{
		ID: "cred-1", Provider: kinds.ProviderOpenAI, Name: "cred-1",
		APIKey: "sk-test", Enabled: true, Endpoint: "https://api.openai.com",
		AllowedModels: []string{"*"},
	}
}

func registryWithOpenAI() *providers.ProviderInstance {
	registry := providers.NewProviderInstance()
	registry.Register(openai.New(nil))
	return registry
}

// Every readiness check satisfied. Each test then breaks exactly one.
// Governance whose RunAtStart syncs have actually run, so Stats() reports a
// success. The caches are empty - that is the point: no rows is still synced.
func syncedGovernance(t *testing.T) *governance.Governance {
	t.Helper()

	g, err := governance.NewGovernance(testStore(t), governance.DefaultSettings())
	require.NoError(t, err)
	require.NoError(t, g.Start(context.Background()))
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = g.Shutdown(ctx)
	})
	return g
}

func hookEngineWithHooks(t *testing.T) *hooks.HookEngine {
	t.Helper()
	engine := hooks.NewHookEngine(zap.NewNop())
	require.NoError(t, engine.AddPostCallHook(noopHook{}))
	return engine
}

type noopHook struct{}

func (noopHook) Name() string                                              { return "noop" }
func (noopHook) Execute(*reqctx.DiffractLLMContext) *errs.DiffractLLMError { return nil }

func readyServer(t *testing.T) *DiffractLLMServer {
	t.Helper()
	ds := &DiffractLLMServer{
		logger:           zap.NewNop(),
		ModelCatalog:     loadedCatalog(t),
		CredentialPlane:  providerplane.NewProviderPlane([]*credential.Credential{liveCredential()}),
		ProviderRegistry: registryWithOpenAI(),
		governance:       syncedGovernance(t),
		HookEngine:       hookEngineWithHooks(t),
	}
	ds.isReady.Store(true)
	return ds
}
