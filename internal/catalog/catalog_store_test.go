package catalog_test

// These tests run the catalog against a real SQLite store. They live in an external test package
// because sqlstore imports catalog; export_test.go gives them the few internals they check.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"diffractllm/internal/catalog"
	"diffractllm/internal/config"
	"diffractllm/internal/core/kinds"
	"diffractllm/internal/storage/sqlstore"
)

const (
	gpt4o   = "gpt-4o"
	mini    = "gpt-4o-mini"
	vkID    = "vk-1"
	sizeSel = `{"size":"1024x1024"}`
)

func ptr[T any](v T) *T { return &v }

func chatKey(provider kinds.Provider, model string) kinds.CatalogKey {
	return kinds.CatalogKey{Provider: provider, ModelName: model, ModelType: kinds.ModelTypeChat}
}

func meta(provider kinds.Provider, model string, kind kinds.ModelType) catalog.ModelMetadata {
	return catalog.ModelMetadata{
		ID: string(provider) + "/" + model, Provider: provider,
		ModelName: model, ModelType: kind,
	}
}

// RawKey carries the selector because model_pricing has a unique index on it.
// Two price points for one model must differ there or the store keeps one.
func variant(provider kinds.Provider, model, selectorKey string, in, out float64) catalog.PricingVariant {
	return catalog.PricingVariant{
		RawKey: model + selectorKey, Provider: provider, ModelName: model, ModelType: kinds.ModelTypeChat,
		Selectors: catalog.SelectorSet{Key: selectorKey},
		Pricing:   catalog.Pricing{InputCostPerToken: ptr(in), OutputCostPerToken: ptr(out)},
	}
}

// scopeVal is the provider name or the virtual key id, depending on scope.

// NewStore is a sync.Once singleton, so one database serves the whole test
// binary. Each caller gets it empty except for the seeded provider rows.
func testStore(t *testing.T) *sqlstore.Store {
	t.Helper()

	path := filepath.Join(os.TempDir(), "diffractllm_catalog_test.db")
	store, err := sqlstore.NewStore(path, strings.Repeat("k", 32))
	require.NoError(t, err)
	require.NoError(t, store.Migrate())
	require.NoError(t, store.Seed(false))

	for _, table := range []string{"model_pricing_override", "model_pricing", "model_metadata"} {
		require.NoError(t, store.DB.Exec("DELETE FROM "+table).Error)
	}
	return store
}

func startCatalog(t *testing.T, store *sqlstore.Store, cfg config.ModelCatalogConfig) *catalog.ModelCatalog {
	t.Helper()
	c := catalog.NewModelCatalog(store, cfg)

	ctx, cancel := context.WithCancel(context.Background())
	require.NoError(t, c.Start(ctx))
	t.Cleanup(func() {
		shutdownCtx, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		assert.NoError(t, c.Shutdown(shutdownCtx))
		cancel()
	})
	return c
}

func TestLoadAllOnAnEmptyDatabase(t *testing.T) {
	c := catalog.NewModelCatalog(testStore(t), config.ModelCatalogConfig{})
	require.NoError(t, c.LoadAllForTest())

	assert.False(t, c.Ready(), "nothing synced yet")
	assert.Empty(t, c.Models(""))
	assert.NotNil(t, c.ModelsForTest(), "an empty table still publishes a snapshot")
	assert.NotNil(t, c.BasePricingForTest())
	assert.NotNil(t, c.CustomPricingForTest())
}

