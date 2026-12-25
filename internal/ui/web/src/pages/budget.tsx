import { ChevronRight, KeyRound, Pencil, Wallet } from 'lucide-react'
import { useState } from 'react'
import { Link, useParams } from 'react-router'
import { Card, CardHeader } from '@/components/card'
import { TimeChartSkeleton } from '@/components/charts/time-chart'
import { DetailsList } from '@/components/details-list'
import { EmptyState } from '@/components/empty-state'
import { InlineAlert } from '@/components/inline-alert'
import { KpiStrip, type Kpi } from '@/components/kpi-strip'
import { PageBody } from '@/components/layout/page-body'
import { PageHeader } from '@/components/layout/page-header'
import { Button } from '@/components/ui/button'
import { useBudget, type Budget } from '@/features/budgets/api'
import {
  isEnforced,
  limitMoney,
  money,
  perWindow,
  percent,
  resetAt,
  resetRhythm,
  span,
  toUSD,
  usedRatio,
  usedUpAt,
  windowLength,
  windowName,
  windowSeconds,
} from '@/features/budgets/budget'
import { BudgetPanel } from '@/features/budgets/budget-panel'
import { DeleteBudget } from '@/features/budgets/delete-budget'
import { SpendSection } from '@/features/budgets/spend-section'
import { useKeyList, type VirtualKey } from '@/features/keys/api'
import { ApiError } from '@/lib/api'
import { useClock } from '@/lib/clock'
import { formatCount, formatUSD } from '@/lib/format'
import { formatInZone, useTimezone } from '@/lib/timezone'

const BACK = { to: '/governance/budgets', label: 'Budgets' }

function UsedBy({ k }: { k: VirtualKey }) {
  return (
    <Link
      to={`/governance/virtual-keys/${encodeURIComponent(k.id)}`}
      className="flex h-8 min-w-0 items-center gap-2 rounded-lg border bg-card px-2.5 text-xs transition-colors outline-none hover:bg-nav-selected focus-visible:ring-2 focus-visible:ring-ring"
    >
      <KeyRound className="size-3.5 shrink-0 text-muted-foreground" aria-hidden />
      <span className="hidden text-muted-foreground md:inline">Used by key</span>
      <span className="truncate font-semibold">{k.client_id}</span>
      <span className="hidden font-mono text-muted-foreground xl:inline">{k.display_prefix}…</span>
      {!k.is_active && <span className="text-muted-foreground">off</span>}
      <ChevronRight className="size-3.5 shrink-0" aria-hidden />
    </Link>
  )
}

const LABELS = ['Spent', 'Left', 'Resets in', 'Requests']

function numbers(b: Budget, zone: string, now: number): Kpi[] {
  const spent = b.total_spend ?? 0
  const requests = b.request_count ?? 0
  const left = b.budget_limit - spent
  const at = usedUpAt(b, now)
  const end = resetAt(b)
  const stops = isEnforced(b)
  return [
    {
      label: 'Spent',
      value: money(spent),
      detail: `${percent(usedRatio(b))} of ${limitMoney(b.budget_limit)} ${perWindow(b.budget_duration)}`,
    },
    {
      label: 'Left',
      value: money(Math.max(left, 0)),
      warn: left <= 0 || at !== null ? 'Needs attention' : undefined,
      detail:
        left <= 0
          ? stops
            ? 'Requests are refused until it resets'
            : `${money(-left)} over the limit`
          : at !== null
            ? `Used up around ${formatInZone(new Date(at), zone, at - now < 86_400_000 ? 'HH:mm' : 'MMM d')} at this pace`
            : 'Lasts until the reset at this pace',
    },
    {
      label: 'Resets in',
      value: end === null ? undefined : end <= now ? 'Now' : span(end - now),
      detail: resetRhythm(b, zone),
    },
    {
      label: 'Requests',
      value: formatCount(requests),
      detail:
        requests > 0 ? `${formatUSD(toUSD(spent) / requests).value} per request` : 'In this window',
    },
  ]
}

