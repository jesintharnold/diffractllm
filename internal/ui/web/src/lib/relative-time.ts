import { differenceInSeconds } from 'date-fns'

const plural = (n: number, one: string, many: string) => `${String(n)} ${n === 1 ? one : many}`

// "12 s" · "56 min" · "2 hrs" · "14 days", rounded down to one unit.
export function duration(seconds: number): string {
  const s = Math.max(0, Math.floor(seconds))
  if (s < 60) return `${String(s)} s`
  if (s < 3600) return `${String(Math.floor(s / 60))} min`
  if (s < 172_800) return plural(Math.floor(s / 3600), 'hr', 'hrs')
  return plural(Math.floor(s / 86_400), 'day', 'days')
}

// "Just now" · "12 s ago" · "4 min ago"
export function ago(at: Date | string, now = new Date()): string {
  const s = differenceInSeconds(now, new Date(at))
  return s < 5 ? 'Just now' : `${duration(s)} ago`
}
