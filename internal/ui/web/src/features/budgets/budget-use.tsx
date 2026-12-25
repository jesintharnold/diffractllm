import { UsageBar } from '@/components/usage-bar'
import type { Budget } from '@/features/budgets/api'
import { limitMoney, limitState, money, perWindow, usedRatio } from '@/features/budgets/budget'

// "$412.39 of $500 a day" above its bar, for a cell of a table.
export function BudgetUse({ budget: b }: { budget: Budget }) {
  const state = limitState(usedRatio(b))
  return (
    <span className="flex max-w-60 flex-col gap-1.5">
      <span className="flex justify-between gap-2 text-xs">
        <span className="truncate">
          <span className="font-semibold">{money(b.total_spend ?? 0)}</span> of{' '}
          {limitMoney(b.budget_limit)} {perWindow(b.budget_duration)}
        </span>
        {state === 'reached' && <span className="text-status-5xx-text">Over limit</span>}
      </span>
      <UsageBar ratio={usedRatio(b)} state={state} label={`Budget used, ${b.name}`} />
    </span>
  )
}