function Details({ b }: { b: Budget }) {
  const { zone } = useTimezone()
  const at = (ms: number) => formatInZone(new Date(ms), zone, 'MMM d, yyyy, HH:mm')
  const seconds = windowSeconds(b.budget_duration)
  const end = resetAt(b)
  const created = b.created_at ? new Date(b.created_at) : null
  const length = seconds === null ? '' : windowLength(seconds).replace(' h', ' hours')
  const name = windowName(b.budget_duration)
  return (
    <Card className="flex flex-col gap-3.5 p-[18px]">
      <CardHeader title="Details" />
      <DetailsList
        items={[
          { label: 'Limit', value: money(b.budget_limit) },
          { label: 'Window', value: name.startsWith('Every') ? name : `${name}, ${length}` },
          { label: 'Window started', value: at(new Date(b.last_budget_refresh_at).getTime()) },
          { label: 'Next reset', value: end === null ? '–' : at(end) },
          { label: 'At the limit', value: isEnforced(b) ? 'Requests stop' : 'Requests continue' },
          ...(created && created.getFullYear() > 2000
            ? [{ label: 'Created', value: formatInZone(created, zone, 'MMM d, yyyy') }]
            : []),
        ]}
      />
    </Card>
  )
}

// 06.2 · one budget: how it stands in this window, how it got there and what it went on.
export default function BudgetPage() {
  const { id = '' } = useParams()
  const budget = useBudget(id)
  const keys = useKeyList().data?.virtual_keys.filter((k) => k.budget_id === id)
  const key = keys?.find((k) => k.is_active) ?? keys?.[0]
  const { zone } = useTimezone()
  const now = useClock(30_000)
  const [open, setOpen] = useState<'edit' | 'delete' | null>(null)
  const close = () => {
    setOpen(null)
  }
  const b = budget.data
  const missing = budget.error instanceof ApiError && budget.error.status === 404

  return (
    <>
      <PageHeader
        title={b?.name ?? 'Budget'}
        icon={<Wallet className="size-4" />}
        back={BACK}
        badges={b && key && <UsedBy k={key} />}
        actions={
          b && (
            <>
              <Button
                variant="outline"
                onClick={() => {
                  setOpen('edit')
                }}
              >
                <Pencil />
                Edit budget
              </Button>
              <Button
                variant="danger"
                onClick={() => {
                  setOpen('delete')
                }}
              >
                Delete
              </Button>
            </>
          )
        }
      />
      <PageBody>
        {b ? (
          <>
            <KpiStrip label="This window" items={numbers(b, zone, now)} />
            <SpendSection budget={b} details={<Details b={b} />} />
          </>
        ) : missing ? (
          <Card>
            <EmptyState
              icon={Wallet}
              title="This budget does not exist"
              action={
                <Button variant="outline" asChild>
                  <Link to={BACK.to}>View all budgets</Link>
                </Button>
              }
            >
              It was deleted, or the address is wrong.
            </EmptyState>
          </Card>
        ) : budget.isError ? (
          <InlineAlert
            tone="bad"
            title="The budget did not load"
            retrying={budget.isFetching}
            onRetry={() => void budget.refetch()}
          >
            {budget.error.message}
          </InlineAlert>
        ) : (
          <>
            <KpiStrip label="This window" loading items={LABELS.map((label) => ({ label }))} />
            <Card className="flex flex-col gap-3.5 p-4 md:p-5" aria-busy>
              <CardHeader title="Spend" />
              <TimeChartSkeleton />
            </Card>
          </>
        )}
      </PageBody>
      {b && (
        <>
          <BudgetPanel budget={b} open={open === 'edit'} onOpenChange={close} />
          <DeleteBudget budget={b} usedBy={key} open={open === 'delete'} onOpenChange={close} />
        </>
      )}
    </>
  )
}
