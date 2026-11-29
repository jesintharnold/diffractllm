package hooks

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
	"diffractllm/internal/core/hooks"
	"diffractllm/internal/core/kinds"
	"diffractllm/internal/core/reqctx"
	"diffractllm/internal/governance"
	"diffractllm/internal/governance/budget"
	"diffractllm/internal/governance/usage"
	"diffractllm/internal/governance/vkey"
)

// ---------- fixtures owned by this file ----------
//
// The hooks sit on top of every cache, so this file needs the whole package.
// Run it with the package, not as a file list.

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

func hBudgetCfg(id string, limit int64, opts ...func(*budget.Budget)) *budget.Budget {
	b := &budget.Budget{
		ID: id, Name: id, BudgetLimit: limit, BudgetUnit: "nano_usd",
		BudgetDuration: "1D", BudgetParseDuration: 24 * time.Hour,
		LastBudgetRefreshAt: time.Now().UTC(),
	}
	for _, opt := range opts {
		opt(b)
	}
	return b
}

func hBudgets(t *testing.T, budgets ...*budget.Budget) *budget.BudgetCache {
	t.Helper()
	bc := budget.NewBudgetCache(zap.NewNop())
	for _, cfg := range budgets {
		bc.UpsertBudget(cfg)
	}
	return bc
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
type hFakeCatalog struct {
	ready  bool
	models map[kinds.Provider]map[string]struct{}
}

func (f *hFakeCatalog) Ready() bool { return f.ready }

func (f *hFakeCatalog) HasModel(provider kinds.Provider, modelName string) bool {
	names, ok := f.models[provider]
	if !ok {
		return false
	}
	_, ok = names[modelName]
	return ok
}

func hCatalog(entries map[kinds.Provider][]string) *hFakeCatalog {
	f := &hFakeCatalog{ready: true, models: make(map[kinds.Provider]map[string]struct{})}
	for provider, names := range entries {
		f.models[provider] = make(map[string]struct{}, len(names))
		for _, name := range names {
			f.models[provider][name] = struct{}{}
		}
	}
	return f
}

func hChatKey(provider kinds.Provider, model string) kinds.CatalogKey {
	return kinds.CatalogKey{Provider: provider, ModelName: model, ModelType: kinds.ModelTypeChat}
}

// A key whose plaintext passes ValidateKeySignature, so auth tests exercise the
// lookup rather than stopping at the format check.
// ---------- ModelAccessHook ----------

func modelHook(t *testing.T, catalog ModelLookup) *ModelAccessHook {
	t.Helper()
	return NewModelAccessHook(catalog)
}

func withPolicy(t *testing.T, rctx *reqctx.DiffractLLMContext, vk *vkey.VirtualKey) *reqctx.DiffractLLMContext {
	t.Helper()
	rctx.VirtualKeyID = vk.ID
	rctx.VirtualKeyPolicy = vk
	return rctx
}

func TestModelAccessHookName(t *testing.T) {
	assert.Equal(t, "model-access", modelHook(t, nil).Name())
	assert.Equal(t, "budget", NewBudgetCheckHook(nil).Name())
	assert.Equal(t, "record_usage", NewRecordHook(nil, nil).Name())
}

func TestModelAccessHookRejections(t *testing.T) {
	catalog := hCatalog(map[kinds.Provider][]string{kinds.ProviderOpenAI: {hModel}})

	tests := []struct {
		name     string
		vk       *vkey.VirtualKey
		model    string
		wantCode errs.ErrorCode
	}{
		{name: "no policy", model: hModel, wantCode: errs.CodeAuthFailed},
		{
			name: "no model", vk: hKey("id-1", "dk-a"), model: "   ",
			wantCode: errs.CodeMissingParameter,
		},
		{
			name: "provider not on the key",
			vk:   hKey("id-1", "dk-a"), model: "azure/" + hModel,
			wantCode: errs.CodeForbidden,
		},
		{
			name: "model not allowed on the named provider",
			vk: hKey("id-1", "dk-a", hConfigs(vkey.VKDirect, vkey.ProviderConfig{
				Provider: kinds.ProviderOpenAI, AllowedModels: []string{"gpt-4o-mini"},
			})),
			model:    "openai/" + hModel,
			wantCode: errs.CodeForbidden,
		},
		{
			name: "named model missing from the catalog",
			vk:   hKey("id-1", "dk-a"), model: "openai/ghost-model",
			wantCode: errs.CodeInvalidParameter,
		},
		{
			name: "bare model not allowed",
			vk: hKey("id-1", "dk-a", hConfigs(vkey.VKDirect, vkey.ProviderConfig{
				Provider: kinds.ProviderOpenAI, AllowedModels: []string{"gpt-4o-mini"},
			})),
			model:    hModel,
			wantCode: errs.CodeForbidden,
		},
		{
			name: "bare model missing from the catalog",
			vk:   hKey("id-1", "dk-a"), model: "ghost-model",
			wantCode: errs.CodeInvalidParameter,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rctx := hRctx(t, nil)
			rctx.RequestedModel = tc.model
			if tc.vk != nil {
				withPolicy(t, rctx, tc.vk)
			}

			derr := modelHook(t, catalog).Execute(rctx)
			require.NotNil(t, derr)
			assert.Equal(t, tc.wantCode, derr.Code)
			assert.Empty(t, rctx.Modelkey.ModelName, "a rejected request must not pin a model")
		})
	}
}

