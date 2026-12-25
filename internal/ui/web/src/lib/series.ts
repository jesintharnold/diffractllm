import { formatCompact, formatUSD } from '@/lib/format'
import { formatInZone } from '@/lib/timezone'

// Helpers for a time series drawn as bars, shared by every chart (Overview requests, budget spend).

const DAY_SECONDS = 86_400

// "$20" · "$1.5K" · "$0.0020", for a money axis.
export function moneyTick(v: number): string {
  if (v === 0) return '$0'
  if (v < 1) return formatUSD(v).value
  const f = formatCompact(v)
  return `$${f.value}${f.unit ?? ''}`
}

// "0" · "850" · "3K", for a count axis.
export function countTick(v: number): string {
  const f = formatCompact(v)
  return `${f.value}${f.unit ?? ''}`
}

// Three equal steps of 1, 2, 5 or 10 times a power of ten that hold the tallest bar.
export function niceStep(max: number): number {
  const raw = max > 0 ? max / 3 : 1
  const pow = 10 ** Math.floor(Math.log10(raw))
  const m = raw / pow
  return (m <= 1 ? 1 : m <= 2 ? 2 : m <= 5 ? 5 : 10) * pow
}

// "Oct 18, 09:00 – 10:00", or "Oct 18" for day bars, in the chosen zone.
export function bucketSpan(start: Date, bucketSeconds: number, zone: string): string {
  if (bucketSeconds >= DAY_SECONDS) {
    const last = new Date(start.getTime() + (bucketSeconds - DAY_SECONDS) * 1000)
    const first = formatInZone(start, zone, 'MMM d')
    return bucketSeconds === DAY_SECONDS ? first : `${first} – ${formatInZone(last, zone, 'MMM d')}`
  }
  const end = new Date(start.getTime() + bucketSeconds * 1000)
  return `${formatInZone(start, zone, 'MMM d, HH:mm')} – ${formatInZone(end, zone, 'HH:mm')}`
}

// What sits under a bar: "04:00", "Oct 18", or the days a group covers, "Oct 16–18" · "Oct 30–Nov 1".
export function axisLabel(start: Date, bucketSeconds: number, zone: string): string {
  if (bucketSeconds < DAY_SECONDS) return formatInZone(start, zone, 'HH:mm')
  const first = formatInZone(start, zone, 'MMM d')
  if (bucketSeconds === DAY_SECONDS) return first
  const last = new Date(start.getTime() + (bucketSeconds - DAY_SECONDS) * 1000)
  const sameMonth = formatInZone(start, zone, 'MMM') === formatInZone(last, zone, 'MMM')
  return `${first}–${formatInZone(last, zone, sameMonth ? 'd' : 'MMM d')}`
}

// "Hourly" · "Every 10 minutes" · "Every 3 days"
export function intervalName(seconds: number): string {
  if (seconds === 60) return 'Every minute'
  if (seconds === 3600) return 'Hourly'
  if (seconds === DAY_SECONDS) return 'Daily'
  if (seconds === 604_800) return 'Weekly'
  if (seconds < 3600) return `Every ${String(seconds / 60)} minutes`
  if (seconds < DAY_SECONDS) return `Every ${String(seconds / 3600)} hours`
  return `Every ${String(seconds / DAY_SECONDS)} days`
}

// A bar of two days or more is a group of days, not something to inspect: one click opens it into its
// days. Anything shorter is selected first, and a second click goes in.
export const GROUP_SECONDS = 2 * DAY_SECONDS

// What a click on a bar zooms into: that interval re-cut one step finer, by bucket seconds. The metrics
// API needs a range of at least an hour, so bars under an hour (10 and 1 minute) select instead.
export const FINER_BUCKET: Record<number, number> = {
  2_592_000: 86_400, // 30 days → days
  604_800: 86_400, // week → days
  259_200: 86_400, // 3 days → days
  86_400: 3_600, // day → hours
  28_800: 3_600, // 8 hours → hours
  3_600: 60, // hour → minutes
}

export interface AxisTick {
  index: number
  label: string
  strong?: boolean // a new day, or "Now"
}

const STEP_MINUTES = [1, 2, 5, 10, 15, 30, 60, 120, 180, 360, 480, 720, 1440]
const LABEL_PX = 72

// The labels under a time chart, on round clock times of the viewer's zone and never closer than one
// label is wide. A new day shows its date, and the current bar of a live range shows "Now".
export function axisTicks(
  times: string[],
  bucketSeconds: number,
  zone: string,
  barPx: number,
  live: boolean,
  current = times.length - 1, // bars after it are still to come
): AxisTick[] {
  const end = times.length - 1
  const ticks: AxisTick[] = []
  if (bucketSeconds >= DAY_SECONDS) {
    const every = Math.max(1, Math.ceil(LABEL_PX / barPx))
    for (let i = end; i >= 0; i -= every) {
      ticks.unshift({ index: i, label: formatInZone(new Date(times[i] ?? 0), zone, 'MMM d') })
    }
  } else {
    const bucket = bucketSeconds / 60
    const step = STEP_MINUTES.find((m) => m >= bucket && (m / bucket) * barPx >= LABEL_PX) ?? 1440
    times.forEach((t, index) => {
      const at = new Date(t)
      const [h = 0, m = 0] = formatInZone(at, zone, 'H:m').split(':').map(Number)
      if ((h * 60 + m) % step !== 0) return
      const midnight = h === 0 && m === 0
      const label = formatInZone(at, zone, midnight ? 'MMM d' : 'HH:mm')
      const previous = ticks.at(-1)
      if (previous && (index - previous.index) * barPx < LABEL_PX * 0.8) return
      ticks.push(midnight ? { index, label, strong: true } : { index, label })
    })
  }
  if (!live || end < 0) return ticks
  const clear = ticks.filter((t) => Math.abs(current - t.index) * barPx >= LABEL_PX * 0.7)
  return [...clear, { index: current, label: 'Now', strong: true }]
}

// "per minute" · "per hour" · "per 3 days"
export function perBucket(seconds: number): string {
  if (seconds < 3600) return seconds === 60 ? 'per minute' : `per ${String(seconds / 60)} minutes`
  if (seconds < DAY_SECONDS)
    return seconds === 3600 ? 'per hour' : `per ${String(seconds / 3600)} hours`
  return seconds === DAY_SECONDS ? 'per day' : `per ${String(seconds / DAY_SECONDS)} days`
}
