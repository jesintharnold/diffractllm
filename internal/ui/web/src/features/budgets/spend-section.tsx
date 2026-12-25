import { useMemo, type ReactNode } from 'react'
import { Card, CardHeader, ListCard } from '@/components/card'
import { TimeChart, TimeChartSkeleton, type TimePoint } from '@/components/charts/time-chart'
import { DataTable, type Column } from '@/components/data-table'
import { InlineAlert } from '@/components/inline-alert'
import { OptionMenu } from '@/components/option-menu'
import { ProviderName } from '@/components/provider-name'
import { useBudgetSpend, type Budget } from '@/features/budgets/api'
import { limitMoney, percent, resetAt, toUSD } from '@/features/budgets/budget'
import { aggregate, type ModelSpend } from '@/features/budgets/spend'
import { useClock } from '@/lib/clock'
import { formatCount, formatUSD } from '@/lib/format'
import { moneyTick, perBucket } from '@/lib/series'
import { MAX_RANGE_MS, MIN_RANGE_MS } from '@/lib/time-range'
import { useTimezone } from '@/lib/timezone'
import { useUrlState } from '@/lib/use-url-state'

const DAY_MS = 86_400_000
const PERIODS = { '1': 'Last 24 hrs', '7': 'Last 7 days', '30': 'Last 30 days' }
type Period = 'window' | keyof typeof PERIODS

// Below this share of the limit, bars drawn up to the limit are too low to see.
const MIN_SHARE = 0.05
const usd = (v: number) => formatUSD(v).value

// About twenty bars for the usual windows; the server picks for the others.
const bucketFor = (ms: number) =>
  ms === DAY_MS ? 3600 : ms === 7 * DAY_MS ? 28_800 : ms === 30 * DAY_MS ? 86_400 : undefined

