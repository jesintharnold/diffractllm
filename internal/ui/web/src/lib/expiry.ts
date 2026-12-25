import { differenceInMinutes } from 'date-fns'
import { calendarDaysBetween, formatInZone, zonedToUtc } from '@/lib/timezone'

// Every function reads and shows times in the display zone, like the rest of the console.
export const EXPIRY_WARNING_DAYS = 7
export const DAY_END = '23:59'

export const isHHmm = (s: string) => /^([01]\d|2[0-3]):[0-5]\d$/.test(s)
export const timeOf = (d: Date, zone: string) => formatInZone(d, zone, 'HH:mm')

// "HH:mm" on a calendar day; 23:59 means the end of that day, so its last minute still counts.
export const atTime = (day: Date, hhmm: string, zone: string): Date =>
  zonedToUtc(day, `${hhmm}:${hhmm === DAY_END ? '59' : '00'}`, zone)

// The chosen time on a day, or the end of that day when that time has already passed.
export function expiryOn(day: Date, hhmm: string, zone: string, now = new Date()): Date {
  const at = atTime(day, hhmm, zone)
  return at > now ? at : atTime(day, DAY_END, zone)
}

// What the picker button shows: the date, plus the time when it is not the end of the day.
export function expiryField(d: Date, zone: string, now = new Date()): string {
  if (timeOf(d, zone) === DAY_END) return formatInZone(d, zone, 'MMM d, yyyy')
  const sameYear = formatInZone(d, zone, 'yyyy') === formatInZone(now, zone, 'yyyy')
  return formatInZone(d, zone, sameYear ? 'MMM d, HH:mm' : 'MMM d, yyyy, HH:mm')
}

// "in 5 h 12 m" in the last day, then "tomorrow" or "in 3 days"; "expired" once it has passed.
export function expiresIn(at: Date, zone: string, now = new Date()): string {
  const mins = differenceInMinutes(at, now, { roundingMethod: 'ceil' })
  if (mins <= 0) return 'expired'
  if (mins < 24 * 60) {
    const h = Math.floor(mins / 60)
    const m = mins % 60
    return `in ${[h > 0 && `${String(h)} h`, m > 0 && `${String(m)} m`].filter(Boolean).join(' ')}`
  }
  const days = calendarDaysBetween(now, at, zone)
  return days === 1 ? 'tomorrow' : `in ${String(days)} days`
}

// "Oct 7, 22:00" within a day of now, else "Oct 7".
export function expiryStamp(at: Date, zone: string, now = new Date()): string {
  const near = Math.abs(differenceInMinutes(at, now)) < 24 * 60
  return formatInZone(at, zone, near ? 'MMM d, HH:mm' : 'MMM d')
}

// "Oct 10, in 4 days" · "Never"
export function expiryText(expiresAt: string | undefined, zone: string, now = new Date()): string {
  if (!expiresAt) return 'Never'
  const at = new Date(expiresAt)
  return `${formatInZone(at, zone, 'MMM d')}, ${expiresIn(at, zone, now)}`
}

// Within the warning days or already past: a list shows it in the warning colour.
export const expiryDue = (expiresAt: string | undefined, zone: string, now = new Date()): boolean =>
  !!expiresAt && calendarDaysBetween(now, new Date(expiresAt), zone) <= EXPIRY_WARNING_DAYS
