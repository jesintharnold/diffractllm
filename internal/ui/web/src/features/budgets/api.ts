import { keepPreviousData, useQuery, type QueryKey } from '@tanstack/react-query'
import { API } from '@/app/endpoints'
import { apiDelete, apiGet, apiSend } from '@/lib/api'
import { windowParams, type RangeWindow } from '@/lib/time-range'
import { useWrite } from '@/lib/use-write'

// core.Budget. Money is nano-USD here, unlike the metrics endpoints, which send USD.
export interface Budget {
  id: string
  name: string
  budget_limit: number
  budget_unit: string
  budget_duration: string
  last_budget_refresh_at: string
  enforce?: boolean
  total_spend?: number
  request_count?: number
  status?: 'unbound' | 'bound' | 'released'
  created_at?: string
}

export interface BudgetInput {
  name: string
  budget_limit: number
  budget_duration: string
  enforce: boolean
  last_budget_refresh_at?: string // when the first window started; now, when left out
}

// An update sends only what changed. The name is fixed once created.
export type BudgetPatch = Partial<Omit<BudgetInput, 'name' | 'last_budget_refresh_at'>>

// GET /v1/admin/metrics/budgets/:id. Spend per bucket, plus each bucket split by provider and model
// (sparse: a quiet bucket has no rows) so one response serves the chart and the breakdown.
export interface SpendPoint {
  t: string
  spend_usd: number
  requests: number
}

export interface SpendRow extends SpendPoint {
  provider: string
  model: string
}

export interface BudgetSpend {
  budget_id: string
  from: string
  to: string
  bucket_seconds: number
  points: SpendPoint[]
  breakdown: SpendRow[]
}

const BUDGETS = ['governance', 'budgets'] as const

export function useBudgets() {
  return useQuery({
    queryKey: BUDGETS,
    queryFn: ({ signal }) => apiGet<Budget[]>(API.admin.budgets, undefined, signal),
    refetchInterval: 30_000,
  })
}

export function useBudget(id: string) {
  return useQuery({
    queryKey: [...BUDGETS, id],
    queryFn: ({ signal }) => apiGet<Budget>(API.admin.budget(id), undefined, signal),
    enabled: id !== '',
    retry: false,
    refetchInterval: 30_000,
  })
}

// Metrics can be switched off (503): callers show the failure inside the card. `bucket` (seconds) picks
// the bar size when drilling in; `zone` makes bars start on the viewer's hours and midnights.
export function useBudgetSpend(
  id: string,
  window: RangeWindow,
  view: { bucket?: number; zone: string },
) {
  const params = { ...windowParams(window), bucket: view.bucket, tz: view.zone }
  return useQuery({
    queryKey: [
      'metrics',
      'budget-spend',
      id,
      params.from,
      params.to,
      params.bucket ?? 'auto',
      params.tz,
    ],
    queryFn: ({ signal }) => apiGet<BudgetSpend>(API.admin.metrics.budgetSpend(id), params, signal),
    enabled: id !== '',
    placeholderData: keepPreviousData,
    retry: false,
  })
}

const REFRESH: [QueryKey] = [['governance']]

export const useCreateBudget = () =>
  useWrite((body: BudgetInput) => apiSend<Budget>('POST', API.admin.budgets, body), REFRESH)

export const useUpdateBudget = () =>
  useWrite(
    ({ id, patch }: { id: string; patch: BudgetPatch }) =>
      apiSend<Budget>('PUT', API.admin.budget(id), patch),
    REFRESH,
  )

// It does not wait: the page of the budget is left at once.
export const useDeleteBudget = () =>
  useWrite((id: string) => apiDelete(API.admin.budget(id)), REFRESH, { wait: false })
