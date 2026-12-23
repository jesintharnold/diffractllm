import { act, renderHook } from '@testing-library/react'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { refreshClock, useClock } from '@/lib/clock'

const START = Date.UTC(2026, 0, 1, 12, 0, 0)
const MINUTE = 60_000

function setHidden(hidden: boolean) {
  vi.spyOn(document, 'hidden', 'get').mockReturnValue(hidden)
  act(() => {
    document.dispatchEvent(new Event('visibilitychange'))
  })
}
const wait = (ms: number) => {
  act(() => {
    vi.advanceTimersByTime(ms)
  })
}

beforeEach(() => {
  vi.useFakeTimers({ now: START })
})
afterEach(() => {
  vi.restoreAllMocks()
  vi.useRealTimers()
})

test('ticks while visible, stops while hidden and catches up once on return', () => {
  let renders = 0
  const { result } = renderHook(() => {
    renders += 1
    return useClock(MINUTE)
  })
  wait(MINUTE)
  expect(result.current).toBe(START + MINUTE)

  setHidden(true)
  const before = renders
  wait(10 * MINUTE)
  expect(result.current).toBe(START + MINUTE)
  expect(renders).toBe(before)
  expect(vi.getTimerCount()).toBe(0)

  setHidden(false)
  expect(result.current).toBe(START + 11 * MINUTE)
  expect(renders).toBe(before + 1)
  wait(MINUTE)
  expect(result.current).toBe(START + 12 * MINUTE)
})

test('a manual refresh moves to this instant and never goes back', () => {
  vi.setSystemTime(START + 86_400_000)
  const { result } = renderHook(() => useClock(MINUTE))
  wait(30_000)
  act(refreshClock)
  const pinned = START + 86_400_000 + 30_000
  expect(result.current).toBe(pinned)
  wait(MINUTE)
  expect(result.current).toBeGreaterThan(pinned)
})
