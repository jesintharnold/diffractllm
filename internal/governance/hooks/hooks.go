package hooks

import (
	"diffractllm/internal/core/hooks"
	"diffractllm/internal/governance"
)

func RegisterHooks(engine *hooks.HookEngine, governance *governance.Governance, catalog ModelLookup) {
	engine.AddPreCallHook(NewModelAccessHook(catalog))
	engine.AddPreCallHook(NewBudgetCheckHook(governance.BudgetCache))
	engine.AddPostProviderHook(NewRecordHook(governance.BudgetCache, governance.UsageBuffer))
}
