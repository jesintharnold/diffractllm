package sqlstore

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"diffractllm/internal/catalog"
	"diffractllm/internal/core/kinds"
)

const priceModel = "gpt-4o"

func seedBasePrice(t *testing.T, s *Store, provider kinds.Provider, model string, in float64) {
	t.Helper()
	require.NoError(t, s.BulkSyncModelPricing([]catalog.PricingVariant{{
		RawKey: string(provider) + "/" + model, Provider: provider,
		ModelName: model, ModelType: kinds.ModelTypeChat,
		Selectors: catalog.SelectorSet{},
		Pricing:   catalog.Pricing{InputCostPerToken: tptr(in), OutputCostPerToken: tptr(in * 4)},
	}}))
}

func overrideRequest(scope catalog.ScopeType, model string, opts ...func(*catalog.CustomPricingRequest)) catalog.CustomPricingRequest {
	r := catalog.CustomPricingRequest{
		Name: "override-" + string(scope), ModelName: model, ModelType: "chat",
		ScopeType: scope,
		Pricing:   catalog.Pricing{InputCostPerToken: tptr(9.0)},
	}
	for _, opt := range opts {
		opt(&r)
	}
	return r
}

func scopedToProvider(p kinds.Provider) func(*catalog.CustomPricingRequest) {
	return func(r *catalog.CustomPricingRequest) { r.ScopeProvider = &p }
}

func scopedToKey(id string) func(*catalog.CustomPricingRequest) {
	return func(r *catalog.CustomPricingRequest) { r.ScopeVirtualkeyID = &id }
}

// ---------- the base price gate ----------

// An override is a modifier on a list price, never a price of its own. Without
// that gate a typo in the model name would create a row that never resolves.
func TestCreateCustomPricingRequiresABasePrice(t *testing.T) {
	s := store(t)

	_, err := s.CreateCustomPricing(overrideRequest(catalog.ScopeGlobal, "gpt-4o-typo"))
	require.Error(t, err)

	seedBasePrice(t, s, kinds.ProviderOpenAI, priceModel, 1)
	_, err = s.CreateCustomPricing(overrideRequest(catalog.ScopeGlobal, priceModel))
	assert.NoError(t, err, "a model with a list price is accepted")
}

// A provider-scoped override needs a base price for THAT provider, not just for
// the model name somewhere.
func TestCreateCustomPricingProviderScopeNeedsThatProvidersBase(t *testing.T) {
	s := store(t)
	seedBasePrice(t, s, kinds.ProviderOpenAI, priceModel, 1)

	_, err := s.CreateCustomPricing(overrideRequest(
		catalog.ScopeProvider, priceModel, scopedToProvider(kinds.ProviderAzure)))
	require.Error(t, err, "azure has no list price for this model")

	_, err = s.CreateCustomPricing(overrideRequest(
		catalog.ScopeProvider, priceModel, scopedToProvider(kinds.ProviderOpenAI)))
	assert.NoError(t, err)
}

// A different model type is a different price, so the gate has to check the type
// too rather than matching on name alone.
func TestCreateCustomPricingChecksTheModelType(t *testing.T) {
	s := store(t)
	seedBasePrice(t, s, kinds.ProviderOpenAI, priceModel, 1)

	embedding := overrideRequest(catalog.ScopeGlobal, priceModel)
	embedding.ModelType = "embedding"

	_, err := s.CreateCustomPricing(embedding)
	assert.Error(t, err, "only the chat price exists, so an embedding override has no base")
}

// ---------- ScopeRef ----------

// ScopeRef is what makes the unique index discriminate between scopes, so
// BeforeSave has to derive it from the scope rather than leaving it empty.
func TestCustomPricingScopeRef(t *testing.T) {
	s := store(t)
	seedBasePrice(t, s, kinds.ProviderOpenAI, priceModel, 1)

	global, err := s.CreateCustomPricing(overrideRequest(catalog.ScopeGlobal, priceModel))
	require.NoError(t, err)
	assert.Empty(t, global.ScopeRef, "global has no reference")

	provider, err := s.CreateCustomPricing(overrideRequest(
		catalog.ScopeProvider, priceModel, scopedToProvider(kinds.ProviderOpenAI)))
	require.NoError(t, err)
	require.NotNil(t, provider.ScopeProviderID)
	assert.Equal(t, *provider.ScopeProviderID, provider.ScopeRef,
		"a provider scope references the provider row id")

	key, err := s.CreateCustomPricing(overrideRequest(
		catalog.ScopeVirtualKey, priceModel, scopedToKey("vk-1")))
	require.NoError(t, err)
	assert.Equal(t, "vk-1", key.ScopeRef)
}

// ---------- duplicate scopes ----------

