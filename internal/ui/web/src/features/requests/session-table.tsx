import type { ReactNode } from 'react'
import { DataTable, type Column } from '@/components/data-table'
import type { RequestLogRow } from '@/features/metrics/api'
import { affinityReason, affinityWord } from '@/features/requests/affinity'
import { requestPath } from '@/features/requests/api'
import { RequestStatus } from '@/features/requests/request-table'
import { formatCount, formatLatency, formatText, formatUSD } from '@/lib/format'
import { formatInZone, useTimezone } from '@/lib/timezone'

// A number that a failed request does not have shows a dash, not a zero.
const mono = (text: string | false | undefined): ReactNode =>
  text ? (
    <span className="font-mono text-xs" title={text}>
      {text}
    </span>
  ) : (
    <span className="text-muted-foreground">–</span>
  )

const columns = (zone: string): Column<RequestLogRow>[] => [
  {
    key: 'time',
    label: 'Time',
    width: 'w-[136px]',
    cell: (r) => mono(formatInZone(new Date(r.started_at), zone, 'MMM d HH:mm:ss')),
  },
  {
    key: 'model',
    label: 'Model',
    width: 'w-[140px]',
    priority: 2,
    cell: (r) => <span className="font-medium">{r.model || '–'}</span>,
  },
  {
    key: 'credential',
    label: 'Credential',
    width: 'w-[110px]',
    priority: 2,
    cell: (r) => r.credential ?? mono(undefined),
  },
  { key: 'pod', label: 'Pod', width: 'w-[160px]', priority: 3, cell: (r) => mono(r.pod) },
  {
    key: 'affinity',
    label: 'Affinity',
    width: 'w-[86px]',
    cell: (r) => (
      <span
        className={r.affinity === 'rebound' ? 'font-semibold' : undefined}
        title={affinityReason(r.affinity_reason)}
      >
        {affinityWord(r.affinity ?? 'none')}
      </span>
    ),
  },
  {
    key: 'status',
    label: 'Status',
    width: 'w-[102px] @min-[1000px]:w-[138px]',
    cell: (r) => <RequestStatus row={r} />,
  },
  {
    key: 'latency',
    label: 'Latency',
    width: 'w-[74px]',
    align: 'right',
    priority: 2,
    cell: (r) => mono(formatText(formatLatency(r.latency_ms))),
  },
  {
    key: 'tokens',
    label: 'Tokens in / out',
    width: 'w-[114px]',
    align: 'right',
    priority: 3,
    cell: (r) =>
      mono(
        r.input_tokens + r.output_tokens > 0 &&
          `${formatCount(r.input_tokens)} / ${formatCount(r.output_tokens)}`,
      ),
  },
  {
    key: 'cached',
    label: 'Cached',
    width: 'w-[74px]',
    align: 'right',
    priority: 2,
    cell: (r) => mono(r.input_tokens > 0 && formatCount(r.cached_input_tokens)),
  },
  {
    key: 'cost',
    label: 'Cost',
    width: 'w-[82px]',
    align: 'right',
    priority: 2,
    cell: (r) => mono(r.cost_usd > 0 && formatUSD(r.cost_usd).value),
  },
]

export function SessionTable({
  rows,
  loading,
  stale,
}: {
  rows: RequestLogRow[]
  loading: boolean
  stale: boolean
}) {
  const { zone } = useTimezone()
  return (
    <DataTable
      label="Requests of the session"
      columns={columns(zone)}
      rows={rows}
      rowKey={(r) => r.id}
      rowHref={(r) => requestPath(r.id)}
      rowLabel={(r) => `Request at ${formatInZone(new Date(r.started_at), zone, 'HH:mm:ss')}`}
      loading={loading}
      loadingRows={6}
      stale={stale}
      empty={null}
    />
  )
}