// The round trip the pure tests cannot reach: rows in, snapshot out.
func TestLoadFromTheStore(t *testing.T) {
	store := testStore(t)
	require.NoError(t, store.BulkSyncModelMetadata([]catalog.ModelMetadata{
		meta(kinds.ProviderOpenAI, gpt4o, kinds.ModelTypeChat),
		meta(kinds.ProviderOpenAI, mini, kinds.ModelTypeChat),
		meta(kinds.ProviderAnthropic, "claude", kinds.ModelTypeChat),
	}))
	require.NoError(t, store.BulkSyncModelPricing([]catalog.PricingVariant{
		variant(kinds.ProviderOpenAI, gpt4o, "", 1, 2),
		variant(kinds.ProviderOpenAI, gpt4o, sizeSel, 9, 8),
	}))

	c := catalog.NewModelCatalog(store, config.ModelCatalogConfig{})
	require.NoError(t, c.LoadAllForTest())

	assert.True(t, c.Ready())
	assert.Equal(t, 2, c.ModelCount(kinds.ProviderOpenAI))
	assert.Equal(t, 1, c.ModelCount(kinds.ProviderAnthropic))

	md, ok := c.Lookup(chatKey(kinds.ProviderOpenAI, gpt4o))
	require.True(t, ok)
	assert.NotEmpty(t, md.ID, "the store assigns an id the feed does not have")

	base := c.BasePrice(chatKey(kinds.ProviderOpenAI, gpt4o))
	require.NotNil(t, base)
	assert.Equal(t, 1.0, *base.InputCostPerToken, "the unselected row wins the base slot")

	sized := c.ResolvePrice("", chatKey(kinds.ProviderOpenAI, gpt4o), sizeSel)
	require.NotNil(t, sized)
	assert.Equal(t, 9.0, *sized.InputCostPerToken, "the selector variant survives the round trip")
}

// A model whose provider has no row is dropped, not fatal.
func TestBulkSyncSkipsUnknownProviders(t *testing.T) {
	store := testStore(t)
	require.NoError(t, store.BulkSyncModelMetadata([]catalog.ModelMetadata{
		meta(kinds.ProviderOpenAI, gpt4o, kinds.ModelTypeChat),
		meta("not-a-provider", "ghost", kinds.ModelTypeChat),
	}))

	c := catalog.NewModelCatalog(store, config.ModelCatalogConfig{})
	require.NoError(t, c.LoadModelsForTest())

	assert.Equal(t, 1, c.ModelCount(kinds.ProviderOpenAI))
	assert.False(t, c.HasModel("not-a-provider", "ghost"))
}

func TestLoadCustomPricingGroupsByScope(t *testing.T) {
	store := testStore(t)
	require.NoError(t, store.BulkSyncModelPricing([]catalog.PricingVariant{
		variant(kinds.ProviderOpenAI, gpt4o, "", 1, 2),
	}))

	for _, req := range []catalog.CustomPricingRequest{
		{
			Name: "global", ModelName: gpt4o, ModelType: "chat", ScopeType: catalog.ScopeGlobal,
			Pricing: catalog.Pricing{InputCostPerToken: ptr(10.0)},
		},
		{
			Name: "provider", ModelName: gpt4o, ModelType: "chat", ScopeType: catalog.ScopeProvider,
			ScopeProvider: ptr(kinds.ProviderOpenAI),
			Pricing:       catalog.Pricing{InputCostPerToken: ptr(20.0)},
		},
	} {
		_, err := store.CreateCustomPricing(req)
		require.NoError(t, err, req.Name)
	}

	c := catalog.NewModelCatalog(store, config.ModelCatalogConfig{})
	require.NoError(t, c.LoadAllForTest())

	scoped := (*c.CustomPricingForTest())[kinds.CatalogKey{ModelName: gpt4o, ModelType: kinds.ModelTypeChat}]
	require.NotNil(t, scoped, "the snapshot key drops the provider")
	require.NotNil(t, scoped.Global)
	require.Contains(t, scoped.Provider, kinds.ProviderOpenAI)

	got := c.ResolvePrice("", chatKey(kinds.ProviderOpenAI, gpt4o), catalog.EmptySelectorKey)
	require.NotNil(t, got)
	assert.Equal(t, 20.0, *got.InputCostPerToken, "provider scope beats global after a real load")
}