// One row per (model, type, scope, ref). A second override on the same scope is
// a duplicate, not an update, so a double POST cannot silently reprice.
func TestCreateCustomPricingRejectsDuplicateScopes(t *testing.T) {
	tests := []struct {
		name  string
		opts  []func(*catalog.CustomPricingRequest)
		scope catalog.ScopeType
	}{
		{name: "global", scope: catalog.ScopeGlobal},
		{
			name: "provider", scope: catalog.ScopeProvider,
			opts: []func(*catalog.CustomPricingRequest){scopedToProvider(kinds.ProviderOpenAI)},
		},
		{
			name: "virtualkey", scope: catalog.ScopeVirtualKey,
			opts: []func(*catalog.CustomPricingRequest){scopedToKey("vk-1")},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := store(t)
			seedBasePrice(t, s, kinds.ProviderOpenAI, priceModel, 1)

			_, err := s.CreateCustomPricing(overrideRequest(tc.scope, priceModel, tc.opts...))
			require.NoError(t, err)

			_, err = s.CreateCustomPricing(overrideRequest(tc.scope, priceModel, tc.opts...))
			assert.Error(t, err, "the unique index must refuse a second row on this scope")
		})
	}
}

// The three scopes differ in scope_type and scope_ref, so they coexist on one
// model - that is what makes the precedence chain possible.
func TestThreeScopesCoexistOnOneModel(t *testing.T) {
	s := store(t)
	seedBasePrice(t, s, kinds.ProviderOpenAI, priceModel, 1)

	for _, req := range []catalog.CustomPricingRequest{
		overrideRequest(catalog.ScopeGlobal, priceModel),
		overrideRequest(catalog.ScopeProvider, priceModel, scopedToProvider(kinds.ProviderOpenAI)),
		overrideRequest(catalog.ScopeVirtualKey, priceModel, scopedToKey("vk-1")),
	} {
		_, err := s.CreateCustomPricing(req)
		require.NoError(t, err, req.Name)
	}

	rows, err := s.ListCustomPricing()
	require.NoError(t, err)
	assert.Len(t, rows, 3)
}

// Two virtual keys can each hold their own override on the same model, because
// scope_ref differs.
func TestTwoVirtualKeysCanOverrideTheSameModel(t *testing.T) {
	s := store(t)
	seedBasePrice(t, s, kinds.ProviderOpenAI, priceModel, 1)

	_, err := s.CreateCustomPricing(overrideRequest(catalog.ScopeVirtualKey, priceModel, scopedToKey("vk-1")))
	require.NoError(t, err)
	_, err = s.CreateCustomPricing(overrideRequest(catalog.ScopeVirtualKey, priceModel, scopedToKey("vk-2")))
	assert.NoError(t, err)
}

// ---------- filtered listing ----------

// The admin list is scope-aware: no filter lists everything, a filter narrows to
// one scope. That is what drives the two console tabs.
func TestListCustomPricingFiltered(t *testing.T) {
	s := store(t)
	seedBasePrice(t, s, kinds.ProviderOpenAI, priceModel, 1)
	seedBasePrice(t, s, kinds.ProviderOpenAI, "gpt-4o-mini", 2)

	for _, req := range []catalog.CustomPricingRequest{
		overrideRequest(catalog.ScopeGlobal, priceModel),
		overrideRequest(catalog.ScopeProvider, priceModel, scopedToProvider(kinds.ProviderOpenAI)),
		overrideRequest(catalog.ScopeVirtualKey, priceModel, scopedToKey("vk-1")),
		overrideRequest(catalog.ScopeGlobal, "gpt-4o-mini"),
	} {
		_, err := s.CreateCustomPricing(req)
		require.NoError(t, err, req.Name+"/"+req.ModelName)
	}

	tests := []struct {
		name   string
		filter CustomPricingFilters
		want   int
	}{
		{name: "no filter lists everything", want: 4},
		{name: "global scope", filter: CustomPricingFilters{ScopeType: string(catalog.ScopeGlobal)}, want: 2},
		{name: "provider scope", filter: CustomPricingFilters{ScopeType: string(catalog.ScopeProvider)}, want: 1},
		{
			name:   "one virtual key",
			filter: CustomPricingFilters{VirtualKeyID: "vk-1"}, want: 1,
		},
		{
			name:   "an unknown virtual key has nothing",
			filter: CustomPricingFilters{VirtualKeyID: "vk-nope"},
		},
		{name: "one model", filter: CustomPricingFilters{ModelName: priceModel}, want: 3},
		{
			name:   "one provider",
			filter: CustomPricingFilters{Provider: string(kinds.ProviderOpenAI)}, want: 1,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rows, err := s.ListCustomPricingFiltered(tc.filter)
			require.NoError(t, err)
			assert.Len(t, rows, tc.want)
		})
	}
}

