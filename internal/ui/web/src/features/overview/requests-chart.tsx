import type { UseQueryResult } from '@tanstack/react-query'
import { ChartColumn, ChartLine, X } from 'lucide-react'
import { useMemo, useState } from 'react'
import { Card, CardHeader } from '@/components/card'
import { DrillBreadcrumb } from '@/components/charts/drill-controls'
import { TimeChart, TimeChartSkeleton, type ChartType } from '@/components/charts/time-chart'
import { drillFlags, type useDrillDown } from '@/components/charts/use-drill-down'
import { OptionMenu } from '@/components/option-menu'
import { Segmented } from '@/components/segmented'
import { Button } from '@/components/ui/button'
import type { RequestSummary } from '@/features/metrics/api'
import {
  shareSeries,
  statusRows,
  statusSeries,
  type Split,
  type StatusView,
} from '@/features/overview/chart-series'
import { formatCount } from '@/lib/format'
import { bucketSpan, countTick, perBucket } from '@/lib/series'
import { stored } from '@/lib/stored'
import { cn } from '@/lib/utils'

const TYPES = [
  { value: 'bar', label: 'Bars', icon: ChartColumn },
  { value: 'line', label: 'Lines', icon: ChartLine },
] as const

const chartType = stored<ChartType>(
  'diffractllm.overview.chart',
  (raw) => TYPES.find((t) => t.value === raw)?.value ?? 'bar',
)

const STATUS_VIEWS: { value: StatusView; label: string; color?: string }[] = [
  { value: '', label: 'All requests' },
  { value: 'error', label: 'Errors only' },
  { value: '4xx', label: '4xx Client error', color: 'var(--status-4xx)' },
  { value: '5xx', label: '5xx Server error', color: 'var(--status-5xx)' },
]

const LINE_VIEWS: { value: Split; label: string }[] = [
  { value: 'status', label: 'By status' },
  { value: 'provider', label: 'By provider' },
  { value: 'model', label: 'By model' },
]

const TITLES: Record<StatusView, string> = {
  '': 'Requests',
  error: 'Failed requests',
  '4xx': 'Client errors',
  '5xx': 'Server errors',
}

// The smallest interval the metrics API can report on its own.
const PICKABLE_SECONDS = 3600

// Requests over time. A click on a bar makes the whole page show that interval.
export function RequestsChart({
  summary,
  drill,
  zone,
  live,
  status,
  onStatus,
}: {
  summary: UseQueryResult<RequestSummary>
  drill: ReturnType<typeof useDrillDown>
  zone: string
  live: boolean
  status: StatusView
  onStatus: (next: StatusView) => void
}) {
  const type = chartType.use()
  const [split, setSplit] = useState<Split>('status')
  const data = summary.data
  const by = type === 'line' && status === '' ? split : 'status'

  const { points, series } = useMemo(() => {
    const buckets = data?.points ?? []
    return by === 'status' ? statusSeries(buckets, status) : shareSeries(buckets, by)
  }, [data, status, by])

  const bucket = data?.bucket_seconds
  const { zoomable, grouped } = drillFlags(bucket)
  const pickable = bucket !== undefined && bucket >= PICKABLE_SECONDS
  const selected = drill.indexIn(points)
  const picked = selected === null ? undefined : points[selected]
  const title = TITLES[status]

  return (
    <Card className="flex flex-col gap-3.5 p-4 md:p-5" aria-busy={summary.isFetching}>
      <CardHeader title={title} note={bucket && !picked && `${perBucket(bucket)}, ${zone}`}>
        {type === 'line' && status === '' && (
          <OptionMenu label="Lines" value={split} options={LINE_VIEWS} onChange={setSplit} />
        )}
        <OptionMenu label="Status" value={status} options={STATUS_VIEWS} onChange={onStatus} />
        <Segmented label="Show as" value={type} options={TYPES} onChange={chartType.set} />
      </CardHeader>

      <DrillBreadcrumb root={drill.rootLabel} items={drill.zoom} onGo={drill.goTo} />

      {picked && bucket && (
        <div className="flex flex-wrap items-center gap-2">
          <Button variant="outline" size="sm" onClick={drill.clearSelection}>
            {bucketSpan(new Date(picked.t), bucket, zone)}
            <X aria-label="Clear selection" className="size-3.5 text-muted-foreground" />
          </Button>
          {zoomable && (
            <Button
              variant="ghost"
              size="sm"
              onClick={() => {
                drill.zoomInto(picked, bucket)
              }}
            >
              Zoom in
            </Button>
          )}
        </div>
      )}

      {!data || !bucket ? (
        <TimeChartSkeleton />
      ) : (
        <div
          className={cn(
            'transition-opacity duration-200',
            summary.isPlaceholderData && 'opacity-60',
          )}
        >
          <TimeChart
            label={`${title} ${perBucket(bucket)}`}
            points={points}
            series={series}
            type={type}
            bucketSeconds={bucket}
            range={drill.window}
            live={live}
            zone={zone}
            format={formatCount}
            axisFormat={(v, top) => (top < 10_000 ? formatCount(v) : countTick(v))}
            whole
            selected={selected}
            onPick={
              pickable
                ? (i) => {
                    drill.click(points, bucket, i)
                  }
                : undefined
            }
            pickHint={
              grouped
                ? 'Click to open these days'
                : bucket === 3600
                  ? 'Click to see only this hour'
                  : 'Click to see only this interval'
            }
            describe={
              by === 'status'
                ? (i) => {
                    const p = data.points[i]
                    return p && statusRows(p, status)
                  }
                : undefined
            }
            empty={`No ${title.toLowerCase()} in this period`}
          />
        </div>
      )}
    </Card>
  )
}
