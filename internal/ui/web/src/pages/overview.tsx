import { Activity } from 'lucide-react'
import { useMemo, useState } from 'react'
import { Link } from 'react-router'
import { Card } from '@/components/card'
import { useDrillDown } from '@/components/charts/use-drill-down'
import { EmptyState } from '@/components/empty-state'
import { InlineAlert } from '@/components/inline-alert'
import { PageBody } from '@/components/layout/page-body'
import { PageHeader } from '@/components/layout/page-header'
import { NeedsAttention } from '@/components/needs-attention'
import { TimeRangePicker } from '@/components/time-range-picker'
import { Button } from '@/components/ui/button'
import { useHasTraffic, useOverviewStats, useRequestSummary } from '@/features/metrics/api'
import { useAttention } from '@/features/overview/attention'
import { KpiRow } from '@/features/overview/kpi-row'
import { RecentRequests } from '@/features/overview/recent-requests'
import type { StatusView } from '@/features/overview/chart-series'
import { RequestsChart } from '@/features/overview/requests-chart'
import { useRecentRequests } from '@/features/requests/api'
import { presetLabel, specLabel, useRangeWindow, useTimeRange } from '@/lib/time-range'
import { useTimezone } from '@/lib/timezone'

// 01 · Overview. The numbers and the chart describe one period: the range of the picker, or the bar
// selected in the chart. The recent requests are always the newest ones. Zooming into a bar moves the range itself.
export default function OverviewPage() {
  const [spec, setSpec] = useTimeRange()
  const range = useRangeWindow(spec)
  const { zone } = useTimezone()
  const [status, setStatus] = useState<StatusView>('')
  const drill = useDrillDown({
    zone,
    baseWindow: range,
    baseLabel: specLabel(spec, zone),
    page: { spec, setSpec },
  })
  const summary = useRequestSummary(drill.window, { bucket: drill.bucket, zone })
  const bucket = summary.data?.bucket_seconds ?? 0
  const points = summary.data?.points ?? []
  const pickedAt = points[drill.indexIn(points) ?? -1]?.t

  const shown = useMemo(() => {
    if (pickedAt === undefined) return range
    const from = new Date(pickedAt)
    return { from, to: new Date(from.getTime() + bucket * 1000) }
  }, [pickedAt, bucket, range])

  const stats = useOverviewStats(shown)
  const recent = useRecentRequests()
  const attention = useAttention()
  // A gateway that has never served a request has nothing to draw: say how to start instead.
  const served = useHasTraffic().data !== false

  const failed = [stats, summary, recent].filter((q) => q.isError)
  const preset = spec.kind === 'preset' ? presetLabel(spec.preset).replace('Last ', '') : null
  const before = pickedAt
    ? bucket === 3600
      ? 'the hour before'
      : bucket === 86_400
        ? 'the day before'
        : 'the interval before'
    : preset
      ? `the previous ${preset}`
      : 'the same length of time before'

  return (
    <>
      <PageHeader
        title="Gateway Overview"
        note={served && `Compared with ${before}`}
        actions={<TimeRangePicker spec={spec} window={range} onChange={setSpec} />}
      />
      <PageBody>
        {failed[0] && (
          <InlineAlert
            tone="bad"
            title="Some metrics did not load"
            retrying={failed.some((q) => q.isFetching)}
            onRetry={() => void Promise.all(failed.map((q) => q.refetch()))}
          >
            {failed[0].error.message}
          </InlineAlert>
        )}
        <NeedsAttention items={attention} />
        <KpiRow window={shown} />
        {served ? (
          <>
            {(!summary.isError || summary.data) && (
              <RequestsChart
                summary={summary}
                drill={drill}
                zone={zone}
                live={spec.kind === 'preset'}
                status={status}
                onStatus={setStatus}
              />
            )}
            {(!recent.isError || recent.data) && <RecentRequests requests={recent} />}
          </>
        ) : (
          <Card>
            <EmptyState
              icon={Activity}
              title="No requests yet"
              action={
                <Button asChild variant="outline">
                  <Link to="/governance/virtual-keys">Go to virtual keys</Link>
                </Button>
              }
            >
              Send a request to the gateway with a virtual key. It shows up here within a minute.
            </EmptyState>
          </Card>
        )}
      </PageBody>
    </>
  )
}