// ---------- ToCore and delete ----------

// The catalog groups overrides by CustomPricingKey, which drops the provider, so
// the scope has to survive ToCore for the precedence chain to work.
func TestCustomPricingToCore(t *testing.T) {
	s := store(t)
	seedBasePrice(t, s, kinds.ProviderOpenAI, priceModel, 1)

	row, err := s.CreateCustomPricing(overrideRequest(
		catalog.ScopeProvider, priceModel, scopedToProvider(kinds.ProviderOpenAI)))
	require.NoError(t, err)

	rows, err := s.ListCustomPricing()
	require.NoError(t, err)
	require.Len(t, rows, 1)

	got := rows[0]
	assert.Equal(t, row.ID, got.ID)
	assert.Equal(t, priceModel, got.ModelName)
	assert.Equal(t, kinds.ModelTypeChat, got.ModelType)
	assert.Equal(t, catalog.ScopeProvider, got.ScopeType)
	require.NotNil(t, got.ScopeProvider)
	assert.Equal(t, kinds.ProviderOpenAI, *got.ScopeProvider, "the provider name, not its row id")
	require.NotNil(t, got.Pricing.InputCostPerToken)
	assert.Equal(t, 9.0, *got.Pricing.InputCostPerToken)

	// The key the catalog files it under has no provider.
	assert.Equal(t, kinds.CatalogKey{ModelName: priceModel, ModelType: kinds.ModelTypeChat},
		got.CustomPricingKey())
}

func TestDeleteCustomPricing(t *testing.T) {
	s := store(t)
	seedBasePrice(t, s, kinds.ProviderOpenAI, priceModel, 1)

	row, err := s.CreateCustomPricing(overrideRequest(catalog.ScopeGlobal, priceModel))
	require.NoError(t, err)

	require.NoError(t, s.DeleteCustomPricing(row.ID))

	rows, err := s.ListCustomPricing()
	require.NoError(t, err)
	assert.Empty(t, rows)

	assert.Error(t, s.DeleteCustomPricing(row.ID), "deleting twice must report the miss")
}

// Deleting an override frees the scope, so the same one can be created again.
func TestDeleteCustomPricingFreesTheScope(t *testing.T) {
	s := store(t)
	seedBasePrice(t, s, kinds.ProviderOpenAI, priceModel, 1)

	row, err := s.CreateCustomPricing(overrideRequest(catalog.ScopeGlobal, priceModel))
	require.NoError(t, err)
	require.NoError(t, s.DeleteCustomPricing(row.ID))

	_, err = s.CreateCustomPricing(overrideRequest(catalog.ScopeGlobal, priceModel))
	assert.NoError(t, err)
}

// ---------- base pricing round trip ----------

// BulkSyncModelPricing is upsert-by-raw-key, so a re-sync updates rather than
// duplicating - the catalog sync runs every interval.
func TestBulkSyncModelPricingIsIdempotent(t *testing.T) {
	s := store(t)
	seedBasePrice(t, s, kinds.ProviderOpenAI, priceModel, 1)
	seedBasePrice(t, s, kinds.ProviderOpenAI, priceModel, 5)

	rows, err := s.ListModelPricing()
	require.NoError(t, err)
	require.Len(t, rows, 1, "the same raw key must update, not insert")

	got := rows[0]
	require.NotNil(t, got.Pricing.InputCostPerToken)
	assert.Equal(t, 5.0, *got.Pricing.InputCostPerToken, "the newer price wins")
	assert.Equal(t, kinds.ProviderOpenAI, got.Provider)
}

// A price for a provider with no row is dropped rather than failing the sync.
func TestBulkSyncModelPricingSkipsUnknownProviders(t *testing.T) {
	s := store(t)

	require.NoError(t, s.BulkSyncModelPricing([]catalog.PricingVariant{
		{
			RawKey: "openai/gpt-4o", Provider: kinds.ProviderOpenAI,
			ModelName: priceModel, ModelType: kinds.ModelTypeChat,
			Pricing: catalog.Pricing{InputCostPerToken: tptr(1.0)},
		},
		{
			RawKey: "ghost/model", Provider: "not-a-provider",
			ModelName: "ghost", ModelType: kinds.ModelTypeChat,
			Pricing: catalog.Pricing{InputCostPerToken: tptr(1.0)},
		},
	}))

	rows, err := s.ListModelPricing()
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, priceModel, rows[0].ModelName)
}

// ---------- update semantics ----------