// The provider/model form pins both halves onto Modelkey, with the model type
// taken from the request kind.
func TestModelAccessHookNamedProvider(t *testing.T) {
	catalog := hCatalog(map[kinds.Provider][]string{kinds.ProviderOpenAI: {hModel}})
	rctx := withPolicy(t, hRctx(t, nil), hKey("id-1", "dk-a"))
	rctx.RequestedModel = "openai/" + hModel

	require.Nil(t, modelHook(t, catalog).Execute(rctx))

	assert.Equal(t, kinds.ProviderOpenAI, rctx.Modelkey.Provider)
	assert.Equal(t, hModel, rctx.Modelkey.ModelName)
	assert.Equal(t, kinds.ModelTypeChat, rctx.Modelkey.ModelType)
}

// A bare model leaves the provider empty for the selection engine to fill.
func TestModelAccessHookBareModel(t *testing.T) {
	catalog := hCatalog(map[kinds.Provider][]string{kinds.ProviderOpenAI: {hModel}})
	rctx := withPolicy(t, hRctx(t, nil), hKey("id-1", "dk-a"))
	rctx.RequestedModel = hModel

	require.Nil(t, modelHook(t, catalog).Execute(rctx))

	assert.Empty(t, rctx.Modelkey.Provider, "the provider is chosen later, by selection")
	assert.Equal(t, hModel, rctx.Modelkey.ModelName)
	assert.Equal(t, kinds.ModelTypeChat, rctx.Modelkey.ModelType)
}

// An unknown prefix is not a provider, so it stays part of the model name.
func TestModelAccessHookUnknownPrefixIsPartOfTheName(t *testing.T) {
	catalog := hCatalog(map[kinds.Provider][]string{kinds.ProviderOpenAI: {"ft:gpt-4o"}})
	rctx := withPolicy(t, hRctx(t, nil), hKey("id-1", "dk-a"))
	rctx.RequestedModel = "ft:gpt-4o"

	require.Nil(t, modelHook(t, catalog).Execute(rctx))
	assert.Equal(t, "ft:gpt-4o", rctx.Modelkey.ModelName)
	assert.Empty(t, rctx.Modelkey.Provider)
}

