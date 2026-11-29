package hooks

import (
	"go.uber.org/zap"

	"diffractllm/internal/core/errs"
	"diffractllm/internal/core/reqctx"
	"diffractllm/internal/governance/budget"
	"diffractllm/internal/logging"
)

type BudgetHook struct {
	BudgetCache *budget.BudgetCache
	logger      *zap.Logger
}

func NewBudgetCheckHook(budgetcache *budget.BudgetCache) *BudgetHook {
	return &BudgetHook{BudgetCache: budgetcache, logger: logging.For("governance")}
}

func (b *BudgetHook) Name() string { return "budget" }

func (b *BudgetHook) Execute(rctx *reqctx.DiffractLLMContext) *errs.DiffractLLMError {
	if !rctx.RequestKind.IsBillable() {
		return nil
	}

	if rctx.BudgetRef == "" {
		return errs.NewInvalidBudget("budget reference not set on virtual key")
	}

	budget, ok := b.BudgetCache.LookupBudget(rctx.BudgetRef)
	if !ok {
		return errs.NewInvalidBudget(rctx.BudgetRef)
	}

	if !budget.CheckBudgetUsage() {
		b.logger.Debug("budget exceeded", zap.String("client", rctx.ClientID), zap.String("budget_ref", rctx.BudgetRef))
		return errs.NewBudgetExceeded("window spend reached the budget limit")
	}
	b.logger.Debug("budget ok", zap.String("client", rctx.ClientID), zap.String("budget_ref", rctx.BudgetRef))
	return nil
}
