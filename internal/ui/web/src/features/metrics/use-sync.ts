import { useIsFetching, useQueryClient } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { HAS_TRAFFIC_KEY } from '@/features/metrics/api'
import { refreshClock } from '@/lib/clock'
import { useTimeRange } from '@/lib/time-range'

// A local sync answers in a few milliseconds, too fast to see: the icon spins at least this long.
const MIN_SPIN_MS = 800

// The page's Sync button: refetch every metrics query (tiles, chart, recent requests) at once.
export function useSync() {
  const queryClient = useQueryClient()
  const [spec] = useTimeRange()
  const fetching = useIsFetching({ queryKey: ['metrics'] }) > 0
  const [clicked, setClicked] = useState(false)

  useEffect(() => {
    if (!clicked) return
    const timer = setTimeout(() => {
      setClicked(false)
    }, MIN_SPIN_MS)
    return () => {
      clearTimeout(timer)
    }
  }, [clicked])

  const sync = () => {
    setClicked(true)
    // Moves "now" forward: every window that follows it changes and refetches under a new key.
    refreshClock()
    // Only the traffic check, and a custom range with all it shows, keep their keys.
    void queryClient.invalidateQueries({
      queryKey: spec.kind === 'preset' ? HAS_TRAFFIC_KEY : ['metrics'],
    })
  }

  return { sync, syncing: clicked || fetching }
}
