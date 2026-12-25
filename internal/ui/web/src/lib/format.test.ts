import { expect, test } from 'vitest'
import { percent } from '@/features/budgets/budget'
import { digitsFor, dollars } from '@/features/requests/detail/details'
import { formatCount, formatUSD } from '@/lib/format'
import { axisTicks } from '@/lib/series'
import { to24Hour } from '@/lib/timezone'

test('a count keeps its unit from a million up', () => {
  expect(formatCount(12_481)).toBe('12,481')
  expect(formatCount(999_999)).toBe('999,999')
  expect(formatCount(14_200_000)).toBe('14.2M')
})

test('a percentage shows 100% only when the limit is reached', () => {
  expect(percent(0.996)).toBe('99%')
  expect(percent(0.42)).toBe('42%')
  expect(percent(0.00003)).toBe('<1%')
  expect(percent(0)).toBe('0%')
  expect(percent(1)).toBe('100%')
  expect(percent(1.256)).toBe('126%')
})

test('ten cents reads as ten cents, also when it was rounded up', () => {
  expect([0.09999, 0.1, 0.095, 0.0017].map((usd) => formatUSD(usd).value)).toEqual([
    '$0.10',
    '$0.10',
    '$0.095',
    '$0.0017',
  ])
})

test('a very small cost does not read as zero', () => {
  expect(dollars(0)).toBe('$0.00000')
  expect(dollars(0.000001)).toBe('<$0.00001')
  expect(dollars(0.000005)).toBe('$0.00001')
  expect(dollars(0.01219)).toBe('$0.01219')
  expect(dollars(0.000085, digitsFor(0.000085))).toBe('$0.000085')
  expect(digitsFor(12.5)).toBe(5)
})

test('a typed 12-hour time becomes 24-hour, and a wrong one is refused', () => {
  expect(to24Hour('06:30:00', 'PM')).toBe('18:30:00')
  expect(to24Hour('12:00:00', 'AM')).toBe('00:00:00')
  expect(to24Hour('12:15:09', 'PM')).toBe('12:15:09')
  for (const wrong of ['13:00:00', '0:10:00', '1:60:00', '1:00', '']) {
    expect(to24Hour(wrong, 'AM')).toBeNull()
  }
})

test('chart labels sit on round hours, name a new day, and leave room for Now', () => {
  const hours = Array.from({ length: 24 }, (_, i) =>
    new Date(Date.UTC(2026, 0, 5, 9 + i)).toISOString(),
  )
  const labels = axisTicks(hours, 3600, 'UTC', 40, true).map((t) => t.label)
  expect(labels).toEqual([
    '10:00',
    '12:00',
    '14:00',
    '16:00',
    '18:00',
    '20:00',
    '22:00',
    'Jan 6',
    '02:00',
    '04:00',
    '06:00',
    'Now',
  ])
  expect(axisTicks(hours, 3600, 'UTC', 10, false).map((t) => t.label)).toEqual([
    '16:00',
    'Jan 6',
    '08:00',
  ])
})
