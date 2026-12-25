import type { Budget } from '@/features/budgets/api'
import {
  isEnforced,
  limitMoney,
  limitState,
  percent,
  resetsSoon,
  usedRatio,
  windowAdjective,
} from '@/features/budgets/budget'

export interface BudgetIssue {
  id: string
  title: string
  detail: string
  to: string
}

// Budgets at 80% of their limit or past it, the fullest first.
export function budgetIssues(budgets: Budget[], now = Date.now()): BudgetIssue[] {
  return budgets
    .map((b) => ({ b, ratio: usedRatio(b) }))
    .filter(({ ratio }) => limitState(ratio) !== 'ok')
    .sort((x, y) => y.ratio - x.ratio || x.b.name.localeCompare(y.b.name))
    .map(({ b, ratio }) => {
      const stops = isEnforced(b)
      const budget = `its ${limitMoney(b.budget_limit)} ${windowAdjective(b.budget_duration)} budget`
      const over = ratio >= 1
      return {
        id: b.id,
        title: !over
          ? `${b.name} has used ${percent(ratio)} of ${budget}`
          : stops
            ? `${b.name} has used up ${budget}`
            : `${b.name} is over ${budget}`,
        detail: `${
          !over
            ? stops
              ? 'Requests stop at the limit.'
              : 'Requests continue at the limit.'
            : stops
              ? 'Its requests are refused.'
              : 'Requests still go through.'
        } Resets ${resetsSoon(b, now)}.`,
        to: `/governance/budgets/${encodeURIComponent(b.id)}`,
      }
    })
}