// A bare model is checked against every provider the key carries, so one
// provider having it is enough.
func TestModelAccessHookBareModelAcrossProviders(t *testing.T) {
	catalog := hCatalog(map[kinds.Provider][]string{kinds.ProviderAzure: {hModel}})
	rctx := withPolicy(t, hRctx(t, nil), hKey("id-1", "dk-a", hConfigs(vkey.VKWeighted,
		vkey.ProviderConfig{Provider: kinds.ProviderOpenAI, AllowedModels: []string{"*"}, Weight: 0.5},
		vkey.ProviderConfig{Provider: kinds.ProviderAzure, AllowedModels: []string{"*"}, Weight: 0.5},
	)))
	rctx.RequestedModel = hModel

	require.Nil(t, modelHook(t, catalog).Execute(rctx),
		"azure has it, so the request is allowed even though openai does not")
}

// The catalog check is skipped until the first sync publishes. In the real boot
// order the gateway starts the catalog before the listener, so this branch is
// not reachable while serving - these cases pin the behaviour, not a risk.
func TestModelAccessHookSkipsTheCatalogUntilItIsReady(t *testing.T) {
	for _, catalog := range []ModelLookup{nil, &hFakeCatalog{ready: false}} {
		for _, model := range []string{"openai/ghost", "ghost"} {
			rctx := withPolicy(t, hRctx(t, nil), hKey("id-1", "dk-a"))
			rctx.RequestedModel = model

			assert.Nil(t, modelHook(t, catalog).Execute(rctx), model)
			assert.Equal(t, "ghost", rctx.Modelkey.ModelName)
		}
	}
}

// The model type comes from the request kind, so the same name under a
// different endpoint produces a different key.
func TestModelAccessHookModelTypeFollowsTheRequestKind(t *testing.T) {
	catalog := hCatalog(map[kinds.Provider][]string{kinds.ProviderOpenAI: {"text-embedding-3-small"}})
	rctx := withPolicy(t, hRctx(t, nil), hKey("id-1", "dk-a"))
	rctx.RequestKind = kinds.EmbeddingRequest
	rctx.RequestedModel = "openai/text-embedding-3-small"

	require.Nil(t, modelHook(t, catalog).Execute(rctx))
	assert.Equal(t, kinds.ModelTypeEmbedding, rctx.Modelkey.ModelType)
}

// ---------- BudgetHook ----------

func TestBudgetHook(t *testing.T) {
	t.Run("no budget reference", func(t *testing.T) {
		hook := NewBudgetCheckHook(hBudgets(t))

		derr := hook.Execute(hRctx(t, nil))
		require.NotNil(t, derr)
		assert.Equal(t, errs.CodeInvalidBudget, derr.Code)
	})

	t.Run("reference not in the cache", func(t *testing.T) {
		hook := NewBudgetCheckHook(hBudgets(t))
		rctx := hRctx(t, nil)
		rctx.BudgetRef = "budget-1"

		derr := hook.Execute(rctx)
		require.NotNil(t, derr)
		assert.Equal(t, errs.CodeInvalidBudget, derr.Code)

		// The id is an internal detail, so it goes to the log and not to the
		// client's message.
		assert.Equal(t, "Budget configuration error", derr.Message)
		assert.Contains(t, derr.Details["internal_detail"], "budget-1")
	})

	t.Run("within budget", func(t *testing.T) {
		hook := NewBudgetCheckHook(hBudgets(t, hBudgetCfg("budget-1", 10_000)))
		rctx := hRctx(t, nil)
		rctx.BudgetRef = "budget-1"

		assert.Nil(t, hook.Execute(rctx))
	})

	t.Run("exhausted", func(t *testing.T) {
		bc := hBudgets(t, hBudgetCfg("budget-1", 100))
		budget, found := bc.LookupBudget("budget-1")
		require.True(t, found)
		budget.RecordUsage(100)

		rctx := hRctx(t, nil)
		rctx.BudgetRef = "budget-1"

		derr := NewBudgetCheckHook(bc).Execute(rctx)
		require.NotNil(t, derr)
		assert.Equal(t, errs.CodeBudgetExceeded, derr.Code)

		// NewBudgetExceeded answers 400. server-plan.md §11 expects 429, which
		// is also the conventional status for a quota condition. Pinned as-is;
		// change both together if the plan wins.
		assert.Equal(t, http.StatusBadRequest, derr.StatusCode)
	})

	t.Run("exhausted but not enforced", func(t *testing.T) {
		bc := hBudgets(t, hBudgetCfg("budget-1", 100, func(b *budget.Budget) {
			b.Enforce = hptr(false)
		}))
		budget, found := bc.LookupBudget("budget-1")
		require.True(t, found)
		budget.RecordUsage(999_999)

		rctx := hRctx(t, nil)
		rctx.BudgetRef = "budget-1"

		assert.Nil(t, NewBudgetCheckHook(bc).Execute(rctx),
			"an unenforced budget reports spend without blocking")
	})
}

