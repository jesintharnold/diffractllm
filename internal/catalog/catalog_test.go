package catalog

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"diffractllm/internal/config"
	"diffractllm/internal/core/kinds"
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

func meta(provider kinds.Provider, model string, kind kinds.ModelType) ModelMetadata {
	return ModelMetadata{
		ID: string(provider) + "/" + model, Provider: provider,
		ModelName: model, ModelType: kind,
	}
}

// RawKey carries the selector because model_pricing has a unique index on it.
// Two price points for one model must differ there or the store keeps one.
func variant(provider kinds.Provider, model, selectorKey string, in, out float64) PricingVariant {
	return PricingVariant{
		RawKey: model + selectorKey, Provider: provider, ModelName: model, ModelType: kinds.ModelTypeChat,
		Selectors: SelectorSet{Key: selectorKey},
		Pricing:   Pricing{InputCostPerToken: ptr(in), OutputCostPerToken: ptr(out)},
	}
}

// scopeVal is the provider name or the virtual key id, depending on scope.
func custom(scope ScopeType, model, scopeVal string, in float64) *CustomPricing {
	cp := &CustomPricing{
		Name: "override", ModelName: model, ModelType: kinds.ModelTypeChat, ScopeType: scope,
		Pricing: Pricing{InputCostPerToken: ptr(in)},
	}
	switch scope {
	case ScopeProvider:
		cp.ScopeProvider = ptr(kinds.Provider(scopeVal))
	case ScopeVirtualKey:
		cp.ScopeVirtualkeyID = ptr(scopeVal)
	}
	return cp
}

// The snapshots are atomic pointers, so a test publishes them directly and
// skips the store. A nil argument leaves that snapshot unloaded.
func newCatalog(t *testing.T, models []ModelMetadata, variants []PricingVariant, customs ...*CustomPricing) *ModelCatalog {
	t.Helper()
	c := &ModelCatalog{logger: zap.NewNop()}

	if models != nil {
		metadata := make(map[kinds.CatalogKey]*ModelMetadata, len(models))
		byProvider := make(map[kinds.Provider]map[string]struct{})
		for i := range models {
			md := &models[i]
			metadata[md.CatalogKey()] = md
			if byProvider[md.Provider] == nil {
				byProvider[md.Provider] = make(map[string]struct{})
			}
			byProvider[md.Provider][md.ModelName] = struct{}{}
		}
		c.models.Store(&ModelSnapshot{entries: models, metadata: metadata, byProvider: byProvider})
	}

	if variants != nil {
		c.basePricing.Store(newBasePricingSnapshot(variants))
	}

	if len(customs) > 0 {
		snap := make(CustomPriceSnapshot)
		for _, cp := range customs {
			ck := cp.CustomPricingKey()
			if snap[ck] == nil {
				snap[ck] = &CustomScopePricing{
					Provider:   make(map[kinds.Provider]*CustomPricing),
					VirtualKey: make(map[string]*CustomPricing),
				}
			}
			switch cp.ScopeType {
			case ScopeGlobal:
				snap[ck].Global = cp
			case ScopeProvider:
				snap[ck].Provider[*cp.ScopeProvider] = cp
			case ScopeVirtualKey:
				snap[ck].VirtualKey[*cp.ScopeVirtualkeyID] = cp
			}
		}
		c.customPricing.Store(&snap)
	}
	return c
}

func serve(t *testing.T, body string) (*CatalogSource, *http.Client) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return &CatalogSource{URL: server.URL}, server.Client()
}

const feedOneChat = `{
  "gpt-4o": {
    "mode": "chat", "provider": "openai",
    "max_tokens": 128000, "max_input_tokens": 127000, "max_output_tokens": 16384,
    "input_cost_per_token": 0.0000025, "output_cost_per_token": 0.00001,
    "supports_vision": true, "supports_function_calling": true
  }
}`

// openAIOnlyStore keeps only openai models, as the database does for providers it does not know.
type openAIOnlyStore struct {
	Store
	models []ModelMetadata
}

func (s *openAIOnlyStore) BulkSyncModelMetadata(models []ModelMetadata) error {
	s.models = nil
	for _, m := range models {
		if m.Provider == kinds.ProviderOpenAI {
			s.models = append(s.models, m)
		}
	}
	return nil
}
func (s *openAIOnlyStore) BulkSyncModelPricing([]PricingVariant) error  { return nil }
func (s *openAIOnlyStore) ListModelMetadata() ([]ModelMetadata, error)  { return s.models, nil }
func (s *openAIOnlyStore) ListModelPricing() ([]PricingVariant, error)  { return nil, nil }
func (s *openAIOnlyStore) ListCustomPricing() ([]*CustomPricing, error) { return nil, nil }
func (s *openAIOnlyStore) LatestModelSync() (time.Time, error)          { return time.Time{}, nil }