// The spend of a budget: a running total against the limit for the current window, or the spend per
// interval for a longer look back. The table under it says which models it went on.
export function SpendSection({ budget: b, details }: { budget: Budget; details: ReactNode }) {
  const { zone } = useTimezone()
  const now = useClock(60_000)
  const { get, set } = useUrlState()
  const start = new Date(b.last_budget_refresh_at).getTime()
  const end = resetAt(b) ?? now
  const fits = end - start <= MAX_RANGE_MS // the metrics cover at most 90 days at a time
  const asked = get('period')
  const period: Period = asked in PERIODS ? (asked as keyof typeof PERIODS) : fits ? 'window' : '30'
  const running = period === 'window'

  const range = useMemo(() => {
    const from = running ? Math.min(start, now - MIN_RANGE_MS) : now - Number(period) * DAY_MS
    return { from: new Date(from), to: new Date(now) }
  }, [running, start, now, period])
  const spend = useBudgetSpend(b.id, range, {
    zone,
    bucket: bucketFor(running ? end - start : Number(period) * DAY_MS),
  })
  const data = spend.data
  const step = (data?.bucket_seconds ?? 0) * 1000

  const { points, ahead } = useMemo(() => {
    const kept = (data?.points ?? []).filter((p) => !running || Date.parse(p.t) + step > start)
    const totals = kept.reduce<number[]>(
      (sums, p) => [...sums, (sums.at(-1) ?? 0) + p.spend_usd],
      [],
    )
    const past = kept.map((p, i): TimePoint => {
      const key = running && i === kept.length - 1 ? 'now' : 'spend'
      return { t: p.t, values: { [key]: running ? (totals[i] ?? 0) : p.spend_usd } }
    })
    const future: TimePoint[] = []
    const last = Date.parse(kept.at(-1)?.t ?? '')
    for (let t = last + step; running && step > 0 && t < end; t += step) {
      future.push({ t: new Date(t).toISOString(), values: {} })
    }
    return { points: [...past, ...future], ahead: future.length }
  }, [data, running, start, end, step])

  const models = aggregate(
    (data?.breakdown ?? []).filter((r) => !running || Date.parse(r.t) + step > start),
  )
  const total = models.reduce((sum, m) => sum + m.spend_usd, 0)
  const limit = toUSD(b.budget_limit)
  const tiny = running && total > 0 && total < limit * MIN_SHARE
  const title = running ? 'this window' : PERIODS[period].toLowerCase()

  const columns: Column<ModelSpend>[] = [
    {
      key: 'model',
      label: 'Model',
      width: 'w-auto',
      cell: (m) => <span className="font-medium">{m.model || 'Unknown'}</span>,
    },
    {
      key: 'provider',
      label: 'Provider',
      width: 'w-[22%]',
      priority: 2,
      cell: (m) => <ProviderName provider={m.provider} />,
    },
    {
      key: 'requests',
      label: 'Requests',
      width: 'w-[96px]',
      align: 'right',
      priority: 2,
      cell: (m) => <span className="font-mono text-xs">{formatCount(m.requests)}</span>,
    },
    {
      key: 'spend',
      label: 'Spend',
      width: 'w-[96px]',
      align: 'right',
      cell: (m) => <span className="font-mono text-xs">{usd(m.spend_usd)}</span>,
    },
    {
      key: 'share',
      label: 'Share',
      width: 'w-[76px]',
      align: 'right',
      cell: (m) => (
        <span className="font-mono text-xs text-muted-foreground">
          {total > 0 ? percent(m.spend_usd / total) : '–'}
        </span>
      ),
    },
  ]

  return (
    <>
      <Card className="flex flex-col gap-3.5 p-4 md:p-5" aria-busy={spend.isFetching}>
        <CardHeader
          title="Spend"
          note={
            data &&
            [
              running ? 'running total' : perBucket(data.bucket_seconds),
              tiny && `limit ${limitMoney(b.budget_limit)}`,
              zone,
            ]
              .filter(Boolean)
              .join(', ')
          }
        >
          <OptionMenu<Period>
            label="Period"
            value={period}
            options={[
              ...(fits ? [{ value: 'window' as const, label: 'This window' }] : []),
              ...(['1', '7', '30'] as const).map((value) => ({ value, label: PERIODS[value] })),
            ]}
            onChange={(next) => {
              set({ period: next === 'window' ? '' : next })
            }}
          />
        </CardHeader>
        {spend.isError && !data ? (
          <InlineAlert
            tone="bad"
            title="The spend did not load"
            retrying={spend.isFetching}
            onRetry={() => void spend.refetch()}
          >
            {spend.error.message}
          </InlineAlert>
        ) : !data ? (
          <TimeChartSkeleton />
        ) : (
          <TimeChart
            label={running ? 'Spend in this window, running total' : `Spend ${title}`}
            points={points}
            series={[
              { key: 'spend', label: 'Spend', color: 'var(--status-2xx)' },
              { key: 'now', label: 'Spend', color: 'var(--status-4xx)' },
            ]}
            type="bar"
            bucketSeconds={data.bucket_seconds}
            range={
              running ? { from: new Date(points[0]?.t ?? now), to: new Date(end + step) } : range
            }
            live
            ahead={ahead}
            limit={
              running && !tiny
                ? { label: `Limit ${limitMoney(b.budget_limit)}`, value: limit }
                : undefined
            }
            zone={zone}
            format={usd}
            axisFormat={moneyTick}
            describe={(i) => {
              const p = data.points[data.points.length - (points.length - ahead) + i]
              const value = points[i]?.values
              if (!p || !value) return undefined
              return {
                rows: [
                  ...(running
                    ? [
                        {
                          key: 'total',
                          label: 'Total so far',
                          value: usd(value.spend ?? value.now ?? 0),
                        },
                      ]
                    : []),
                  {
                    key: 'spend',
                    label: running ? 'In this interval' : 'Spend',
                    value: usd(p.spend_usd),
                  },
                  { key: 'requests', label: 'Requests', value: formatCount(p.requests) },
                ],
              }
            }}
            empty="Nothing spent in this period"
          />
        )}
      </Card>
      <div className="grid items-start gap-4 lg:grid-cols-[minmax(0,1fr)_340px]">
        <ListCard>
          <CardHeader title="Spend by model" note={title} className="border-b px-[18px] py-2.5" />
          <DataTable
            label="Spend by model"
            columns={columns}
            rows={models}
            rowKey={(m) => `${m.provider}/${m.model}`}
            loading={spend.isPending}
            loadingRows={4}
            stale={spend.isPlaceholderData}
            failure={spend}
            empty={
              <p className="py-10 text-center text-sm text-muted-foreground">
                Nothing spent in this period
              </p>
            }
          />
        </ListCard>
        {details}
      </div>
    </>
  )
}