// ---------- RecordHook ----------

func recordRctx(t *testing.T, usage *kinds.Usage, cost float64) *reqctx.DiffractLLMContext {
	t.Helper()
	rctx := hRctx(t, nil)
	rctx.ClientID = hClient
	rctx.BudgetRef = "budget-1"
	rctx.Modelkey = hChatKey(kinds.ProviderOpenAI, hModel)
	rctx.UpstreamModel = "gpt-4o-2024-08-06"
	rctx.Usage = usage
	rctx.Cost = cost
	rctx.ResponseBytes = 2048
	rctx.ResponseStatus = 200
	rctx.StartedAt = time.Now().UTC()
	return rctx
}

// No usage means the provider was never reached or never reported, so there is
// nothing to bill and nothing to record.
func TestRecordHookWithoutUsageRecordsNothing(t *testing.T) {
	bc := hBudgets(t, hBudgetCfg("budget-1", 10_000))
	ub := usage.NewUsageBuffer(10)

	require.Nil(t, NewRecordHook(bc, ub).Execute(recordRctx(t, nil, 1.5)))

	assert.Zero(t, ub.Len())
	budget, found := bc.LookupBudget("budget-1")
	require.True(t, found)
	assert.Zero(t, budget.WindowCost.Load())
	assert.Zero(t, budget.WindowReqs.Load())
}

func TestRecordHookBuffersAndAccrues(t *testing.T) {
	bc := hBudgets(t, hBudgetCfg("budget-1", 10_000_000_000))
	ub := usage.NewUsageBuffer(10)

	rctx := recordRctx(t, &kinds.Usage{InputTokens: 120, OutputTokens: 42}, 0.0000025)
	require.Nil(t, NewRecordHook(bc, ub).Execute(rctx))

	records := ub.Drain()
	require.Len(t, records, 1)
	r := records[0]

	assert.Equal(t, hClient, r.ClientID)
	assert.Equal(t, "budget-1", r.BudgetID)
	assert.Equal(t, "openai", r.Backend, "the backend is the resolved provider")
	assert.Equal(t, "gpt-4o-2024-08-06", r.ModelID, "the upstream deployment, not the alias")
	assert.Equal(t, hModel, r.ModelName)
	assert.EqualValues(t, 120, r.InputTokens)
	assert.EqualValues(t, 42, r.OutputTokens)
	assert.Equal(t, 2048, r.ResponseBytes)
	assert.Equal(t, 200, r.ResponseStatus)
	assert.Equal(t, rctx.StartedAt, r.RequestedAt)

	// Cost is stored in nano-USD, converted once here.
	want := kinds.ToNanoUSD(0.0000025)
	assert.Equal(t, want, r.Cost)

	budget, found := bc.LookupBudget("budget-1")
	require.True(t, found)
	assert.Equal(t, want, budget.WindowCost.Load(), "the budget accrues the same nano amount")
	assert.EqualValues(t, 1, budget.WindowReqs.Load())
}