func TestSyncReportsAFeedOnceUntilItChanges(t *testing.T) {
	const row = `"bedrock_mantle/grok": {"mode": "chat", "provider": "bedrock_mantle", "max_tokens": 524288000000}, "no-provider": {"mode": "chat"}`
	feed := "{" + row + `, "gpt-4o": {"mode": "chat", "provider": "openai"}}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(feed)) }))
	defer server.Close()
	core, logs := observer.New(zap.InfoLevel)
	c := NewModelCatalog(&openAIOnlyStore{}, config.ModelCatalogConfig{SourceURL: server.URL})
	c.logger = zap.New(core)
	c.settings.Store(&Settings{TimeoutSeconds: 5})
	sync := func() []observer.LoggedEntry {
		_, err := c.syncCatalog(context.Background())
		require.NoError(t, err)
		return logs.TakeAll()
	}

	first := sync()
	require.Len(t, first, 3)
	assert.Equal(t, "no-provider", first[0].ContextMap()["model"])
	assert.Contains(t, first[0].ContextMap(), "error", "a skipped row says why")
	assert.Equal(t, "bedrock_mantle/grok", first[1].ContextMap()["model"])
	assert.EqualValues(t, 2, first[2].ContextMap()["models"])
	assert.EqualValues(t, 1, first[2].ContextMap()["stored"], "only the known provider")

	assert.Empty(t, sync(), "the same feed is not reported again")

	feed = "{" + row + "}"
	assert.Len(t, sync(), 3, "a changed feed is reported")
}

// ---------- models ----------

func TestModels(t *testing.T) {
	entries := []ModelMetadata{
		meta(kinds.ProviderOpenAI, gpt4o, kinds.ModelTypeChat),
		meta(kinds.ProviderOpenAI, mini, kinds.ModelTypeChat),
		meta(kinds.ProviderAnthropic, "claude", kinds.ModelTypeChat),
	}

	tests := []struct {
		name     string
		provider kinds.Provider
		want     []string
	}{
		{name: "empty provider returns everything", want: []string{gpt4o, mini, "claude"}},
		{name: "filters to one provider", provider: kinds.ProviderOpenAI, want: []string{gpt4o, mini}},
		{name: "single match", provider: kinds.ProviderAnthropic, want: []string{"claude"}},
		{name: "unknown provider returns nothing", provider: kinds.ProviderCohere},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var names []string
			for _, m := range newCatalog(t, entries, nil).Models(tc.provider) {
				names = append(names, m.ModelName)
			}
			assert.Equal(t, tc.want, names)
		})
	}
}

// Models hands back a copy: callers sort it, and live traffic reads the
// snapshot lock-free.
func TestModelsReturnsACopy(t *testing.T) {
	c := newCatalog(t, []ModelMetadata{
		meta(kinds.ProviderOpenAI, gpt4o, kinds.ModelTypeChat),
		meta(kinds.ProviderOpenAI, mini, kinds.ModelTypeChat),
	}, nil)

	got := c.Models("")
	require.Len(t, got, 2)
	got[0].ModelName = "clobbered"

	assert.Equal(t, gpt4o, c.Models("")[0].ModelName, "the snapshot must not be reachable through Models")
}

func TestUnloadedCatalog(t *testing.T) {
	c := &ModelCatalog{logger: zap.NewNop()}

	assert.Nil(t, c.Models(""))
	assert.Zero(t, c.ModelCount(kinds.ProviderOpenAI))
	assert.Nil(t, c.ModelsForProvider(kinds.ProviderOpenAI))
	assert.False(t, c.HasModel(kinds.ProviderOpenAI, gpt4o))
	assert.False(t, c.Ready())
	assert.Nil(t, c.BasePrice(chatKey(kinds.ProviderOpenAI, gpt4o)))
	assert.Nil(t, c.ResolvePrice("", chatKey(kinds.ProviderOpenAI, gpt4o), EmptySelectorKey))

	md, ok := c.Lookup(chatKey(kinds.ProviderOpenAI, gpt4o))
	assert.Nil(t, md)
	assert.False(t, ok)
}

// byProvider is keyed by name, so one name under two model types counts once.
// ModelCount answers "how many names", not "how many rows".
func TestModelCount(t *testing.T) {
	c := newCatalog(t, []ModelMetadata{
		meta(kinds.ProviderOpenAI, gpt4o, kinds.ModelTypeChat),
		meta(kinds.ProviderOpenAI, gpt4o, kinds.ModelTypeEmbedding),
		meta(kinds.ProviderOpenAI, mini, kinds.ModelTypeChat),
		meta(kinds.ProviderAnthropic, "claude", kinds.ModelTypeChat),
	}, nil)

	assert.Equal(t, 2, c.ModelCount(kinds.ProviderOpenAI))
	assert.Equal(t, 1, c.ModelCount(kinds.ProviderAnthropic))
	assert.Equal(t, 0, c.ModelCount(kinds.ProviderCohere))
	assert.Len(t, c.Models(kinds.ProviderOpenAI), 3, "Models still returns every row")
}

func TestHasModelAndLookup(t *testing.T) {
	c := newCatalog(t, []ModelMetadata{meta(kinds.ProviderOpenAI, gpt4o, kinds.ModelTypeChat)}, nil)

	assert.True(t, c.HasModel(kinds.ProviderOpenAI, gpt4o))
	assert.False(t, c.HasModel(kinds.ProviderOpenAI, "nope"))
	assert.False(t, c.HasModel(kinds.ProviderAnthropic, gpt4o))
	assert.False(t, c.HasModel(kinds.ProviderOpenAI, ""))

	md, ok := c.Lookup(chatKey(kinds.ProviderOpenAI, gpt4o))
	require.True(t, ok)
	assert.Equal(t, gpt4o, md.ModelName)

	_, ok = c.Lookup(kinds.CatalogKey{
		Provider: kinds.ProviderOpenAI, ModelName: gpt4o, ModelType: kinds.ModelTypeEmbedding,
	})
	assert.False(t, ok, "a different model type is a different key")
}

func TestReady(t *testing.T) {
	models := []ModelMetadata{meta(kinds.ProviderOpenAI, gpt4o, kinds.ModelTypeChat)}
	variants := []PricingVariant{variant(kinds.ProviderOpenAI, gpt4o, "", 1, 2)}

	tests := []struct {
		name     string
		models   []ModelMetadata
		variants []PricingVariant
		want     bool
	}{
		{name: "models and pricing loaded", models: models, variants: variants, want: true},
		{name: "no pricing", models: models},
		{name: "no models", variants: variants},
		{name: "empty model list", models: []ModelMetadata{}, variants: variants},
		{name: "empty pricing list", models: models, variants: []PricingVariant{}},
		{name: "nothing loaded"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, newCatalog(t, tc.models, tc.variants).Ready())
		})
	}
}

// ---------- base pricing ----------

// The selector row arrives first; the plain row must still win the base slot.
func TestBaseSnapshotPrefersTheUnselectedRow(t *testing.T) {
	snap := newBasePricingSnapshot([]PricingVariant{
		variant(kinds.ProviderOpenAI, gpt4o, sizeSel, 9, 9),
		variant(kinds.ProviderOpenAI, gpt4o, "", 1, 2),
	})

	base := snap.base[chatKey(kinds.ProviderOpenAI, gpt4o)]
	require.NotNil(t, base)
	assert.True(t, base.Selectors.IsEmpty())
	assert.Equal(t, 1.0, *base.Pricing.InputCostPerToken)
	assert.Equal(t, 1, snap.Len())
}

// A key with one row needs no variant bucket, so the snapshot drops it.
func TestBaseSnapshotPrunesSingleVariantBuckets(t *testing.T) {
	one := newBasePricingSnapshot([]PricingVariant{variant(kinds.ProviderOpenAI, gpt4o, "", 1, 2)})
	assert.Empty(t, one.variants)

	two := newBasePricingSnapshot([]PricingVariant{
		variant(kinds.ProviderOpenAI, gpt4o, "", 1, 2),
		variant(kinds.ProviderOpenAI, gpt4o, sizeSel, 9, 9),
	})
	assert.Len(t, two.variants, 1)
}

func TestBaseSnapshotFind(t *testing.T) {
	key := chatKey(kinds.ProviderOpenAI, gpt4o)
	snap := newBasePricingSnapshot([]PricingVariant{
		variant(kinds.ProviderOpenAI, gpt4o, "", 1, 2),
		variant(kinds.ProviderOpenAI, gpt4o, sizeSel, 9, 9),
	})

	tests := []struct {
		name      string
		key       kinds.CatalogKey
		selector  string
		wantInput *float64
	}{
		{name: "matching selector wins", key: key, selector: sizeSel, wantInput: ptr(9.0)},
		{name: "unknown selector falls back to base", key: key, selector: `{"size":"nope"}`, wantInput: ptr(1.0)},
		{name: "empty selector picks base", key: key, selector: EmptySelectorKey, wantInput: ptr(1.0)},
		{name: "unknown key returns nil", key: chatKey(kinds.ProviderOpenAI, "nope"), selector: EmptySelectorKey},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := snap.find(tc.key, tc.selector)
			if tc.wantInput == nil {
				assert.Nil(t, got)
				return
			}
			require.NotNil(t, got)
			assert.Equal(t, *tc.wantInput, *got.Pricing.InputCostPerToken)
		})
	}
}

// BasePrice is the list price and must not see overrides - that is why the
// catalog tab and the overrides tab are separate.
func TestBasePriceIgnoresOverrides(t *testing.T) {
	c := newCatalog(t, nil,
		[]PricingVariant{variant(kinds.ProviderOpenAI, gpt4o, "", 1, 2)},
		custom(ScopeGlobal, gpt4o, "", 99))

	base := c.BasePrice(chatKey(kinds.ProviderOpenAI, gpt4o))
	require.NotNil(t, base)
	assert.Equal(t, 1.0, *base.InputCostPerToken, "BasePrice returns the unmerged list price")

	resolved := c.ResolvePrice("", chatKey(kinds.ProviderOpenAI, gpt4o), EmptySelectorKey)
	require.NotNil(t, resolved)
	assert.Equal(t, 99.0, *resolved.InputCostPerToken, "ResolvePrice applies it")

	assert.Nil(t, c.BasePrice(chatKey(kinds.ProviderOpenAI, "nope")))
}

// ---------- custom pricing and precedence ----------

func TestResolvePricePrecedence(t *testing.T) {
	global := custom(ScopeGlobal, gpt4o, "", 10)
	provider := custom(ScopeProvider, gpt4o, string(kinds.ProviderOpenAI), 20)
	virtualKey := custom(ScopeVirtualKey, gpt4o, vkID, 30)
	otherProvider := custom(ScopeProvider, gpt4o, string(kinds.ProviderAnthropic), 40)
	otherVK := custom(ScopeVirtualKey, gpt4o, "vk-other", 50)

	tests := []struct {
		name      string
		customs   []*CustomPricing
		vkID      string
		wantInput float64
	}{
		{name: "no overrides uses base", wantInput: 1},
		{name: "global applies", customs: []*CustomPricing{global}, wantInput: 10},
		{name: "provider beats global", customs: []*CustomPricing{global, provider}, wantInput: 20},
		{
			name:    "virtual key beats provider and global",
			customs: []*CustomPricing{global, provider, virtualKey},
			vkID:    vkID, wantInput: 30,
		},
		{
			name:    "another key falls back to provider",
			customs: []*CustomPricing{global, provider, virtualKey},
			vkID:    "vk-someone-else", wantInput: 20,
		},
		{name: "another provider's override does not apply", customs: []*CustomPricing{global, otherProvider}, wantInput: 10},
		{
			name:    "another key's override does not apply",
			customs: []*CustomPricing{global, otherVK},
			vkID:    vkID, wantInput: 10,
		},
		{
			name:    "unmatched key scope falls to base",
			customs: []*CustomPricing{virtualKey},
			vkID:    "vk-someone-else", wantInput: 1,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := newCatalog(t, nil,
				[]PricingVariant{variant(kinds.ProviderOpenAI, gpt4o, "", 1, 2)}, tc.customs...)

			got := c.ResolvePrice(tc.vkID, chatKey(kinds.ProviderOpenAI, gpt4o), EmptySelectorKey)
			require.NotNil(t, got)
			assert.Equal(t, tc.wantInput, *got.InputCostPerToken)
		})
	}
}

// An override merges onto the base, so a field it leaves nil keeps the list
// price. Selector resolution happens first, so it merges onto the variant that
// was actually selected.
func TestResolvePriceMerges(t *testing.T) {
	c := newCatalog(t, nil, []PricingVariant{
		variant(kinds.ProviderOpenAI, gpt4o, "", 1, 2),
		variant(kinds.ProviderOpenAI, gpt4o, sizeSel, 9, 8),
	}, custom(ScopeGlobal, gpt4o, "", 99))

	base := c.ResolvePrice("", chatKey(kinds.ProviderOpenAI, gpt4o), EmptySelectorKey)
	require.NotNil(t, base)
	assert.Equal(t, 99.0, *base.InputCostPerToken, "the override wins where it is set")
	assert.Equal(t, 2.0, *base.OutputCostPerToken, "the base survives where the override is nil")

	sized := c.ResolvePrice("", chatKey(kinds.ProviderOpenAI, gpt4o), sizeSel)
	require.NotNil(t, sized)
	assert.Equal(t, 99.0, *sized.InputCostPerToken)
	assert.Equal(t, 8.0, *sized.OutputCostPerToken, "the selected variant's price must survive")

	stored := c.basePricing.Load().base[chatKey(kinds.ProviderOpenAI, gpt4o)]
	assert.Equal(t, 1.0, *stored.Pricing.InputCostPerToken, "merging must not write back into the snapshot")
}

// CustomPricingKey drops the provider, so an override keyed on (name, type)
// reaches that model under every provider.
func TestResolvePriceCustomKeyIgnoresProvider(t *testing.T) {
	c := newCatalog(t, nil, []PricingVariant{
		variant(kinds.ProviderOpenAI, gpt4o, "", 1, 2),
		variant(kinds.ProviderAzure, gpt4o, "", 3, 4),
	}, custom(ScopeGlobal, gpt4o, "", 10))

	for _, provider := range []kinds.Provider{kinds.ProviderOpenAI, kinds.ProviderAzure} {
		got := c.ResolvePrice("", chatKey(provider, gpt4o), EmptySelectorKey)
		require.NotNil(t, got)
		assert.Equal(t, 10.0, *got.InputCostPerToken, string(provider))
	}
}

func TestResolvePriceNeedsABasePrice(t *testing.T) {
	c := newCatalog(t, nil, []PricingVariant{}, custom(ScopeGlobal, gpt4o, "", 10))

	assert.Nil(t, c.ResolvePrice("", chatKey(kinds.ProviderOpenAI, gpt4o), EmptySelectorKey),
		"an override on a model with no list price must not invent one")
}

// A Responses call uses the model's responses row when it has one, else the same model's chat row.
func TestResolvePriceFallsBackToChatForResponses(t *testing.T) {
	pro := variant(kinds.ProviderOpenAI, "o3-pro", "", 20, 80)
	pro.RawKey, pro.ModelType = "openai/o3-pro", kinds.ModelTypeResponses
	c := newCatalog(t, nil, []PricingVariant{variant(kinds.ProviderOpenAI, gpt4o, "", 2, 8), variant(kinds.ProviderOpenAI, "o3-pro", "", 1, 1), pro})
	key := func(model string, kind kinds.ModelType) kinds.CatalogKey {
		return kinds.CatalogKey{Provider: kinds.ProviderOpenAI, ModelName: model, ModelType: kind}
	}

	got := c.ResolvePrice(vkID, key(gpt4o, kinds.ModelTypeResponses), EmptySelectorKey)
	require.NotNil(t, got)
	assert.Equal(t, 2.0, *got.InputCostPerToken, "no responses row: the chat row")
	assert.Equal(t, 20.0, *c.ResolvePrice(vkID, key("o3-pro", kinds.ModelTypeResponses), EmptySelectorKey).InputCostPerToken)
	assert.Nil(t, c.ResolvePrice(vkID, key(gpt4o, kinds.ModelTypeEmbedding), EmptySelectorKey), "only Responses falls back")
}

func TestWithToolPricing(t *testing.T) {
	container := variant(kinds.ProviderOpenAI, "container", "", 0, 0)
	container.Pricing = Pricing{CodeInterpreterCostPerSession: ptr(0.03)}
	image := variant(kinds.ProviderOpenAI, "gpt-image-2", "", 5, 40)
	image.ModelType = kinds.ModelTypeImageGeneration
	c := newCatalog(t, nil, []PricingVariant{container, image})

	base := &Pricing{InputCostPerToken: ptr(1.0)}
	assert.Same(t, base, c.WithToolPricing(vkID, kinds.ProviderOpenAI, base, &kinds.Usage{InputTokens: 5}), "no tools: the same pricing, no copy")

	got := c.WithToolPricing(vkID, kinds.ProviderOpenAI, base, &kinds.Usage{CodeSessions: 1, ImageGenModel: "gpt-image-2", ImageGenTool: &kinds.Usage{}})
	require.NotSame(t, base, got)
	assert.Equal(t, 0.03, *got.CodeInterpreterCostPerSession, "from the container row")
	require.NotNil(t, got.ImageGenTool)
	assert.Equal(t, 5.0, *got.ImageGenTool.InputCostPerToken, "from the image model row")
	assert.Nil(t, base.CodeInterpreterCostPerSession, "the input pricing is not changed")

	own := &Pricing{CodeInterpreterCostPerSession: ptr(0.05)}
	assert.Same(t, own, c.WithToolPricing(vkID, kinds.ProviderOpenAI, own, &kinds.Usage{CodeSessions: 1}), "the model row's own rate wins")

	got = c.WithToolPricing(vkID, kinds.ProviderOpenAI, base, &kinds.Usage{ImageGenModel: "nope", ImageGenTool: &kinds.Usage{}})
	assert.Nil(t, got.ImageGenTool, "an image model with no row costs 0")
}

// ---------- the client ----------

func TestFetchParsesAFeed(t *testing.T) {
	src, client := serve(t, feedOneChat)

	models, variants, err := src.Fetch(context.Background(), client)
	require.NoError(t, err)
	require.Len(t, *models, 1)
	require.Len(t, *variants, 1)

	m := (*models)[0]
	assert.Equal(t, kinds.ProviderOpenAI, m.Provider)
	assert.Equal(t, gpt4o, m.ModelName)
	assert.Equal(t, kinds.ModelTypeChat, m.ModelType)
	assert.Equal(t, gpt4o, m.SourceRawKey)
	// The context window is the input limit; max_tokens (128000 here) is the older field.
	assert.EqualValues(t, 127000, m.Limits.ContextWindow)
	assert.EqualValues(t, 16384, m.Limits.MaxOutputTokens)
	assert.NotZero(t, m.Capability&kinds.CapVision)

	assert.InDelta(t, 0.0000025, *(*variants)[0].Pricing.InputCostPerToken, 1e-12)
	assert.True(t, (*variants)[0].Selectors.IsEmpty())
	assert.Equal(t, 1, src.TotalSourceCount)
	assert.NotEmpty(t, src.Digest, "a successful fetch must record a digest")
}

// The digest is over the raw bytes: identical feeds hash the same, a changed
// feed does not.
func TestFetchDigestTracksTheBody(t *testing.T) {
	digest := func(body string) string {
		src, client := serve(t, body)
		_, _, err := src.Fetch(context.Background(), client)
		require.NoError(t, err)
		return src.Digest
	}

	assert.Equal(t, digest(feedOneChat), digest(feedOneChat))
	assert.NotEqual(t, digest(feedOneChat), digest(strings.Replace(feedOneChat, "128000", "64000", 1)))
}

func TestFetchFailures(t *testing.T) {
	t.Run("non-200", func(t *testing.T) {
		for _, status := range []int{http.StatusNotFound, http.StatusInternalServerError} {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(status)
			}))
			src := &CatalogSource{URL: server.URL}
			_, _, err := src.Fetch(context.Background(), server.Client())
			server.Close()

			require.Error(t, err)
			assert.Contains(t, err.Error(), "status")
		}
	})

	t.Run("unreachable", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
		url := server.URL
		server.Close()

		_, _, err := (&CatalogSource{URL: url}).Fetch(context.Background(), http.DefaultClient)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "fetch")
	})

	t.Run("cancelled context", func(t *testing.T) {
		src, client := serve(t, feedOneChat)
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, _, err := src.Fetch(ctx, client)
		assert.ErrorIs(t, err, context.Canceled)
	})

	t.Run("malformed json", func(t *testing.T) {
		bodies := map[string]string{
			"truncated":     `{"gpt-4o": {"mode": "chat", "provider": "openai"`,
			"not an object": `[1,2,3]`,
			"empty body":    ``,
		}
		for name, body := range bodies {
			src, client := serve(t, body)
			_, _, err := src.Fetch(context.Background(), client)
			assert.Error(t, err, name)
		}
	})

	// A mode the IR does not model is skipped and counted, not fatal. The feed
	// is third-party and gains entities we have never heard of.
	t.Run("unknown mode is skipped, not fatal", func(t *testing.T) {
		src, client := serve(t, `{
		  "bedrock/guardrails": {"mode": "hologram", "provider": "bedrock"},
		  "gpt-4o": {"mode": "chat", "provider": "openai"}
		}`)

		models, _, err := src.Fetch(context.Background(), client)
		require.NoError(t, err)
		assert.Len(t, *models, 1, "the chat model still loads")
		assert.Equal(t, 1, src.TotalUnknown, "the guardrail row is counted as unknown")
	})
}

func TestFetchEmptyFeed(t *testing.T) {
	src, client := serve(t, `{}`)

	models, variants, err := src.Fetch(context.Background(), client)
	require.NoError(t, err)
	assert.Empty(t, *models)
	assert.Empty(t, *variants)
	assert.Zero(t, src.TotalSourceCount)
}

// A row with no mode is a control row in the feed, not a model. It is counted
// and skipped rather than failing the whole sync.
func TestFetchSkipsControlRows(t *testing.T) {
	src, client := serve(t, `{
	  "sample_spec": {"provider": "openai", "notes": "not a model"},
	  "gpt-4o": {"mode": "chat", "provider": "openai"},
	  "another_control": {"mode": "   "}
	}`)

	models, _, err := src.Fetch(context.Background(), client)
	require.NoError(t, err)
	assert.Len(t, *models, 1)
	assert.Equal(t, 2, src.TotalUnknown)
	assert.Equal(t, 3, src.TotalSourceCount)
}

func TestFetchNilClientUsesDefault(t *testing.T) {
	src, _ := serve(t, feedOneChat)

	_, _, err := src.Fetch(context.Background(), nil)
	assert.NoError(t, err, "a nil client must fall back to http.DefaultClient")
}

// ---------- parsing ----------

func TestUnmarshal(t *testing.T) {
	t.Run("provider aliases", func(t *testing.T) {
		aliases := map[string]kinds.Provider{
			"azure_text":                    "azure",
			"text-completion-openai":        "openai",
			"text-completion-inception":     "inception",
			"fireworks_ai-embedding-models": "fireworks_ai",
			"amazon_nova":                   "amazon-nova",
			"openai":                        "openai",
			"some-new-provider":             "some-new-provider",
		}
		for feed, want := range aliases {
			var s SourceSchema
			require.NoError(t, json.Unmarshal([]byte(`{"mode":"chat","provider":"`+feed+`"}`), &s))
			assert.Equal(t, want, s.diffractProvider, feed)
		}
	})

	t.Run("control row", func(t *testing.T) {
		var s SourceSchema
		assert.ErrorIs(t, json.Unmarshal([]byte(`{"provider":"openai"}`), &s), errControlRow)
	})

	// The feed nests the three search-context prices; the IR keeps them flat.
	t.Run("search context is lifted", func(t *testing.T) {
		var s SourceSchema
		require.NoError(t, json.Unmarshal([]byte(`{
		  "mode":"chat","provider":"openai",
		  "search_context_cost_per_query": {
		    "search_context_size_low": 0.01,
		    "search_context_size_medium": 0.02,
		    "search_context_size_high": 0.03
		  }}`), &s))

		assert.Equal(t, 0.01, *s.SearchContextCostPerQueryLow)
		assert.Equal(t, 0.02, *s.SearchContextCostPerQueryMedium)
		assert.Equal(t, 0.03, *s.SearchContextCostPerQueryHigh)
	})

	t.Run("capability bits", func(t *testing.T) {
		var s SourceSchema
		require.NoError(t, json.Unmarshal([]byte(`{
		  "mode":"chat","provider":"openai",
		  "supports_vision": true, "supports_function_calling": true,
		  "supports_reasoning": false}`), &s))

		assert.NotZero(t, s.diffractCapabilities&kinds.CapVision)
		assert.NotZero(t, s.diffractCapabilities&kinds.CapFunctionCalling)
		assert.Zero(t, s.diffractCapabilities&kinds.CapReasoning, "false must not set the bit")
		assert.Zero(t, s.diffractCapabilities&kinds.CapAudioInput, "absent must not set the bit")
	})
}

func TestIsQualityMarker(t *testing.T) {
	tests := []struct {
		name  string
		parts []string
		want  bool
	}{
		{name: "quality then size", parts: []string{"hd", "1024-x-1024", "dall-e-3"}, want: true},
		{name: "max in size", parts: []string{"high", "max-x-max", "model"}, want: true},
		{name: "unknown quality word", parts: []string{"ultra", "1024-x-1024", "model"}},
		{name: "second part is not a size", parts: []string{"hd", "dall-e-3", "x"}},
		{name: "too few parts", parts: []string{"hd", "1024-x-1024"}},
		{name: "empty", parts: nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, isQualityMarker(tc.parts))
		})
	}
}

// The raw key carries the provider prefix and, for image models, the selector
// markers. Both come out of the model name.
func TestModelParserKeyShapes(t *testing.T) {
	tests := []struct {
		name, rawKey, mode, wantModel, wantSelector string
	}{
		{name: "bare key", rawKey: gpt4o, mode: "chat", wantModel: gpt4o},
		{name: "provider prefix stripped", rawKey: "openai/gpt-4o", mode: "chat", wantModel: gpt4o},
		{name: "prefix kept when it is not the provider", rawKey: "ft:gpt-4o", mode: "chat", wantModel: "ft:gpt-4o"},
		{name: "nested path kept", rawKey: "openai/org/gpt-4o", mode: "chat", wantModel: "org/gpt-4o"},
		{
			name: "size marker becomes a selector", rawKey: "1024-x-1024/dall-e-3",
			mode: "image_generation", wantModel: "dall-e-3", wantSelector: sizeSel,
		},
		{
			name: "quality and size markers", rawKey: "hd/1024-x-1024/dall-e-3",
			mode: "image_generation", wantModel: "dall-e-3",
			wantSelector: `{"quality":"hd","size":"1024x1024"}`,
		},
		{
			name: "steps marker", rawKey: "50-steps/flux",
			mode: "image_generation", wantModel: "flux", wantSelector: `{"steps":"50"}`,
		},
		{
			name: "chat mode does not consume markers", rawKey: "1024-x-1024/weird-model",
			mode: "chat", wantModel: "1024-x-1024/weird-model",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			body, err := json.Marshal(map[string]any{
				tc.rawKey: map[string]any{"mode": tc.mode, "provider": "openai"},
			})
			require.NoError(t, err)

			rows, err := (&CatalogSource{}).modelParser(strings.NewReader(string(body)))
			require.NoError(t, err)
			require.Len(t, rows, 1)

			assert.Equal(t, tc.wantModel, rows[0].diffractModelName)
			assert.Equal(t, tc.rawKey, rows[0].diffractRawKey)

			want := tc.wantSelector
			if want == "" {
				want = EmptySelectorKey
			}
			assert.Equal(t, want, rows[0].diffractSelectorSet.CanonicalKey())
		})
	}
}

// A key the parser cannot split is one bad entry: it is skipped and counted, and the sync goes on.
func TestModelParserSkipsKeysItCannotSplit(t *testing.T) {
	tests := []struct {
		name, rawKey, mode, wantErr string
	}{
		{name: "duplicate size", rawKey: "1024-x-1024/512-x-512/dall-e-3", mode: "image_generation", wantErr: "duplicate"},
		{name: "duplicate steps", rawKey: "50-steps/25-steps/flux", mode: "image_generation", wantErr: "duplicate"},
		{name: "empty model name", rawKey: "openai/", mode: "chat", wantErr: "empty model name"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			body, err := json.Marshal(map[string]any{
				tc.rawKey: map[string]any{"mode": tc.mode, "provider": "openai"},
			})
			require.NoError(t, err)

			src := &CatalogSource{}
			rows, err := src.modelParser(strings.NewReader(string(body)))
			require.NoError(t, err)
			assert.Empty(t, rows)
			assert.Equal(t, 1, src.TotalInvalid, tc.wantErr)
			assert.Equal(t, []string{tc.rawKey}, src.InvalidExamples)
		})
	}
}

// One model with several selector variants is one metadata row and one pricing
// row per variant. The same name under two modes is two models.
func TestBuildDeduplicatesOnCatalogKey(t *testing.T) {
	src, client := serve(t, `{
	  "1024-x-1024/dall-e-3":    {"mode":"image_generation","provider":"openai"},
	  "512-x-512/dall-e-3":      {"mode":"image_generation","provider":"openai"},
	  "hd/1024-x-1024/dall-e-3": {"mode":"image_generation","provider":"openai"},
	  "text-embedding-3-small":        {"mode":"embedding","provider":"openai"},
	  "openai/text-embedding-3-small": {"mode":"chat","provider":"openai"}
	}`)

	models, variants, err := src.Fetch(context.Background(), client)
	require.NoError(t, err)

	assert.Len(t, *models, 3, "dall-e-3 once, the embedding name twice for two modes")
	assert.Len(t, *variants, 5, "every price point survives")

	selectorKeys := make(map[string]struct{})
	for _, v := range *variants {
		if v.ModelName == "dall-e-3" {
			selectorKeys[v.Selectors.CanonicalKey()] = struct{}{}
		}
	}
	assert.Len(t, selectorKeys, 3, "each dall-e-3 variant carries a distinct selector key")
}

// End to end without a database: a fetched feed resolves to a price through the
// same snapshots live traffic reads.
func TestFetchedFeedResolvesThroughTheSnapshot(t *testing.T) {
	src, client := serve(t, feedOneChat)

	models, variants, err := src.Fetch(context.Background(), client)
	require.NoError(t, err)

	c := newCatalog(t, *models, *variants)
	require.True(t, c.Ready())
	assert.True(t, c.HasModel(kinds.ProviderOpenAI, gpt4o))

	got := c.ResolvePrice("", chatKey(kinds.ProviderOpenAI, gpt4o), EmptySelectorKey)
	require.NotNil(t, got)
	assert.InDelta(t, 0.0000025, *got.InputCostPerToken, 1e-12)
}

// ---------- the load paths and the worker ----------

// CustomPricingKey is (ModelName, ModelType), so the same name under two
// endpoints is two override slots. A chat override must not reprice embeddings.
func TestResolvePriceCustomKeySeparatesModelTypes(t *testing.T) {
	embedKey := kinds.CatalogKey{
		Provider: kinds.ProviderOpenAI, ModelName: gpt4o, ModelType: kinds.ModelTypeEmbedding,
	}

	embedVariant := variant(kinds.ProviderOpenAI, gpt4o, "", 3, 4)
	embedVariant.ModelType = kinds.ModelTypeEmbedding
	embedVariant.RawKey = gpt4o + "-embed"

	chatOverride := custom(ScopeGlobal, gpt4o, "", 50)

	c := newCatalog(t, nil, []PricingVariant{
		variant(kinds.ProviderOpenAI, gpt4o, "", 1, 2),
		embedVariant,
	}, chatOverride)

	chat := c.ResolvePrice("", chatKey(kinds.ProviderOpenAI, gpt4o), EmptySelectorKey)
	require.NotNil(t, chat)
	assert.Equal(t, 50.0, *chat.InputCostPerToken, "the chat override applies to chat")

	embed := c.ResolvePrice("", embedKey, EmptySelectorKey)
	require.NotNil(t, embed)
	assert.Equal(t, 3.0, *embed.InputCostPerToken,
		"the embedding price must be untouched by a chat override")
}

// An override on one model type does not create a slot for the other, so a
// missing base price on that type still resolves to nil.
func TestResolvePriceOverrideDoesNotInventAModelType(t *testing.T) {
	c := newCatalog(t, nil,
		[]PricingVariant{variant(kinds.ProviderOpenAI, gpt4o, "", 1, 2)},
		custom(ScopeGlobal, gpt4o, "", 50))

	assert.Nil(t, c.ResolvePrice("", kinds.CatalogKey{
		Provider: kinds.ProviderOpenAI, ModelName: gpt4o, ModelType: kinds.ModelTypeEmbedding,
	}, EmptySelectorKey))
}

// The live feed once had max_tokens = 524288000000 (past int32), which failed every first boot.
// One bad entry is skipped and counted; a broken stream still fails the sync.
func TestFetchDropsALimitThatDoesNotFit(t *testing.T) {
	src, client := serve(t, `{
	  "xai/grok-huge": {"mode": "chat", "provider": "openai", "max_tokens": 524288000000},
	  "gpt-4o": {"mode": "chat", "provider": "openai", "max_tokens": 16384},
	  "gpt-4o-bad-type": {"mode": "chat", "provider": "openai", "max_tokens": "many"}
	}`)

	models, _, err := src.Fetch(context.Background(), client)
	require.NoError(t, err, "a bad value must not fail the sync")
	require.Len(t, *models, 3, "a limit that does not fit is dropped; the entry stays")
	limits := map[string]int32{}
	for _, m := range *models {
		limits[m.ModelName] = m.Limits.ContextWindow
	}
	assert.Equal(t, map[string]int32{"xai/grok-huge": 0, "gpt-4o": 16384, "gpt-4o-bad-type": 0}, limits)
	assert.Equal(t, 1, src.DroppedLimits, "the value past int32")
	assert.Zero(t, src.TotalInvalid)
	assert.Equal(t, 3, src.TotalSourceCount)

	broken, brokenClient := serve(t, `{"gpt-4o": {"mode": "chat", "provider": "openai"}, "x": {`)
	_, _, err = broken.Fetch(context.Background(), brokenClient)
	assert.Error(t, err, "a truncated feed still fails")
}

// ---------- feed capture: every edge case of the live feed (2026-11-29) ----------

// goldenFeed holds one entry per edge case seen in the live feed, in the feed's own shapes.
const goldenFeed = `{
  "gpt-4o": {"mode": "chat", "provider": "openai", "max_input_tokens": 128000, "max_output_tokens": 16384, "max_tokens": 16384,
    "input_cost_per_token": 2.5e-6, "output_cost_per_token": 1e-5, "web_search_cost_per_request": 0.025,
    "supports_tool_search": true, "supports_native_structured_output": true, "supports_forced_tool_use": true,
    "reasoning_effort_levels": ["low", "high"], "supports_xhigh_reasoning_effort": true, "default_reasoning_effort": "low",
    "is_deprecated": true, "deprecation_date": "2027-04-14", "successor_model": "gpt-5", "source": "https://openai.com/api/pricing",
    "supported_endpoints": ["/v1/chat/completions", "/v1/responses"], "supported_modalities": ["text", "image"],
    "unsupported_fields": {"temperature": true, "top_p": false}, "rpm": 10000, "prompt_cache_min_tokens": 1024,
    "tiered_pricing": [{"input_cost_per_token": 1e-6, "output_cost_per_token": 5e-6, "range": [0, 32000]}],
    "off_peak_pricing": {"input_cost_per_token": 1e-7, "windows": [{"hours_utc": "00:00-00:00", "weekdays": [6, 7]}, {"hours_utc": ["01:00-02:00"], "weekdays": [1]}]}},
  "azure/gpt-6.1-terra": {"mode": "chat", "provider": "azure", "max_input_tokens": 400000, "input_cost_per_token": 1e-6},
  "azure/eu/gpt-6.1-terra": {"mode": "chat", "provider": "azure", "max_input_tokens": 400000, "input_cost_per_token": 1.1e-6},
  "azure/gpt-terra-latest": {"alias_of": "azure/gpt-6.1-terra", "base_model": "gpt-terra"},
  "azure/claude-fable-latest": {"alias_of": "azure_ai/claude-fable-5-2"},
  "azure/claude-fable-5-2": {"mode": "chat", "provider": "azure", "input_cost_per_token": 3e-6},
  "azure_text/dupe-model": {"mode": "chat", "provider": "azure_text", "input_cost_per_token": 9e-6},
  "azure/dupe-model": {"mode": "chat", "provider": "azure", "input_cost_per_token": 1e-6},
  "elevenlabs/scribe_v2_medical": {"mode": "audio_transcription", "input_cost_per_second": 0.0000555556},
  "bedrock_mantle/xai.grok-4.7": {"mode": "chat", "provider": "bedrock_mantle", "max_tokens": 524288000000, "max_input_tokens": 524288},
  "openai/gpt-image-2": {"mode": "image_generation", "provider": "openai", "output_cost_per_image": 0.04,
    "output_cost_per_image_above_1024_and_1536_pixels_high_quality": 0.25, "output_cost_per_image_above_4_megapixels": 0.3,
    "output_cost_per_image_above_1024_and_1024_pixels": 0.08},
  "openai/gpt-6-decide": {"mode": "decisions", "provider": "openai", "input_cost_per_token": 1e-6},
  "openai/eval-1": {"mode": "evaluation", "provider": "openai"},
  "broken/alias": {"alias_of": "missing/model"},
  "no-provider-anywhere": {"mode": "chat", "input_cost_per_token": 1e-6},
  "sample_spec": {"provider": "openai", "notes": "not a model"}
}`

func TestFetchCapturesEveryEdgeCase(t *testing.T) {
	src, client := serve(t, goldenFeed)
	models, variants, err := src.Fetch(context.Background(), client)
	require.NoError(t, err, "no single entry fails the sync")

	byModel := map[string]ModelMetadata{}
	for _, m := range *models {
		byModel[string(m.Provider)+"/"+m.ModelName+"/"+m.ModelType.String()] = m
	}
	byRaw := map[string]PricingVariant{}
	for _, v := range *variants {
		byRaw[v.RawKey] = v
	}

	// Metadata, capabilities and details.
	gpt := byModel["openai/gpt-4o/chat"]
	assert.EqualValues(t, 128000, gpt.Limits.ContextWindow, "the input limit, not max_tokens")
	for _, c := range []kinds.Capability{kinds.CapToolSearch, kinds.CapNativeStructuredOutput, kinds.CapForcedToolChoice} {
		assert.True(t, gpt.Capability.Has(c), c.String())
	}
	d := gpt.Details
	assert.Equal(t, []string{"low", "high", "xhigh"}, d.ReasoningEffortLevels, "the list and the flags, in level order")
	assert.True(t, d.IsDeprecated)
	assert.Equal(t, "2027-04-14", d.DeprecationDate)
	assert.Equal(t, "gpt-5", d.SuccessorModel)
	assert.Equal(t, []string{"/v1/chat/completions", "/v1/responses"}, d.SupportedEndpoints)
	assert.Equal(t, []string{"temperature"}, d.UnsupportedParams, "only the true names")
	assert.EqualValues(t, 10000, d.RPM)
	assert.EqualValues(t, 1024, d.PromptCacheMinTokens)

	// Extra prices, structured prices and the raw entry.
	gptPrice := byRaw["gpt-4o"]
	require.NotNil(t, gptPrice.Pricing.WebSearchCostPerRequest)
	require.Len(t, gptPrice.Pricing.TieredPricing, 1)
	require.NotNil(t, gptPrice.Pricing.OffPeakPricing)
	require.Len(t, gptPrice.Pricing.OffPeakPricing.Windows, 2)
	assert.Equal(t, StringList{"00:00-00:00"}, gptPrice.Pricing.OffPeakPricing.Windows[0].HoursUTC, "a single string is a one-item list")
	assert.Contains(t, string(gptPrice.Raw), "prompt_cache_min_tokens", "the raw entry is kept")

	// Region: only the provider is stripped, so azure/eu/... is the model eu/... with its own price, as in bifrost.
	assert.Contains(t, byModel, "azure/eu/gpt-6.1-terra/chat")
	assert.Equal(t, "eu/gpt-6.1-terra", byRaw["azure/eu/gpt-6.1-terra"].ModelName)
	assert.True(t, byRaw["azure/eu/gpt-6.1-terra"].Selectors.IsEmpty())
	assert.InDelta(t, 1.1e-6, *byRaw["azure/eu/gpt-6.1-terra"].Pricing.InputCostPerToken, 1e-15)

	// Alias: an extra model name with the target's prices.
	alias := byModel["azure/gpt-terra-latest/chat"]
	assert.Equal(t, "azure/gpt-6.1-terra", alias.Details.AliasOf)
	assert.InDelta(t, 1e-6, *byRaw["azure/gpt-terra-latest"].Pricing.InputCostPerToken, 1e-15)

	// Fold: the row whose own provider is azure wins over azure_text.
	assert.Contains(t, byRaw, "azure/dupe-model")
	assert.NotContains(t, byRaw, "azure_text/dupe-model")

	// Provider from the key; an implausible limit dropped with the entry kept; new modes.
	assert.Contains(t, byModel, "elevenlabs/scribe_v2_medical/audio_transcription")
	grok := byModel["bedrock_mantle/xai.grok-4.7/chat"]
	assert.EqualValues(t, 524288, grok.Limits.ContextWindow)
	assert.Contains(t, byModel, "openai/gpt-6-decide/decisions")
	assert.Contains(t, byModel, "openai/eval-1/evaluation")

	// The image grid: the quality cell and the megapixel band; the square band stays a typed field.
	img := byRaw["openai/gpt-image-2"].Pricing
	assert.Len(t, img.ImagePriceGrid, 2)
	require.NotNil(t, img.OutputCostPerImageAbove1024And1024Pixels)

	// Counters.
	assert.Equal(t, 2, src.TotalInvalid, "the broken alias and the entry with no provider")
	assert.ElementsMatch(t, []string{"broken/alias", "no-provider-anywhere"}, src.InvalidExamples)
	assert.Equal(t, 2, src.TotalAliases, "one exact target, one named under another provider spelling")
	assert.Equal(t, "azure/claude-fable-5-2", byModel["azure/claude-fable-latest/chat"].Details.AliasOf)
	assert.Equal(t, 1, src.TotalFolded)
	assert.Equal(t, 1, src.DroppedLimits)
	assert.Equal(t, 1, src.TotalUnknown, "the control row")
}

func TestFetchSkipsAnEntryWithAMissingProviderOrBadValue(t *testing.T) {
	src, client := serve(t, `{
	  "x": {"mode": "chat"},
	  "gpt-4o": {"mode": "chat", "provider": "openai", "max_input_tokens": "lots", "input_cost_per_token": "free"},
	  "gpt-4o-mini": {"mode": "chat", "provider": "openai", "max_input_tokens": 128000.0,
	    "tiered_pricing": {"not": "a list"}}
	}`)
	models, _, err := src.Fetch(context.Background(), client)
	require.NoError(t, err)
	require.Len(t, *models, 1, "a bad price value skips its entry; the next one loads")
	m := (*models)[0]
	assert.Equal(t, "gpt-4o-mini", m.ModelName)
	assert.EqualValues(t, 128000, m.Limits.ContextWindow, "a float limit is read as a whole number")
	assert.Empty(t, (*src).PricingCatalog[0].Pricing.TieredPricing, "a structured price of the wrong shape is dropped, not fatal")
	assert.Equal(t, 2, src.TotalInvalid, "no provider, and a cost that is not a number")
}

// ---------- billing with the new price fields ----------

func TestRatesUseTheNewPriceFields(t *testing.T) {
	f := func(v float64) *float64 { return &v }
	cases := []struct {
		name string
		p    Pricing
		u    kinds.Usage
		want float64
	}{
		{"ultrafast tier", Pricing{InputCostPerToken: f(1), InputCostPerTokenUltrafast: f(3)}, kinds.Usage{InputTokens: 10, Tier: kinds.TierUltrafast}, 30},
		{"balanced tier", Pricing{OutputCostPerToken: f(1), OutputCostPerTokenBalanced: f(2)}, kinds.Usage{OutputTokens: 10, Tier: kinds.TierBalanced}, 20},
		{"100k band", Pricing{InputCostPerToken: f(1), InputCostPerTokenAbove100kTokens: f(2)}, kinds.Usage{InputTokens: 150_000}, 300_000},
		{"batch above 200k", Pricing{InputCostPerTokenBatches: f(1), InputCostPerTokenAbove200kTokensBatches: f(4)}, kinds.Usage{InputTokens: 250_000, Tier: kinds.TierBatch}, 1_000_000},
		{"priority above 272k, second spelling", Pricing{InputCostPerToken: f(1), InputCostPerTokenPriorityAbove272kTokens: f(5)}, kinds.Usage{InputTokens: 300_000, Tier: kinds.TierPriority}, 1_500_000},
		{"tiered pricing", Pricing{InputCostPerToken: f(9), TieredPricing: PriceTiers{{Range: []float64{0, 32000}, InputCostPerToken: f(1)}, {Range: []float64{32000, 128000}, InputCostPerToken: f(2)}}}, kinds.Usage{InputTokens: 40_000}, 80_000},
		{"12h cache write", Pricing{CacheCreationInputTokenCost: f(1), CacheCreationInputTokenCostAbove1hr: f(2), CacheCreationInputTokenCostAbove12hr: f(3)}, kinds.Usage{CacheCreationTokens: 10, CacheExtendedTTL: true}, 30},
		{"12h falls back to 1h", Pricing{CacheCreationInputTokenCost: f(1), CacheCreationInputTokenCostAbove1hr: f(2)}, kinds.Usage{CacheCreationTokens: 10, CacheExtendedTTL: true}, 20},
		{"web search per request", Pricing{WebSearchCostPerRequest: f(0.01)}, kinds.Usage{SearchQueries: 3}, 0.03},
		{"video per second, second spelling", Pricing{OutputCostPerSecond720p: f(0.5)}, kinds.Usage{OutputVideoSeconds: 4, VideoResolution: "720p"}, 2},
		{"video clip price", Pricing{OutputCostPerVideoClip: VideoClipPrices{"5s": {"720p": 0.2}, "10s": {"720p": 0.4}}}, kinds.Usage{OutputVideos: 1, OutputVideoSeconds: 8, VideoResolution: "720p"}, 0.4},
		{"image size class", Pricing{OutputCostPerImage: f(0.04), OutputCostPerImage2K: f(0.1)}, kinds.Usage{OutputImages: 2, ImageSize: "2K"}, 0.2},
		{"image grid cell", Pricing{OutputCostPerImage: f(0.04), ImagePriceGrid: []ImagePrice{{MinPixels: 1024 * 1536, Quality: "high", Cost: 0.25}}}, kinds.Usage{OutputImages: 1, ImageQuality: "high", OutputPixels: 1024 * 1536}, 0.25},
		{"image grid wrong quality falls back", Pricing{OutputCostPerImage: f(0.04), ImagePriceGrid: []ImagePrice{{MinPixels: 1024 * 1536, Quality: "high", Cost: 0.25}}}, kinds.Usage{OutputImages: 1, ImageQuality: "low", OutputPixels: 1024 * 1536}, 0.04},
		{"text messages", Pricing{InputCostPerTextMessage: f(0.01)}, kinds.Usage{InputTextMessages: 5}, 0.05},
	}
	for _, tc := range cases {
		assert.InDelta(t, tc.want, CalculateCost(tc.p, tc.u), 1e-9, tc.name)
	}
}

// A price field that MergePricing does not copy would silently ignore a custom override.
func TestMergePricingCoversEveryPriceField(t *testing.T) {
	var override Pricing
	ov := reflect.ValueOf(&override).Elem()
	floatPtr := reflect.TypeFor[*float64]()
	for i := 0; i < ov.NumField(); i++ {
		if ov.Field(i).Type() == floatPtr {
			v := float64(i + 1)
			ov.Field(i).Set(reflect.ValueOf(&v))
		}
	}
	merged := reflect.ValueOf(MergePricing(Pricing{}, override))
	for i := 0; i < merged.NumField(); i++ {
		field := merged.Type().Field(i)
		if field.Type == floatPtr {
			require.False(t, merged.Field(i).IsNil(), "MergePricing misses %s", field.Name)
			assert.Equal(t, float64(i+1), merged.Field(i).Elem().Float(), field.Name)
		}
	}
}

func TestResolvePriceDecisionsUsesTheChatRowsDecisionRates(t *testing.T) {
	chat := variant(kinds.ProviderOpenAI, "gpt-6", "", 1, 2)
	chat.Pricing.InputCostPerTokenDecisions = ptr(5.0)
	c := newCatalog(t, nil, []PricingVariant{chat})

	decide := kinds.CatalogKey{Provider: kinds.ProviderOpenAI, ModelName: "gpt-6", ModelType: kinds.ModelTypeDecisions}
	got := c.ResolvePrice(vkID, decide, EmptySelectorKey)
	require.NotNil(t, got)
	assert.Equal(t, 5.0, *got.InputCostPerToken, "the decisions rate")
	assert.Equal(t, 2.0, *got.OutputCostPerToken, "no decisions rate: the chat rate")
	assert.Equal(t, 1.0, *c.ResolvePrice(vkID, chatKey(kinds.ProviderOpenAI, "gpt-6"), EmptySelectorKey).InputCostPerToken,
		"a chat call keeps the chat rate")
}

// 50 feed models are priced only by tiers; an override of their input rate must apply, and the
// catalog's own tiers must stay untouched for everyone else.
func TestMergePricingOverrideBeatsBaseTiers(t *testing.T) {
	base := Pricing{TieredPricing: PriceTiers{
		{Range: []float64{0, 32000}, InputCostPerToken: ptr(1.0), OutputCostPerToken: ptr(2.0)},
	}}
	merged := MergePricing(base, Pricing{InputCostPerToken: ptr(7.0)})

	assert.Equal(t, 70.0, CalculateCost(merged, kinds.Usage{InputTokens: 10}), "the override's input rate")
	assert.Equal(t, 20.0, CalculateCost(merged, kinds.Usage{OutputTokens: 10}), "output still from the tier")
	assert.Equal(t, 1.0, *base.TieredPricing[0].InputCostPerToken, "the base row is not changed")
}
