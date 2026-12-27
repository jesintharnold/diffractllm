import { useMemo, useRef, type ReactNode } from 'react'
import { Card, CardHeader } from '@/components/card'
import { CopyButton } from '@/components/copy-button'
import { DataTable, type Column } from '@/components/data-table'
import { StatusText } from '@/components/status-pill'
import { Skeleton } from '@/components/ui/skeleton'
import { useRequestPayload, type RequestDetail, type ToolCall } from '@/features/requests/api'
import {
  byProvider,
  isKept,
  isWaiting,
  pretty,
  size,
  toolIO,
  type ToolIO,
} from '@/features/requests/detail/content'
import { sentence, took } from '@/features/requests/detail/trace'
import type { Tone } from '@/lib/http-status'

// The status of an app's call says that the model finished asking, not that the tool worked.
const statusOf = (c: ToolCall) =>
  isWaiting(c)
    ? 'waiting'
    : c.result_in !== undefined && !byProvider(c)
      ? 'returned'
      : (c.status ?? 'unknown')
const runBy = (c: ToolCall) =>
  c.type === 'mcp' ? 'Provider, MCP' : byProvider(c) ? 'Provider' : 'App'
// An MCP call shows its server, a namespaced tool its namespace: "docs / search".
const nameOf = (c: ToolCall) =>
  [c.server_label ?? c.namespace, c.name ?? c.type].filter(Boolean).join(' / ')

function Side({ title, value, children }: { title: string; value: unknown; children: ReactNode }) {
  const code = useRef<HTMLPreElement>(null)
  const text = value === undefined ? undefined : pretty(value)
  return (
    <section aria-label={title} className="min-w-0 rounded-lg border bg-background">
      <header className="flex min-h-9 items-center gap-2 border-b px-3.5 text-sm">
        <h3 className="font-medium">{title}</h3>
        {text !== undefined && (
          <>
            <span className="text-muted-foreground">
              {size(typeof value === 'string' ? value : JSON.stringify(value))}
            </span>
            <span className="ml-auto">
              <CopyButton label={`Copy ${title.toLowerCase()}`} of={() => code.current} />
            </span>
          </>
        )}
      </header>
      {text === undefined ? (
        <div className="p-3.5 text-sm whitespace-normal text-muted-foreground">{children}</div>
      ) : (
        <pre
          ref={code}
          tabIndex={0}
          className="max-h-80 overflow-auto rounded-b-lg p-3.5 font-mono text-xs leading-[18px] wrap-anywhere whitespace-pre-wrap outline-none focus-visible:ring-2 focus-visible:ring-ring"
        >
          {text}
        </pre>
      )}
    </section>
  )
}

const timeNote = (c: ToolCall) =>
  isWaiting(c)
    ? 'The time is known when the result reaches the gateway.'
    : !c.duration_us
      ? 'The time of this call is not known.'
      : byProvider(c)
        ? 'Time that the provider took to run the tool.'
        : 'Time from the model’s call until the result reached the gateway.'

function OpenCall({ call: c, own }: { call: ToolCall; own?: ToolIO }) {
  const id = c.call_id ?? ''
  const made = useRequestPayload(c.called_in, own?.input === undefined)
  const answered = useRequestPayload(c.result_in ?? '', own?.output === undefined)
  const callID = useRef<HTMLSpanElement>(null)
  const io = { ...toolIO(made.data).get(id), ...toolIO(answered.data).get(id), ...own }
  return (
    <div className="flex flex-col gap-2.5 px-[18px] pb-3.5 sm:pl-[46px]">
      <div className="grid gap-3 lg:grid-cols-2">
        <Side title="Input" value={io.input}>
          {made.isLoading ? <Skeleton className="h-4 w-1/2" /> : 'The input was not kept.'}
        </Side>
        <Side title="Output" value={io.output}>
          {isWaiting(c) ? (
            'No result yet. It appears here when the agent sends it in the next request.'
          ) : answered.isLoading ? (
            <Skeleton className="h-4 w-1/2" />
          ) : byProvider(c) ? (
            'The provider did not return the output.'
          ) : (
            'The output was not kept.'
          )}
        </Side>
      </div>
      <div className="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-muted-foreground">
        <span className="whitespace-normal">{timeNote(c)}</span>
        {id && (
          <span className="flex min-w-0 items-center gap-2 sm:ml-auto">
            Call ID
            <span ref={callID} className="truncate font-mono text-foreground">
              {id}
            </span>
            <CopyButton label="Copy call ID" of={() => callID.current} />
          </span>
        )}
      </div>
    </div>
  )
}