// A zero or negative cost still records the request: the token counts are real
// even when the model is unpriced.
func TestRecordHookZeroCostStillRecords(t *testing.T) {
	bc := hBudgets(t, hBudgetCfg("budget-1", 10_000))
	ub := usage.NewUsageBuffer(10)

	require.Nil(t, NewRecordHook(bc, ub).Execute(
		recordRctx(t, &kinds.Usage{InputTokens: 10, OutputTokens: 5}, 0)))

	records := ub.Drain()
	require.Len(t, records, 1)
	assert.Zero(t, records[0].Cost)
	assert.EqualValues(t, 10, records[0].InputTokens)

	budget, found := bc.LookupBudget("budget-1")
	require.True(t, found)
	assert.Zero(t, budget.WindowCost.Load())
	assert.EqualValues(t, 1, budget.WindowReqs.Load(), "the request still counts")
}

// An unknown budget reference must not lose the usage row. The ledger is the
// audit trail; the budget accrual is best effort.
func TestRecordHookUnknownBudgetStillBuffers(t *testing.T) {
	ub := usage.NewUsageBuffer(10)

	rctx := recordRctx(t, &kinds.Usage{InputTokens: 10, OutputTokens: 5}, 0.001)
	rctx.BudgetRef = "no-such-budget"

	require.Nil(t, NewRecordHook(hBudgets(t), ub).Execute(rctx))

	records := ub.Drain()
	require.Len(t, records, 1)
	assert.Equal(t, "no-such-budget", records[0].BudgetID)
}

// ---------- RegisterHooks ----------

func TestRegisterHooks(t *testing.T) {
	engine := hooks.NewHookEngine(zap.NewNop())
	g := &governance.Governance{
		KeyCache:    hKeys(t),
		BudgetCache: hBudgets(t, hBudgetCfg("budget-1", 10_000)),
		UsageBuffer: usage.NewUsageBuffer(10),
	}

	RegisterHooks(engine, g, hCatalog(map[kinds.Provider][]string{
		kinds.ProviderOpenAI: {hModel},
	}))

	// Admission runs model access then the budget check; settlement runs after
	// the provider, so a request that never reached one is never charged.
	rctx := withPolicy(t, hRctx(t, nil), hKey("id-1", "dk-a"))
	rctx.RequestedModel = hModel
	rctx.BudgetRef = "budget-1"

	require.Nil(t, engine.RunPreCallHooks(rctx))
	assert.Equal(t, hModel, rctx.Modelkey.ModelName, "the model-access hook ran")

	rctx.Usage = &kinds.Usage{InputTokens: 10, OutputTokens: 5}
	rctx.Cost = 0.002
	engine.RunPostProviderHooks(rctx)

	assert.Equal(t, 1, g.UsageBuffer.Len(), "the record hook is on the post-provider stage")
	budget, found := g.BudgetCache.LookupBudget("budget-1")
	require.True(t, found)
	assert.Equal(t, kinds.ToNanoUSD(0.002), budget.WindowCost.Load())
}

// The budget check is on the admission stage, so an exhausted budget stops the
// request before a provider is ever selected.
func TestRegisterHooksBudgetBlocksAdmission(t *testing.T) {
	engine := hooks.NewHookEngine(zap.NewNop())
	bc := hBudgets(t, hBudgetCfg("budget-1", 100))
	budget, found := bc.LookupBudget("budget-1")
	require.True(t, found)
	budget.RecordUsage(500)

	g := &governance.Governance{
		KeyCache: hKeys(t), BudgetCache: bc,
	}
	RegisterHooks(engine, g, hCatalog(map[kinds.Provider][]string{
		kinds.ProviderOpenAI: {hModel},
	}))

	rctx := withPolicy(t, hRctx(t, nil), hKey("id-1", "dk-a"))
	rctx.RequestedModel = hModel
	rctx.BudgetRef = "budget-1"

	derr := engine.RunPreCallHooks(rctx)
	require.NotNil(t, derr)
	assert.Equal(t, errs.CodeBudgetExceeded, derr.Code)
}
