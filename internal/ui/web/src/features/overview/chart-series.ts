import type { TooltipRow } from '@/components/charts/chart-tooltip'
import type { Series, TimePoint } from '@/components/charts/time-chart'
import type { RequestSummary } from '@/features/metrics/api'
import type { StatusFilter } from '@/features/requests/api'
import { formatCount } from '@/lib/format'
import { statusReason, statusTone } from '@/lib/http-status'
import { CANCELLED_COLOR, providerColor, providerLabel, sortProviders } from '@/lib/provider-colors'

export type StatusView = Exclude<StatusFilter, 'success' | 'cancelled'>
export type Split = 'status' | 'provider' | 'model'

type Bucket = RequestSummary['points'][number]
type Share = Bucket['models'][number] | Bucket['providers'][number]

const SUCCESS: Series = { key: 'success', label: 'Success', color: 'var(--status-2xx)' }
const CANCELLED: Series = { key: 'cancelled', label: 'Cancelled', color: CANCELLED_COLOR }
const CLIENT: Series = { key: 'client', label: '4xx Client error', color: 'var(--status-4xx)' }
const SERVER: Series = { key: 'server', label: '5xx Server error', color: 'var(--status-5xx)' }

const BY_STATUS: Record<StatusView, Series[]> = {
  '': [SUCCESS, CANCELLED, CLIENT, SERVER],
  error: [CLIENT, SERVER],
  '4xx': [CLIENT],
  '5xx': [SERVER],
}

const TOP_MODELS = 4 // as many as have a colour of their own

const sum = (counts: { count: number }[]) => counts.reduce((n, c) => n + c.count, 0)
const all = (s: Share) => s.success + s.errors + s.cancelled
const totalOf = (p: Bucket) => sum(p.statuses) + p.cancelled

// Success, cancelled, 4xx and 5xx of every bucket. They always add up to the bucket's requests.
export function statusSeries(buckets: Bucket[], view: StatusView) {
  const points: TimePoint[] = buckets.map((p) => {
    const client = sum(p.statuses.filter((s) => s.status >= 400 && s.status < 500))
    return {
      t: p.t,
      values: {
        success: sum(p.statuses) - p.errors,
        cancelled: p.cancelled,
        client,
        server: p.errors - client,
      },
    }
  })
  return { points, series: BY_STATUS[view] }
}

// One line per provider or model. What ended before the gateway chose one is "Not routed", so the
// lines still add up to every request.
export function shareSeries(buckets: Bucket[], split: Exclude<Split, 'status'>) {
  const shares = (p: Bucket) =>
    split === 'provider'
      ? p.providers.map((s) => ({ name: s.provider, count: all(s) }))
      : p.models.map((s) => ({ name: s.model, count: all(s) }))

  const totals = new Map<string, number>()
  for (const p of buckets) {
    for (const { name, count } of shares(p)) totals.set(name, (totals.get(name) ?? 0) + count)
  }
  const ranked = [...totals.keys()].sort(
    (a, b) => (totals.get(b) ?? 0) - (totals.get(a) ?? 0) || a.localeCompare(b),
  )
  const names = split === 'provider' ? sortProviders(ranked) : ranked.slice(0, TOP_MODELS)
  const byName = names.toSorted() // a model keeps its colour when only the ranking changes
  const lines: Series[] = names.map((name) => ({
    key: `name:${name}`, // never meets a key below
    label: split === 'provider' ? providerLabel(name) : name,
    color:
      split === 'provider'
        ? providerColor(name)
        : `var(--series-${String(byName.indexOf(name) + 1)})`,
  }))

  let unrouted = 0
  const points: TimePoint[] = buckets.map((p) => {
    const values: Record<string, number> = { other: 0 }
    for (const { name, count } of shares(p)) {
      if (names.includes(name)) values[`name:${name}`] = count
      else values.other = (values.other ?? 0) + count
    }
    values.none = totalOf(p) - sum(shares(p))
    unrouted += values.none
    return { t: p.t, values }
  })
  if (ranked.length > names.length) {
    lines.push({ key: 'other', label: 'Other models', color: 'var(--series-other)' })
  }
  if (unrouted > 0) lines.push({ key: 'none', label: 'Not routed', color: 'var(--chart-error)' })
  return { points, series: lines }
}

const TONE_COLOR = { good: SUCCESS, warn: CLIENT, bad: SERVER, neutral: CANCELLED }

// What the tooltip says about a bucket in the status view: one row per status code.
export function statusRows(p: Bucket, view: StatusView) {
  const shown = p.statuses.filter(({ status }) => {
    const client = status >= 400 && status < 500
    return view === '' || (view === '4xx' ? client : view === '5xx' ? status >= 500 : status >= 400)
  })
  const group = (status: number) => Math.floor(status / 100)
  const rows: TooltipRow[] = shown
    .toSorted((a, b) => group(a.status) - group(b.status) || b.count - a.count)
    .map(({ status, count }) => ({
      key: String(status),
      code: String(status),
      color: TONE_COLOR[statusTone(status)].color,
      label: statusReason(status),
      value: formatCount(count),
    }))
  if (view === '' && p.cancelled > 0) {
    rows.push({ ...CANCELLED, value: formatCount(p.cancelled) })
  }
  return {
    rows,
    total:
      view === ''
        ? { label: 'Total', value: formatCount(totalOf(p)) }
        : { label: 'Failed', value: `${formatCount(sum(shown))} of ${formatCount(totalOf(p))}` },
  }
}
