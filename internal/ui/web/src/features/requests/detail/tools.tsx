import { CardHeader, ListCard } from '@/components/card'
import { DataTable, type Column } from '@/components/data-table'
import { StatusPill } from '@/components/status-pill'
import type { ToolCall } from '@/features/requests/api'
import { sentence } from '@/features/requests/detail/trace'

const tone = (status = '') =>
  status === 'completed'
    ? 'good'
    : status === 'incomplete' || status === 'in_progress'
      ? 'warn'
      : 'neutral'

const COLUMNS: Column<ToolCall & { key: string }>[] = [
  {
    key: 'tool',
    label: 'Tool',
    width: 'w-auto',
    // An MCP call shows its server, a namespaced tool its namespace: "docs / search".
    cell: (c) => (
      <span className="font-mono text-xs">
        {[c.server_label ?? c.namespace, c.name ?? c.type].filter(Boolean).join(' / ')}
      </span>
    ),
  },
  { key: 'type', label: 'Type', width: 'w-[24%]', priority: 2, cell: (c) => sentence(c.type) },
  {
    key: 'id',
    label: 'Call ID',
    width: 'w-[28%]',
    priority: 2,
    cell: (c) => <span className="font-mono text-xs">{c.call_id ?? '–'}</span>,
  },
  {
    key: 'status',
    label: 'Status',
    width: 'w-[120px]',
    cell: (c) => <StatusPill tone={tone(c.status)}>{sentence(c.status ?? 'unknown')}</StatusPill>,
  },
]

// The tool calls that the model made, in order: names and states, never arguments or output.
export function ToolCallsCard({ calls }: { calls: ToolCall[] }) {
  return (
    <ListCard>
      <CardHeader title="Tool calls" className="border-b px-[18px] py-2.5" />
      <DataTable
        label="Tool calls"
        columns={COLUMNS}
        rows={calls.map((c, i) => ({ ...c, key: `${c.call_id ?? c.item_id ?? ''}-${String(i)}` }))}
        rowKey={(c) => c.key}
        empty={null}
      />
    </ListCard>
  )
}
