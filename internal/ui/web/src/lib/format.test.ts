import { expect, test } from 'vitest'
import { percent } from '@/features/budgets/budget'
import { dollars } from '@/features/requests/detail/format'
import { formatCount } from '@/lib/format'

test('a count keeps its unit from a million up', () => {
  expect(formatCount(12_481)).toBe('12,481')
  expect(formatCount(999_999)).toBe('999,999')
  expect(formatCount(14_200_000)).toBe('14.2M')
})

test('a percentage shows 100% only when the limit is reached', () => {
  expect(percent(0.996)).toBe('99%')
  expect(percent(0.42)).toBe('42%')
  expect(percent(1)).toBe('100%')
  expect(percent(1.256)).toBe('126%')
})

test('a very small cost does not read as zero', () => {
  expect(dollars(0)).toBe('$0.00000')
  expect(dollars(0.000001)).toBe('<$0.00001')
  expect(dollars(0.000005)).toBe('$0.00001')
  expect(dollars(0.01219)).toBe('$0.01219')
})
