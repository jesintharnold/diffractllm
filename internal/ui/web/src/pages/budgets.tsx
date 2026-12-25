import { Plus, Wallet } from 'lucide-react'
import { useCallback } from 'react'
import { ListCard } from '@/components/card'
import { DataTable, type Column } from '@/components/data-table'
import { EmptyState } from '@/components/empty-state'
import { FilterChip } from '@/components/filter-chip'
import { PageBody } from '@/components/layout/page-body'
import { PageHeader } from '@/components/layout/page-header'
import { NeedsAttention } from '@/components/needs-attention'
import { CardFooter, Pager } from '@/components/pager'
import { SearchInput } from '@/components/search-input'
import { Button } from '@/components/ui/button'
import { useBudgets, type Budget } from '@/features/budgets/api'
import { budgetIssues } from '@/features/budgets/attention'
import { isEnforced, limitState, resetsSoon, usedRatio } from '@/features/budgets/budget'
import { BudgetPanel } from '@/features/budgets/budget-panel'
import { BudgetUse } from '@/features/budgets/budget-use'
import { useKeyList } from '@/features/keys/api'
import { useClock } from '@/lib/clock'
import { pageOf, useUrlState } from '@/lib/use-url-state'

const PAGE = 10

const STATUS = [
  { value: 'ok', label: 'Within limit' },
  { value: 'near', label: 'Near the limit' },
  { value: 'reached', label: 'Over limit' },
]

// 06.1 · Budgets: which ones are close to their limit, then every budget, the fullest first.
export default function BudgetsPage() {
  const budgets = useBudgets()
  const keys = useKeyList().data?.virtual_keys
  const now = useClock(60_000)
  const { get, set } = useUrlState()

  // A budget can have an old key that is off and a working one; the working one counts.
  const keyOf = (b: Budget) => {
    const own = keys?.filter((k) => k.budget_id === b.id)
    return own?.find((k) => k.is_active) ?? own?.[0]
  }
  const q = get('q').toLowerCase()
  const status = get('status')
  const all = budgets.data ?? []
  const matches = all
    .filter(
      (b) =>
        [b.name, keyOf(b)?.client_id ?? ''].some((text) => text.toLowerCase().includes(q)) &&
        (!status || limitState(usedRatio(b)) === status),
    )
    .sort((a, b) => usedRatio(b) - usedRatio(a) || a.name.localeCompare(b.name))
  const page = Math.min(pageOf(get('page')), Math.max(1, Math.ceil(matches.length / PAGE)))
  const unused = keys ? all.filter((b) => !keyOf(b)).length : 0
  const search = useCallback(
    (text: string) => {
      set({ q: text, page: '' })
    },
    [set],
  )

  const columns: Column<Budget>[] = [
    {
      key: 'budget',
      label: 'Budget',
      width: 'w-auto',
      cell: (b) => <span className="font-medium">{b.name}</span>,
    },
    {
      key: 'key',
      label: 'Used by',
      width: 'w-[18%]',
      priority: 2,
      cell: (b) => {
        const k = keyOf(b)
        if (k?.is_active) return k.client_id
        return (
          <span className="text-muted-foreground">
            {k ? `${k.client_id}, off` : keys ? 'Not used' : '–'}
          </span>
        )
      },
    },
    {
      key: 'spent',
      label: 'Spent',
      width: 'w-[56%] @min-[640px]:w-[30%]',
      cell: (b) => <BudgetUse budget={b} />,
    },
    {
      key: 'resets',
      label: 'Resets',
      width: 'w-[104px]',
      priority: 2,
      cell: (b) => resetsSoon(b, now),
    },
    {
      key: 'limit',
      label: 'At the limit',
      width: 'w-[148px]',
      priority: 3,
      cell: (b) => (isEnforced(b) ? 'Requests stop' : 'Requests continue'),
    },
  ]

  const create = (
    <Button
      onClick={() => {
        set({ new: '1' })
      }}
    >
      <Plus />
      Create budget
    </Button>
  )

  return (
    <>
      <PageHeader title="Budgets" actions={create} />
      <PageBody>
        <NeedsAttention
          icon={() => <Wallet className="size-4" />}
          items={budgetIssues(all, now).map((i) => ({ ...i, action: 'Review' }))}
        />
        {budgets.data && all.length === 0 ? (
          <ListCard>
            <EmptyState icon={Wallet} title="No budgets yet" action={create}>
              Every virtual key needs a budget. Create one first, then the key.
            </EmptyState>
          </ListCard>
        ) : (
          <>
            <div className="flex flex-wrap items-center gap-2.5">
              <SearchInput
                label="Search by budget or key"
                value={get('q')}
                onChange={search}
                className="min-w-60 flex-1"
              />
              <FilterChip
                label="Status"
                value={status}
                options={STATUS}
                onChange={(next) => {
                  set({ status: next, page: '' })
                }}
              />
            </div>
            <ListCard>
              <DataTable
                label="Budgets"
                columns={columns}
                rows={matches.slice((page - 1) * PAGE, page * PAGE)}
                rowKey={(b) => b.id}
                rowHref={(b) => `/governance/budgets/${encodeURIComponent(b.id)}`}
                rowLabel={(b) => `Open ${b.name}`}
                height="lg"
                chevron
                loading={budgets.isPending}
                loadingRows={6}
                failure={budgets}
                empty={
                  <EmptyState
                    title="No budgets match"
                    action={
                      <Button
                        variant="outline"
                        onClick={() => {
                          set({ q: '', status: '', page: '' })
                        }}
                      >
                        Clear filters
                      </Button>
                    }
                  >
                    Try another name or remove a filter.
                  </EmptyState>
                }
              />
              {matches.length > PAGE || matches.length !== all.length ? (
                matches.length > 0 && (
                  <Pager
                    page={page}
                    size={PAGE}
                    total={matches.length}
                    noun={matches.length === 1 ? 'budget' : 'budgets'}
                    onPage={(next) => {
                      set({ page: next === 1 ? '' : String(next) })
                    }}
                  />
                )
              ) : (
                <CardFooter>
                  {budgets.data
                    ? `${String(all.length)} ${all.length === 1 ? 'budget' : 'budgets'}${unused > 0 ? `, ${String(unused)} not used` : ''}`
                    : ''}
                </CardFooter>
              )}
            </ListCard>
          </>
        )}
      </PageBody>
      <BudgetPanel
        open={get('new') === '1'}
        onOpenChange={() => {
          set({ new: '' })
        }}
      />
    </>
  )
}