func TestReloadCustomPricingPublishesANewSnapshot(t *testing.T) {
	store := testStore(t)
	require.NoError(t, store.BulkSyncModelPricing([]catalog.PricingVariant{
		variant(kinds.ProviderOpenAI, gpt4o, "", 1, 2),
	}))

	c := catalog.NewModelCatalog(store, config.ModelCatalogConfig{})
	require.NoError(t, c.LoadAllForTest())

	price := func() float64 {
		got := c.ResolvePrice("", chatKey(kinds.ProviderOpenAI, gpt4o), catalog.EmptySelectorKey)
		require.NotNil(t, got)
		return *got.InputCostPerToken
	}
	assert.Equal(t, 1.0, price())

	_, err := store.CreateCustomPricing(catalog.CustomPricingRequest{
		Name: "global", ModelName: gpt4o, ModelType: "chat", ScopeType: catalog.ScopeGlobal,
		Pricing: catalog.Pricing{InputCostPerToken: ptr(77.0)},
	})
	require.NoError(t, err)

	assert.Equal(t, 1.0, price(), "the snapshot must not see the row until it is reloaded")
	require.NoError(t, c.ReloadCustomPricing())
	assert.Equal(t, 77.0, price())
}

// RunAtStart fires the sync once during Start because an empty catalog is not
// Ready. That is fetch, write and reload end to end.
func TestStartRunsTheSyncJobOnFirstBoot(t *testing.T) {
	src, _ := catalog.ServeForTest(t, catalog.FeedOneChatForTest)
	c := startCatalog(t, testStore(t), config.ModelCatalogConfig{
		SourceURL: src.URL, SyncInterval: time.Hour,
	})

	require.Eventually(t, c.Ready, 5*time.Second, 20*time.Millisecond,
		"RunAtStart must sync and publish before the interval elapses")

	assert.True(t, c.HasModel(kinds.ProviderOpenAI, gpt4o))
	got := c.ResolvePrice("", chatKey(kinds.ProviderOpenAI, gpt4o), catalog.EmptySelectorKey)
	require.NotNil(t, got)
	assert.InDelta(t, 0.0000025, *got.InputCostPerToken, 1e-12)

	stats := c.Stats()
	require.Len(t, stats, 1)
	assert.Equal(t, catalog.JobCatalogSync, stats[0].Name)
	assert.Empty(t, stats[0].LastError)
	assert.False(t, stats[0].LastSuccessAt.IsZero())
	assert.Equal(t, 1, stats[0].LastDetail["models_fetched"])
	assert.NotEmpty(t, stats[0].LastDetail["digest"])
}

// Counting fetches, not timestamps: a sync takes under a millisecond, so two
// runs can stamp the same LastSuccessAt and no comparison of it can be trusted.
func TestSyncNowTriggersTheJob(t *testing.T) {
	var fetches atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fetches.Add(1)
		_, _ = w.Write([]byte(catalog.FeedOneChatForTest))
	}))
	defer server.Close()

	c := startCatalog(t, testStore(t), config.ModelCatalogConfig{
		SourceURL: server.URL, SyncInterval: time.Hour,
	})
	require.Eventually(t, c.Ready, 5*time.Second, 20*time.Millisecond)
	require.EqualValues(t, 1, fetches.Load(), "RunAtStart fetches once")

	require.NoError(t, c.SyncNow())
	assert.Eventually(t, func() bool { return fetches.Load() == 2 },
		5*time.Second, 20*time.Millisecond, "SyncNow must run the job again")
	assert.Empty(t, c.Stats()[0].LastError)

	assert.Error(t, c.TriggerForTest("not_a_job"))
}

