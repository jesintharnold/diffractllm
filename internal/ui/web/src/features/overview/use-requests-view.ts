import { useDrillDown } from '@/components/charts/use-drill-down'
import { useRequestSummary } from '@/features/metrics/api'
import { specLabel, useTimeRange, type RangeWindow } from '@/lib/time-range'
import { useTimezone } from '@/lib/timezone'

// The chart's zoom and its data. The page calls this once and hands it to the chart and the error
// banner, so both look at the same query.
export function useRequestsView(window: RangeWindow) {
  const [spec, setSpec] = useTimeRange()
  const { zone } = useTimezone()
  const drill = useDrillDown({
    zone,
    baseWindow: window,
    baseLabel: specLabel(spec, zone),
    page: { spec, setSpec },
  })
  const summary = useRequestSummary(drill.window, { bucket: drill.bucket, zone })
  return { drill, summary, zone }
}

export type RequestsView = ReturnType<typeof useRequestsView>
