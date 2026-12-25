import { addDays } from 'date-fns'
import type { Budget } from '@/features/budgets/api'
import { atTime } from '@/lib/expiry'
import { formatUSD } from '@/lib/format'
import { formatInZone, utcToZoned } from '@/lib/timezone'

// Budget money is nano-USD end to end; only the display divides.
export const toUSD = (nano: number) => nano / 1e9
export const money = (nano: number) => formatUSD(toUSD(nano)).value

// A limit reads without empty cents: "$500", "$99.50".
export const limitMoney = (nano: number) => money(nano).replace(/\.00$/, '')

// Dollars typed by a person → nano-USD, or null unless it is a positive amount of at most four decimals.
export function parseUSD(text: string): number | null {
  const t = text.trim().replace(/,/g, '')
  if (!/^\d+(\.\d{1,4})?$/.test(t)) return null
  const nano = Math.round(Number(t) * 1e9)
  return nano > 0 && nano <= 1e15 ? nano : null
}

// "500.00" for the edit field; keeps extra decimals only when the amount has them.
export function dollarsText(nano: number): string {
  const usd = toUSD(nano)
  return Number.isInteger(Math.round(usd * 1e4) / 100) ? usd.toFixed(2) : String(usd)
}

// core.ParseDuration: d, w, m (a month is 30 days) and y, otherwise a Go duration.
const SECONDS: Record<string, number> = {
  s: 1,
  h: 3600,
  d: 86_400,
  w: 604_800,
  m: 2_592_000,
  y: 31_536_000,
}

export function windowSeconds(duration: string): number | null {
  const m = /^(\d+(?:\.\d+)?)([smhdwy])$/i.exec(duration.trim())
  if (!m?.[1] || !m[2]) return null
  const unit = SECONDS[m[2].toLowerCase()]
  return unit === undefined ? null : Number(m[1]) * unit
}

const PERIODS: Record<string, [label: string, unit: string]> = {
  '1d': ['daily', 'day'],
  '1w': ['weekly', 'week'],
  '1m': ['monthly', 'month'],
  '1y': ['yearly', 'year'],
}

// "1D" → daily · anything unusual is shown as written.
export const periodLabel = (duration: string) => PERIODS[duration.toLowerCase()]?.[0] ?? duration
export const periodUnit = (duration: string) => PERIODS[duration.toLowerCase()]?.[1] ?? duration

// "a day" · "every 6 hours", after an amount: "$500 a day".
export function perWindow(duration: string): string {
  const unit = PERIODS[duration.toLowerCase()]?.[1]
  return unit ? `a ${unit}` : windowName(duration).toLowerCase()
}

// "24 h" up to two days, then "7 days".
export function windowLength(seconds: number): string {
  const hours = seconds / 3600
  if (hours <= 48) return `${String(Math.round(hours))} h`
  const days = Math.round(hours / 24)
  return `${String(days)} ${days === 1 ? 'day' : 'days'}`
}

// "Daily", "Weekly", "Monthly", "Yearly"; any other window reads "Every 6 hours" / "Every 3 days".
export function windowName(duration: string): string {
  const named = PERIODS[duration.toLowerCase()]?.[0]
  if (named) return named.charAt(0).toUpperCase() + named.slice(1)
  const seconds = windowSeconds(duration)
  if (seconds === null) return duration
  return `Every ${windowLength(seconds).replace(' h', ' hours').replace('1 days', '1 day')}`
}

// "daily" · "weekly" · "6-hour" · "3-day", for a sentence like "82% of its daily limit".
export function windowAdjective(duration: string): string {
  const named = PERIODS[duration.toLowerCase()]?.[0]
  if (named) return named
  const seconds = windowSeconds(duration)
  if (seconds === null) return duration
  const hours = Math.round(seconds / 3600)
  return hours <= 48 ? `${String(hours)}-hour` : `${String(Math.round(hours / 24))}-day`
}

// ---------- the window picker's draft ----------

export type WindowKind = 'daily' | 'weekly' | 'monthly' | 'custom'
export type CustomUnit = 'h' | 'd'

export interface WindowDraft {
  kind: WindowKind
  count: string // custom only
  unit: CustomUnit
}

export const WINDOW_OPTIONS = [
  { value: 'daily', label: 'Daily' },
  { value: 'weekly', label: 'Weekly' },
  { value: 'monthly', label: 'Monthly' },
  { value: 'custom', label: 'Custom' },
] as const

const PRESET_VALUE = { daily: '1D', weekly: '1W', monthly: '1M' } as const
const MAX_WINDOW_HOURS = 365 * 24

// What the picker shows for a stored duration. Anything that is not a preset opens as Custom.
export function draftOf(duration: string): WindowDraft {
  const d = duration.toLowerCase()
  if (d === '1d') return { kind: 'daily', count: '', unit: 'h' }
  if (d === '1w') return { kind: 'weekly', count: '', unit: 'h' }
  if (d === '1m') return { kind: 'monthly', count: '', unit: 'h' }
  const seconds = windowSeconds(duration)
  if (seconds === null) return { kind: 'custom', count: '', unit: 'h' }
  return seconds % 86_400 === 0
    ? { kind: 'custom', count: String(seconds / 86_400), unit: 'd' }
    : { kind: 'custom', count: String(Math.round(seconds / 3600)), unit: 'h' }
}

