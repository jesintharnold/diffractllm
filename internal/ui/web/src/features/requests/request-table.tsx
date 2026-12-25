import type { ReactNode } from 'react'
import { ColumnPicker } from '@/components/column-picker'
import { DataTable, type Column } from '@/components/data-table'
import { KindTag } from '@/components/kind-tag'
import { ProviderName } from '@/components/provider-name'
import { HttpStatus, StatusPill } from '@/components/status-pill'
import type { RequestLogRow } from '@/features/metrics/api'
import { requestPath } from '@/features/requests/api'
import { columnChoice } from '@/lib/column-choice'
import { formatCount, formatLatency, formatText, formatUSD } from '@/lib/format'
import { formatInZone, useTimezone } from '@/lib/timezone'

const Dash = () => <span className="text-muted-foreground">–</span>
const Mono = ({ children }: { children: ReactNode }) => (
  <span className="font-mono text-xs">{children}</span>
)

// A cancelled request answered 200 before the client left, so the result decides, not the code.
export function RequestStatus({ row }: { row: RequestLogRow }) {
  if (row.result === 'client_abort') return <StatusPill tone="neutral">Cancelled</StatusPill>
  if (row.http_status > 0) return <HttpStatus code={row.http_status} />
  return <StatusPill tone="bad">{row.result.replaceAll('_', ' ')}</StatusPill>
}

const COLUMNS: (Omit<Column<RequestLogRow>, 'cell'> & {
  cell: (row: RequestLogRow, zone: string) => ReactNode
})[] = [
  {
    key: 'time',
    label: 'Time',
    width: 'w-[120px] @min-[640px]:w-[136px]',
    cell: (r, zone) => (
      <Mono>
        {formatInZone(new Date(r.started_at), zone, 'MMM d HH:mm')}
        <span className="hidden @min-[640px]:inline">
          {formatInZone(new Date(r.started_at), zone, ':ss')}
        </span>
      </Mono>
    ),
  },
  {
    key: 'requestId',
    label: 'Request ID',
    width: 'w-[180px]',
    priority: 3,
    cell: (r) =>
      r.request_id ? (
        <span className="font-mono text-xs" title={r.request_id}>
          {r.request_id}
        </span>
      ) : (
        <Dash />
      ),
  },
  {
    key: 'type',
    label: 'Type',
    width: 'w-[158px]',
    priority: 3,
    cell: (r) => <KindTag kind={r.request_kind} />,
  },
  {
    key: 'provider',
    label: 'Provider',
    width: 'w-[104px]',
    priority: 2,
    cell: (r) => (r.provider ? <ProviderName provider={r.provider} /> : <Dash />),
  },
  {
    key: 'model',
    label: 'Model',
    width: 'w-[116px] @min-[640px]:w-[140px]',
    cell: (r) =>
      r.model ? (
        <span className="font-medium" title={r.model}>
          {r.model}
        </span>
      ) : (
        <Dash />
      ),
  },
  {
    key: 'vk',
    label: 'Virtual key',
    width: 'w-[100px]',
    priority: 3,
    cell: (r) => r.client_id || <Dash />,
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
    cell: (r) => <Mono>{formatText(formatLatency(r.latency_ms))}</Mono>,
  },
  {
    key: 'tokens',
    label: 'Tokens in / out',
    width: 'w-[114px]',
    align: 'right',
    priority: 3,
    cell: (r) =>
      r.input_tokens + r.output_tokens > 0 ? (
        <Mono>
          {formatCount(r.input_tokens)} / {formatCount(r.output_tokens)}
        </Mono>
      ) : (
        <Dash />
      ),
  },
  {
    key: 'cost',
    label: 'Cost',
    width: 'w-[82px]',
    align: 'right',
    priority: 2,
    cell: (r) => (r.cost_usd > 0 ? <Mono>{formatUSD(r.cost_usd).value}</Mono> : <Dash />),
  },
]

const choice = columnChoice(
  'diffractllm.overview.recent-columns.hidden',
  COLUMNS.map((c) => c.key),
  ['requestId'],
)

export const RequestColumns = () => <ColumnPicker columns={COLUMNS} choice={choice} />

// A request log in the columns the viewer chose: the Overview and the Requests page show the same
// thing the same way. The caller owns the card and the footer.
export function RequestsTable({
  rows,
  loading,
  loadingRows,
  stale,
  empty,
  linkState,
}: {
  rows: RequestLogRow[]
  loading: boolean
  loadingRows: number
  stale?: boolean
  empty: ReactNode
  linkState?: unknown
}) {
  const hidden = choice.useHidden()
  const { zone } = useTimezone()
  return (
    <DataTable
      label="Requests"
      columns={COLUMNS.filter((c) => !hidden.includes(c.key)).map((c) => ({
        ...c,
        cell: (row: RequestLogRow) => c.cell(row, zone),
      }))}
      rows={rows}
      rowKey={(r) => r.id}
      rowHref={(r) => requestPath(r.id)}
      rowLabel={(r) =>
        `Request at ${formatInZone(new Date(r.started_at), zone, 'HH:mm:ss')}, ${r.model || 'no model'}`
      }
      linkState={linkState}
      loading={loading}
      loadingRows={loadingRows}
      stale={stale}
      empty={<div className="py-14 text-center text-sm text-muted-foreground">{empty}</div>}
    />
  )
}