// A caller sending two fields must not silently drop the rest. catalog.Pricing has
// ~161 optional fields; nobody resends all of them to change one rate.
func TestUpdateCustomPricingMergesRatherThanReplaces(t *testing.T) {
	s := store(t)
	seedBasePrice(t, s, kinds.ProviderOpenAI, priceModel, 1)

	created, err := s.CreateCustomPricing(overrideRequest(catalog.ScopeGlobal, priceModel,
		func(r *catalog.CustomPricingRequest) {
			r.Pricing = catalog.Pricing{
				InputCostPerToken:           tptr(0.0000025),
				OutputCostPerToken:          tptr(0.00001),
				CacheReadInputTokenCost:     tptr(0.00000125),
				CacheCreationInputTokenCost: tptr(0.00000313),
				OutputCostPerReasoningToken: tptr(0.00002),
			}
		}))
	require.NoError(t, err)

	// Change two of the five.
	updated, err := s.UpdateCustomPricing(created.ID, catalog.Pricing{
		InputCostPerToken:  tptr(0.0000015),
		OutputCostPerToken: tptr(0.000006),
	})
	require.NoError(t, err)

	assert.Equal(t, 0.0000015, *updated.Pricing.InputCostPerToken, "sent field is changed")
	assert.Equal(t, 0.000006, *updated.Pricing.OutputCostPerToken, "sent field is changed")

	require.NotNil(t, updated.Pricing.CacheReadInputTokenCost, "untouched field was dropped")
	assert.Equal(t, 0.00000125, *updated.Pricing.CacheReadInputTokenCost)
	require.NotNil(t, updated.Pricing.CacheCreationInputTokenCost, "untouched field was dropped")
	assert.Equal(t, 0.00000313, *updated.Pricing.CacheCreationInputTokenCost)
	require.NotNil(t, updated.Pricing.OutputCostPerReasoningToken, "untouched field was dropped")
	assert.Equal(t, 0.00002, *updated.Pricing.OutputCostPerReasoningToken)
}

// The scope is fixed at creation, so BeforeSave must see the stored row and not
// the empty struct a Model(&T{}) update would hand it.
func TestUpdateCustomPricingKeepsTheScope(t *testing.T) {
	s := store(t)
	seedBasePrice(t, s, kinds.ProviderOpenAI, priceModel, 1)

	created, err := s.CreateCustomPricing(overrideRequest(catalog.ScopeVirtualKey, priceModel, scopedToKey("vk-1")))
	require.NoError(t, err)

	updated, err := s.UpdateCustomPricing(created.ID, catalog.Pricing{InputCostPerToken: tptr(0.5)})
	require.NoError(t, err)

	assert.Equal(t, catalog.ScopeVirtualKey, updated.ScopeType)
	require.NotNil(t, updated.ScopeVirtualkeyID)
	assert.Equal(t, "vk-1", *updated.ScopeVirtualkeyID)
}

// ---------- feed details and raw entries ----------

// Model details survive the round trip; the raw feed entry is stored but never loaded into the snapshot.
func TestCatalogRowsKeepDetailsAndTheRawEntry(t *testing.T) {
	s := store(t)

	details := catalog.ModelDetails{
		SuccessorModel:        "gpt-next",
		SupportedEndpoints:    []string{"/v1/chat/completions"},
		ReasoningEffortLevels: []string{"low", "high"},
		RPM:                   500,
	}
	require.NoError(t, s.BulkSyncModelMetadata([]catalog.ModelMetadata{{
		Provider: kinds.ProviderOpenAI, ModelType: kinds.ModelTypeChat, ModelName: "detail-model", Details: details,
	}}))
	models, err := s.ListModelMetadata()
	require.NoError(t, err)
	require.Len(t, models, 1)
	assert.Equal(t, details, models[0].Details)

	raw := `{"mode":"chat","provider":"openai","some_new_field":1}`
	require.NoError(t, s.BulkSyncModelPricing([]catalog.PricingVariant{{
		RawKey: "openai/raw-model", Provider: kinds.ProviderOpenAI, ModelName: "raw-model", ModelType: kinds.ModelTypeChat,
		Selectors: catalog.SelectorSet{Key: catalog.EmptySelectorKey},
		Pricing:   catalog.Pricing{InputCostPerToken: tptr(1.0)}, Raw: json.RawMessage(raw),
	}}))

	var stored string
	require.NoError(t, s.DB.Table("model_pricing").Select("raw").Where("raw_key = ?", "openai/raw-model").Scan(&stored).Error)
	assert.JSONEq(t, raw, stored, "the feed entry is kept as sent")

	variants, err := s.ListModelPricing()
	require.NoError(t, err)
	require.Len(t, variants, 1)
	assert.Empty(t, variants[0].Raw, "the snapshot never carries the raw entry")
	assert.Equal(t, 1.0, *variants[0].Pricing.InputCostPerToken)
}