// A failing feed leaves the previous snapshot serving and records the error.
func TestSyncFailureKeepsTheLastGoodSnapshot(t *testing.T) {
	var body atomic.Value
	body.Store(catalog.FeedOneChatForTest)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if b := body.Load().(string); b != "" {
			_, _ = w.Write([]byte(b))
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	c := startCatalog(t, testStore(t), config.ModelCatalogConfig{
		SourceURL: server.URL, SyncInterval: time.Hour,
	})
	require.Eventually(t, c.Ready, 5*time.Second, 20*time.Millisecond)

	body.Store("")
	require.NoError(t, c.SyncNow())
	require.Eventually(t, func() bool { return c.Stats()[0].LastError != "" },
		5*time.Second, 20*time.Millisecond, "the failure must be recorded")

	assert.True(t, c.Ready(), "a failed sync must not clear the catalog")
	assert.True(t, c.HasModel(kinds.ProviderOpenAI, gpt4o))
	assert.Equal(t, 1, c.Stats()[0].ConsecutiveFailures)
}

func TestSyncCatalogReportsWhatItFetched(t *testing.T) {
	src, _ := catalog.ServeForTest(t, `{
	  "sample_spec": {"provider":"openai"},
	  "gpt-4o":      {"mode":"chat","provider":"openai","input_cost_per_token":0.001},
	  "1024-x-1024/dall-e-3": {"mode":"image_generation","provider":"openai"},
	  "512-x-512/dall-e-3":   {"mode":"image_generation","provider":"openai"}
	}`)

	c := catalog.NewModelCatalog(testStore(t), config.ModelCatalogConfig{SourceURL: src.URL})

	detail, err := c.SyncCatalogForTest(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 2, detail["models_fetched"], "gpt-4o and dall-e-3")
	assert.Equal(t, 3, detail["variants_fetched"], "dall-e-3 has two price points")
	assert.Equal(t, 1, detail["models_unknown"], "the control row is counted, not fatal")
	assert.NotEmpty(t, detail["digest"])

	assert.True(t, c.HasModel(kinds.ProviderOpenAI, "dall-e-3"), "syncCatalog reloads before returning")
}

func TestSyncCatalogFetchError(t *testing.T) {
	c := catalog.NewModelCatalog(testStore(t), config.ModelCatalogConfig{
		SourceURL: "http://127.0.0.1:1/nope",
	})

	detail, err := c.SyncCatalogForTest(context.Background())
	require.Error(t, err)
	assert.Nil(t, detail)
	assert.Contains(t, err.Error(), "fetch catalog feed")
}

// ReloadCustomPricing is a store read only. It must never touch the feed, or an
// admin write to custom pricing would depend on the network being up.
func TestReloadCustomPricingMakesNoNetworkCall(t *testing.T) {
	var hits atomic.Int64
	feed := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		_, _ = w.Write([]byte(catalog.FeedOneChatForTest))
	}))
	defer feed.Close()

	store := testStore(t)
	c := catalog.NewModelCatalog(store, config.ModelCatalogConfig{SourceURL: feed.URL})
	require.NoError(t, c.LoadAllForTest())

	require.NoError(t, c.ReloadCustomPricing())
	require.NoError(t, c.ReloadCustomPricing())

	assert.Zero(t, hits.Load(), "reloading overrides must not fetch the catalog feed")

	// Contrast: a sync does fetch.
	_, err := c.SyncCatalogForTest(context.Background())
	require.NoError(t, err)
	assert.EqualValues(t, 1, hits.Load())
}

// The store refuses an override for a model with no base price, so a typo in the
// model name cannot create a price that resolves to nothing.
func TestCreateCustomPricingRequiresABasePrice(t *testing.T) {
	store := testStore(t)

	_, err := store.CreateCustomPricing(catalog.CustomPricingRequest{
		Name: "typo", ModelName: "gpt-4o-typo", ModelType: "chat",
		ScopeType: catalog.ScopeGlobal,
		Pricing:   catalog.Pricing{InputCostPerToken: ptr(1.0)},
	})
	require.Error(t, err)

	require.NoError(t, store.BulkSyncModelPricing([]catalog.PricingVariant{
		variant(kinds.ProviderOpenAI, gpt4o, "", 1, 2),
	}))
	_, err = store.CreateCustomPricing(catalog.CustomPricingRequest{
		Name: "real", ModelName: gpt4o, ModelType: "chat",
		ScopeType: catalog.ScopeGlobal,
		Pricing:   catalog.Pricing{InputCostPerToken: ptr(1.0)},
	})
	assert.NoError(t, err, "a model with a base price is accepted")
}