// The budget_duration to send, or null while the custom count is not a valid window.
// Custom windows are sent in hours or days, never "m", which the server reads as months.
export function durationOf(draft: WindowDraft): string | null {
  if (draft.kind !== 'custom') return PRESET_VALUE[draft.kind]
  if (!/^\d+$/.test(draft.count)) return null
  const count = Number(draft.count)
  const hours = draft.unit === 'd' ? count * 24 : count
  return hours >= 1 && hours <= MAX_WINDOW_HOURS ? `${String(count)}${draft.unit}` : null
}

// When a new budget resets for the first time: on the next round day, or one full window from now.
// The server takes the start of the window, so a round day starts it a little in the past.
export function firstResets(kind: WindowKind, zone: string, now = new Date()) {
  if (kind === 'custom') return []
  const seconds = windowSeconds(PRESET_VALUE[kind]) ?? 0
  const today = utcToZoned(now, zone).day
  const days = { daily: 1, weekly: (8 - today.getDay()) % 7 || 7, monthly: 30 }[kind]
  const at = atTime(addDays(today, days), '00:00', zone)
  return [
    {
      value: new Date(at.getTime() - seconds * 1000).toISOString(),
      label: kind === 'daily' ? 'Tomorrow, 00:00' : formatInZone(at, zone, 'EEE, MMM d, HH:mm'),
    },
    { value: 'full', label: `In ${windowLength(seconds).replace(' h', ' hours')}` },
  ]
}

// "Every day at 01:00" · "Every Monday at 01:00" · "Every 30 days"
export function resetRhythm(b: Budget, zone: string): string {
  const seconds = windowSeconds(b.budget_duration)
  if (seconds === null) return b.budget_duration
  const at = new Date(new Date(b.last_budget_refresh_at).getTime() + seconds * 1000)
  if (seconds === 86_400) return `Every day at ${formatInZone(at, zone, 'HH:mm')}`
  if (seconds === 604_800) return `Every ${formatInZone(at, zone, "EEEE 'at' HH:mm")}`
  return `Every ${windowLength(seconds).replace(' h', ' hours')}`
}

// When the limit is reached if the spending goes on as it did in this window; null when it resets first.
// The first tenth of a window says too little.
export function usedUpAt(b: Budget, now = Date.now()): number | null {
  const start = new Date(b.last_budget_refresh_at).getTime()
  const end = resetAt(b)
  const ratio = usedRatio(b)
  if (end === null || ratio <= 0 || ratio >= 1 || now - start < (end - start) / 10) return null
  const at = start + (now - start) / ratio
  return at < end ? at : null
}

// ---------- how a budget is doing ----------

export const NEAR_LIMIT = 0.8

export const isEnforced = (b: Budget) => b.enforce !== false

// Spend over limit, not capped: a budget that is not enforced can pass 100%.
export const usedRatio = (b: Budget) =>
  b.budget_limit > 0 ? (b.total_spend ?? 0) / b.budget_limit : 0

export type LimitState = 'ok' | 'near' | 'reached'

export const limitState = (ratio: number): LimitState =>
  ratio >= 1 ? 'reached' : ratio >= NEAR_LIMIT ? 'near' : 'ok'

// 99.6% stays "99%": 100% is only shown once the limit is really reached. A little is not "0%".
export function percent(ratio: number): string {
  const rounded = Math.round(ratio * 100)
  if (ratio > 0 && rounded === 0) return '<1%'
  return `${String(ratio < 1 ? Math.min(rounded, 99) : rounded)}%`
}

// ---------- the window clock ----------

function windowBounds(b: Budget): { start: number; length: number } | null {
  const seconds = windowSeconds(b.budget_duration)
  const start = new Date(b.last_budget_refresh_at).getTime()
  return seconds !== null && !Number.isNaN(start) ? { start, length: seconds * 1000 } : null
}

// When the spend counter next resets, in epoch ms.
export function resetAt(b: Budget): number | null {
  const w = windowBounds(b)
  return w ? w.start + w.length : null
}

// "11 h 24 m" · "3 d 4 h" · "<1 m"
export function span(ms: number): string {
  const minutes = Math.floor(ms / 60_000)
  if (minutes < 1) return '<1 m'
  const days = Math.floor(minutes / 1440)
  const hours = Math.floor((minutes % 1440) / 60)
  if (days > 0) return `${String(days)} d ${String(hours)} h`
  return hours > 0 ? `${String(hours)} h ${String(minutes % 60)} m` : `${String(minutes)} m`
}

// "in 11 h 14 m". The window ends when the gateway's 10 s roller next looks, so a little past
// zero reads "now".
export function resetsIn(b: Budget, now = Date.now()): string {
  const end = resetAt(b)
  if (end === null) return '—'
  return end - now <= 0 ? 'now' : `in ${span(end - now)}`
}

// The coarse form for a table cell: "in 4 days" · "in 11 h" · "in 42 m".
export function resetsSoon(b: Budget, now = Date.now()): string {
  const end = resetAt(b)
  if (end === null) return '—'
  const minutes = Math.floor((end - now) / 60_000)
  if (end - now <= 0) return 'now'
  if (minutes >= 2880) return `in ${String(Math.floor(minutes / 1440))} days`
  if (minutes >= 60) return `in ${String(Math.floor(minutes / 60))} h`
  return `in ${String(Math.max(minutes, 1))} m`
}
