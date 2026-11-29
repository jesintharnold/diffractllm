import { DetailCard } from '@/components/detail'
import type { RequestDetail, ToolCall } from '@/features/requests/api'
import { PILL_TONE } from '@/features/requests/detail/format'
import { cn } from '@/lib/utils'

const GRID = 'grid grid-cols-[minmax(0,1fr)_120px_minmax(0,140px)_88px] gap-2'

// completed reads green; a call cut short (incomplete) or still running reads amber.
function tone(status?: string) {
  if (status === 'completed') return PILL_TONE.good
  if (status === 'incomplete' || status === 'in_progress') return PILL_TONE.warn
  return PILL_TONE.muted
}

// An MCP call shows its server, a namespaced tool its namespace: "docs / search".
const nameOf = (c: ToolCall) => [c.server_label ?? c.namespace, c.name ?? c.type].filter(Boolean).join(' / ')

const Dash = () => <span className="text-muted-foreground">—</span>

// The tool calls the model made in this request, in order. Every request shows the card; one
// with no calls shows a dash, so two requests always read the same way.
export function ToolCallsCard({ detail }: { detail: RequestDetail }) {
  const calls = detail.tool_calls ?? []

  return (
    <DetailCard title="Tool calls" className="gap-1.5 rounded-[4px] p-4">
      <div className={cn(GRID, 'text-[10px] font-semibold tracking-[0.06em] text-muted-foreground uppercase')}>
        <span>Tool</span>
        <span>Type</span>
        <span>Call id</span>
        <span className="text-right">Status</span>
      </div>
      {calls.length === 0 ? (
        <Dash />
      ) : (
        <div className="flex flex-col gap-1">
          {calls.map((c, i) => (
            <div key={`${c.call_id ?? c.item_id ?? ''}-${String(i)}`} className={cn(GRID, 'items-center')}>
              <span className="truncate font-mono text-[13px] font-medium">{nameOf(c)}</span>
              <span className="truncate text-xs text-muted-foreground">
                {c.type} · {c.executor}
              </span>
              <span className="truncate font-mono text-xs text-muted-foreground" title={c.call_id}>
                {c.call_id ?? <Dash />}
              </span>
              <span className="text-right">
                <span className={cn('rounded-[2px] border px-2 py-0.5 text-[11px] font-medium', tone(c.status))}>
                  {c.status ?? 'unknown'}
                </span>
              </span>
            </div>
          ))}
        </div>
      )}
    </DetailCard>
  )
}