// One row per (model, type, scope, ref). A second global override on the same
// model is a duplicate, not an update.
func TestCreateCustomPricingRejectsDuplicateScopes(t *testing.T) {
	store := testStore(t)
	require.NoError(t, store.BulkSyncModelPricing([]catalog.PricingVariant{
		variant(kinds.ProviderOpenAI, gpt4o, "", 1, 2),
	}))

	req := func(scope catalog.ScopeType, opts ...func(*catalog.CustomPricingRequest)) catalog.CustomPricingRequest {
		r := catalog.CustomPricingRequest{
			Name: "override", ModelName: gpt4o, ModelType: "chat", ScopeType: scope,
			Pricing: catalog.Pricing{InputCostPerToken: ptr(9.0)},
		}
		for _, opt := range opts {
			opt(&r)
		}
		return r
	}
	forProvider := func(r *catalog.CustomPricingRequest) { r.ScopeProvider = ptr(kinds.ProviderOpenAI) }
	forKey := func(r *catalog.CustomPricingRequest) { r.ScopeVirtualkeyID = ptr(vkID) }

	tests := []struct {
		name string
		give catalog.CustomPricingRequest
	}{
		{name: "global", give: req(catalog.ScopeGlobal)},
		{name: "provider", give: req(catalog.ScopeProvider, forProvider)},
		{name: "virtualkey", give: req(catalog.ScopeVirtualKey, forKey)},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			first, err := store.CreateCustomPricing(tc.give)
			require.NoError(t, err)
			assert.NotEmpty(t, first.ID)

			_, err = store.CreateCustomPricing(tc.give)
			assert.Error(t, err, "a second row on the same scope must be refused")
		})
	}

	// The three scopes coexist: they differ in scope_type and scope_ref.
	rows, err := store.ListCustomPricing()
	require.NoError(t, err)
	assert.Len(t, rows, 3)
}

// An unchanged feed is not rewritten to the store each interval; a changed one is written and loaded.
func TestSyncCatalogSkipsAnUnchangedFeed(t *testing.T) {
	var body atomic.Value
	body.Store(`{"gpt-4o": {"mode":"chat","provider":"openai","input_cost_per_token":0.001}}`)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(body.Load().(string)))
	}))
	defer server.Close()

	store := testStore(t)
	c := catalog.NewModelCatalog(store, config.ModelCatalogConfig{SourceURL: server.URL})

	first, err := c.SyncCatalogForTest(context.Background())
	require.NoError(t, err)
	assert.Equal(t, false, first["unchanged"])

	// A row removed behind the catalog's back stays removed: the second sync does not write.
	require.NoError(t, store.DB.Exec("DELETE FROM model_pricing").Error)
	second, err := c.SyncCatalogForTest(context.Background())
	require.NoError(t, err)
	assert.Equal(t, true, second["unchanged"])
	rows, err := store.ListModelPricing()
	require.NoError(t, err)
	assert.Empty(t, rows, "an unchanged feed is not rewritten")
	assert.True(t, c.HasModel(kinds.ProviderOpenAI, gpt4o), "the snapshot keeps serving")

	body.Store(`{"gpt-4o": {"mode":"chat","provider":"openai","input_cost_per_token":0.002},
	  "gpt-4o-mini": {"mode":"chat","provider":"openai","input_cost_per_token":0.001}}`)
	third, err := c.SyncCatalogForTest(context.Background())
	require.NoError(t, err)
	assert.Equal(t, false, third["unchanged"])
	assert.True(t, c.HasModel(kinds.ProviderOpenAI, "gpt-4o-mini"), "a changed feed is loaded")
}