const STATUS_TONE: Record<string, Tone> = { completed: 'good', returned: 'neutral', failed: 'bad' }

// The calls since the latest user message, in order. A row opens to what went in and what came out.
export function ToolCallsCard({ detail: d, calls }: { detail: RequestDetail; calls: ToolCall[] }) {
  const kept = isKept(d)
  const payload = useRequestPayload(d.id, kept)
  const own = useMemo(() => toolIO(payload.data), [payload.data])
  const rows = calls.map((c, i) => ({ ...c, key: `${c.call_id ?? ''}-${String(i)}` }))
  const waiting = calls.filter(isWaiting).length
  const ioOf = (c: ToolCall) => own.get(c.call_id ?? '')

  const columns: Column<(typeof rows)[number]>[] = [
    {
      key: 'tool',
      label: 'Tool',
      width: 'w-auto @min-[640px]:w-[22%]',
      cell: (c) => (
        <>
          <span className="block truncate font-mono text-xs">{nameOf(c)}</span>
          <span className="block truncate text-xs font-normal text-muted-foreground @min-[640px]:hidden">
            {runBy(c)}, {statusOf(c)}
          </span>
        </>
      ),
    },
    {
      key: 'input',
      label: 'Input',
      width: 'w-auto',
      priority: 2,
      cell: (c) => {
        const input = ioOf(c)?.input
        return kept ? (
          <span className="font-mono text-xs text-muted-foreground">
            {typeof input === 'string' ? input : input === undefined ? '–' : JSON.stringify(input)}
          </span>
        ) : (
          <span className="text-muted-foreground">Not kept</span>
        )
      },
    },
    {
      key: 'by',
      label: 'Run by',
      width: 'w-[128px]',
      priority: 2,
      cell: (c) => <span className="text-muted-foreground">{runBy(c)}</span>,
    },
    {
      key: 'took',
      label: 'Took',
      width: 'w-[96px]',
      align: 'right',
      cell: (c) => (
        <span className="font-mono text-xs">
          {c.duration_us ? took(c.duration_us / 1000) : '–'}
        </span>
      ),
    },
    {
      key: 'status',
      label: 'Status',
      width: 'w-[112px]',
      priority: 2,
      align: 'right',
      cell: (c) => (
        <StatusText tone={STATUS_TONE[statusOf(c)] ?? 'warn'}>{sentence(statusOf(c))}</StatusText>
      ),
    },
  ]
  const count = calls.length === 1 ? '1 call' : `${String(calls.length)} calls`
  return (
    <Card className="flex flex-col gap-3 p-[18px]">
      <CardHeader title="Tool calls">
        <span className="text-xs text-muted-foreground">
          {!kept
            ? 'Inputs and outputs were not kept'
            : waiting > 0
              ? `${count}, ${String(waiting)} waiting`
              : count}
        </span>
      </CardHeader>
      <div className="overflow-hidden rounded-lg border [&_thead]:border-t-0">
        <DataTable
          label="Tool calls"
          columns={columns}
          rows={rows}
          rowKey={(c) => c.key}
          expand={kept ? (c) => <OpenCall call={c} own={ioOf(c)} /> : undefined}
          empty={null}
        />
      </div>
    </Card>
  )
}
