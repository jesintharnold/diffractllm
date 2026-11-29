package hooks

import (
	"go.uber.org/zap"

	"diffractllm/internal/core/errs"
	"diffractllm/internal/core/kinds"
	"diffractllm/internal/core/reqctx"
	"diffractllm/internal/governance/budget"
	"diffractllm/internal/governance/usage"
	"diffractllm/internal/logging"
)

type RecordHook struct {
	budgetcache *budget.BudgetCache
	usage       *usage.UsageBuffer
	logger      *zap.Logger
}

func NewRecordHook(budgetcache *budget.BudgetCache, UsageBuffer *usage.UsageBuffer) *RecordHook {
	return &RecordHook{budgetcache: budgetcache, usage: UsageBuffer, logger: logging.For("governance")}
}

func (r *RecordHook) Name() string { return "record_usage" }

func (r *RecordHook) Execute(rctx *reqctx.DiffractLLMContext) *errs.DiffractLLMError {
	if rctx.Usage == nil {
		return nil
	}

	nano := kinds.ToNanoUSD(rctx.Cost)

	r.usage.Append(usage.UsageRecord{
		ClientID:       rctx.ClientID,
		BudgetID:       rctx.BudgetRef,
		Backend:        string(rctx.Modelkey.Provider),
		ModelID:        rctx.UpstreamModel,
		ModelName:      rctx.Modelkey.ModelName,
		InputTokens:    rctx.Usage.InputTokens,
		OutputTokens:   rctx.Usage.OutputTokens,
		ResponseBytes:  rctx.ResponseBytes,
		ResponseStatus: rctx.ResponseStatus,
		Cost:           nano,
		RequestedAt:    rctx.StartedAt,
	})

	if budget, ok := r.budgetcache.LookupBudget(rctx.BudgetRef); ok {
		budget.RecordUsage(nano)
	}
	return nil

}
