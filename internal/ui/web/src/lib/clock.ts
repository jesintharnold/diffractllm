import { useCallback, useSyncExternalStore } from 'react'

// One clock per interval, shared by every component that asks for it. A hidden tab stops its clocks:
// their value is part of query keys, so a tick there would send requests nobody sees.
interface Clock {
  now: number
  timer?: ReturnType<typeof setInterval>
  listeners: Set<() => void>
}

const clocks = new Map<number, Clock>()

const floorTo = (intervalMs: number) => Math.floor(Date.now() / intervalMs) * intervalMs

function clockOf(intervalMs: number): Clock {
  let clock = clocks.get(intervalMs)
  if (!clock) {
    clock = { now: floorTo(intervalMs), listeners: new Set() }
    clocks.set(intervalMs, clock)
  }
  return clock
}

// Never goes back: after refreshClock the floored time can still be behind the pinned one.
function advance(clock: Clock, to: number) {
  if (to <= clock.now) return
  clock.now = to
  for (const listener of clock.listeners) listener()
}

function start(clock: Clock, intervalMs: number) {
  if (clock.timer !== undefined || document.hidden) return
  clock.timer = setInterval(() => {
    advance(clock, floorTo(intervalMs))
  }, intervalMs)
}

function stop(clock: Clock) {
  clearInterval(clock.timer)
  clock.timer = undefined
}

document.addEventListener('visibilitychange', () => {
  for (const [intervalMs, clock] of clocks) {
    if (document.hidden) stop(clock)
    else if (clock.listeners.size > 0) {
      advance(clock, floorTo(intervalMs))
      start(clock, intervalMs)
    }
  }
})

// Current time floored to `intervalMs`: stable between ticks, so it is safe inside a query key.
export function useClock(intervalMs: number): number {
  const subscribe = useCallback(
    (onTick: () => void) => {
      const clock = clockOf(intervalMs)
      clock.listeners.add(onTick)
      start(clock, intervalMs)
      return () => {
        clock.listeners.delete(onTick)
        if (clock.listeners.size === 0) stop(clock)
      }
    },
    [intervalMs],
  )
  return useSyncExternalStore(subscribe, () => {
    const clock = clockOf(intervalMs)
    // Nobody kept an idle clock moving, so a new reader brings it up to date.
    if (clock.listeners.size === 0) clock.now = Math.max(clock.now, floorTo(intervalMs))
    return clock.now
  })
}

// Moves every clock to "now", unfloored. The sliding windows then end at this instant, so a
// request made a moment ago is inside them; a later tick returns to the floored time.
export function refreshClock(): void {
  for (const clock of clocks.values()) advance(clock, Date.now())
}
