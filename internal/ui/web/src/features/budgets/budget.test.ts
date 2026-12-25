import { expect, test } from 'vitest'
import type { Budget } from '@/features/budgets/api'
import { firstResets, resetRhythm, usedUpAt } from '@/features/budgets/budget'

const INDIA = 'Asia/Kolkata' // UTC+05:30
const budget = (patch: Partial<Budget>) =>
  ({
    id: 'b1',
    name: 'team',
    budget_limit: 100e9,
    budget_duration: '1D',
    last_budget_refresh_at: '2026-10-05T18:30:00Z', // Tuesday 00:00 in India
    total_spend: 50e9,
    ...patch,
  }) as Budget

test('a new budget starts so that its window ends on a round day of the zone', () => {
  const now = new Date('2026-10-06T06:30:00Z') // Tuesday noon in India
  expect(firstResets('daily', INDIA, now)[0]?.value).toBe('2026-10-05T18:30:00.000Z')
  const [weekly] = firstResets('weekly', INDIA, now)
  expect(weekly?.label).toBe('Mon, Oct 12, 00:00')
  expect(weekly?.value).toBe('2026-10-04T18:30:00.000Z')
  expect(firstResets('custom', INDIA, now)).toEqual([])
})

test('the rhythm of a budget is said in the zone of the viewer', () => {
  expect(resetRhythm(budget({}), INDIA)).toBe('Every day at 00:00')
  expect(resetRhythm(budget({ budget_duration: '1W' }), INDIA)).toBe('Every Tuesday at 00:00')
  expect(resetRhythm(budget({ budget_duration: '1M' }), INDIA)).toBe('Every 30 days')
})

test('a budget is used up early only when it spends faster than its window', () => {
  const start = Date.parse('2026-10-05T18:30:00Z')
  const hour = 3_600_000
  expect(usedUpAt(budget({}), start + 6 * hour)).toBe(start + 12 * hour)
  expect(usedUpAt(budget({}), start + 18 * hour)).toBeNull() // resets first
  expect(usedUpAt(budget({}), start + hour)).toBeNull() // too early to say
  expect(usedUpAt(budget({ total_spend: 100e9 }), start + 6 * hour)).toBeNull() // already reached
})
