import { KpiStrip, type Kpi, type KpiChange } from '@/components/kpi-strip'
import { useOverviewStats } from '@/features/metrics/api'
import {
  countParts,
  formatCompact,
  formatCount,
  formatLatency,
  formatPercent,
  formatText,
  formatUSD,
} from '@/lib/format'
import type { RangeWindow } from '@/lib/time-range'

const HOUR_MS = 3_600_000
const WORSE_POINTS = 0.1 // error rate, in percentage points
const WORSE_LATENCY = 0.1 // p95, as a share of what it was

// The difference with the period before. More traffic is neither good nor bad, so it stays neutral.
function relative(now: number, before: number): KpiChange | undefined {
  const share = Math.abs(now - before) / before
  if (!Number.isFinite(share) || share < 0.0005) return undefined
  return { up: now > before, text: `${(share * 100).toFixed(1)}%`, tone: 'neutral' }
}

// The key numbers of a window beside those of the equally long window just before it. A failed load
// shows dashes; the page says why.
export function KpiRow({ window }: { window: RangeWindow }) {
  const span = window.to.getTime() - window.from.getTime()
  const stats = useOverviewStats(window)
  const before = useOverviewStats({
    from: new Date(window.from.getTime() - span),
    to: window.from,
  })
  const s = stats.data
  const b = before.data?.requests && !before.isPlaceholderData ? before.data : undefined
  // Without a request there is no latency and no average: 0 would read as "fast" and "free".
  const served = s && s.requests > 0 ? s : undefined

  let errors: KpiChange | undefined
  let latency: KpiChange | undefined
  if (served && b) {
    const points = (served.error_rate - b.error_rate) * 100
    if (Math.abs(points) >= 0.05) {
      errors = {
        up: points > 0,
        text: `${Math.abs(points).toFixed(1)} pp`,
        tone: points < 0 ? 'good' : points >= WORSE_POINTS ? 'bad' : 'neutral',
      }
    }
    const ms = served.p95_latency_ms - b.p95_latency_ms
    if (Math.abs(ms) >= 1) {
      latency = {
        up: ms > 0,
        text: formatText(formatLatency(Math.abs(ms))),
        tone: ms < 0 ? 'good' : ms >= b.p95_latency_ms * WORSE_LATENCY ? 'bad' : 'neutral',
      }
    }
  }

  const short = span <= HOUR_MS
  const rate = (s?.requests ?? 0) / (span / (short ? 60_000 : HOUR_MS))
  const items: Kpi[] = [
    {
      label: 'Requests',
      value: s && formatText(countParts(s.requests)),
      change: s && b && relative(s.requests, b.requests),
      detail:
        served &&
        `${rate < 1 ? 'under 1' : formatCount(Math.round(rate))} per ${short ? 'minute' : 'hour'}`,
    },
    {
      label: 'Error rate',
      value: served && formatText(formatPercent(served.error_rate)),
      change: errors,
      detail:
        served &&
        `${formatCount(served.client_errors)} client, ${formatCount(served.server_errors)} server`,
    },
    {
      label: 'p95 latency',
      value: served && formatText(formatLatency(served.p95_latency_ms)),
      change: latency,
      detail: served && `p99 ${formatText(formatLatency(served.p99_latency_ms))}`,
    },
    {
      label: 'Tokens',
      value: s && formatText(formatCompact(s.total_tokens)),
      change: s && b && relative(s.total_tokens, b.total_tokens),
      detail:
        served && `${formatText(formatCompact(served.total_tokens / served.requests))} per request`,
    },
    {
      label: 'Spend',
      value: s && formatUSD(s.spend_usd).value,
      change: s && b && relative(s.spend_usd, b.spend_usd),
      detail: served && `${formatUSD(served.spend_usd / served.requests).value} per request`,
    },
  ]

  return (
    <KpiStrip
      label="Key metrics"
      items={items}
      loading={stats.isPending}
      stale={stats.isPlaceholderData}
    />
  )
}
