import { scaleLinear } from '@visx/scale'
import { ChevronDown, ChevronRight, ZoomIn, ZoomOut } from 'lucide-react'
import { useState, type ReactNode } from 'react'
import { DetailsList } from '@/components/details-list'
import { StatusPill } from '@/components/status-pill'
import { Button } from '@/components/ui/button'
import type { RequestDetail } from '@/features/requests/api'
import type { ContextNames } from '@/features/requests/detail/context-names'
import { rateLimits } from '@/features/requests/detail/details'
import {
  lengthOf,
  reasonOf,
  sentence,
  took,
  type Span,
  type SpanKey,
} from '@/features/requests/detail/trace'
import { formatCount } from '@/lib/format'
import { statusTone } from '@/lib/http-status'
import { providerLabel } from '@/lib/provider-colors'
import { kindLabel } from '@/lib/request-kind'
import { cn } from '@/lib/utils'

type Facts = { label: string; value: ReactNode }[]

// What there is to know about one step. A value that the request does not have is left out.
function factsOf(d: RequestDetail, span: Span, names: ContextNames): Facts {
  const own: Record<SpanKey, [string, ReactNode][]> = {
    auth: [
      ['Virtual key', d.context.client_id],
      ['Key', names.key?.label],
    ],
    read_body: [['Endpoint', d.endpoint]],
    parse: [
      ['Type', sentence(kindLabel(d.request_kind))],
      ['Requested model', d.model.requested],
      ['Streamed', d.model.stream ? 'Yes' : 'No'],
    ],
    admission: [
      ['Budget', names.budget?.label],
      ['Requested model', d.model.requested],
    ],
    routing: [
      ['Credential', d.context.credential],
      ['Routing mode', d.context.routing_mode && sentence(d.context.routing_mode)],
      ['Provider', d.model.provider && providerLabel(d.model.provider)],
    ],
    upstream: [
      [
        'Provider status',
        d.upstream.http_status ? (
          <StatusPill tone={statusTone(d.upstream.http_status)} className="font-mono">
            {d.upstream.http_status}
          </StatusPill>
        ) : undefined,
      ],
      ['Model sent', d.model.upstream],
      ['Credential', d.context.credential],
      ['Attempts', d.upstream.attempts],
      ['Provider request ID', d.upstream.request_id],
      ...rateLimits(d),
    ],
    first_token: [['First token at', d.ttft_ms && took(d.ttft_ms)]],
    response: [
      ['Output tokens', d.tokens.output && formatCount(d.tokens.output)],
      ['Reasoning tokens', d.tokens.reasoning && formatCount(d.tokens.reasoning)],
      ['Finish reason', d.model.finish_reason],
    ],
  }
  return [
    ...(span.failed ? [['Ended here', reasonOf(d)] as [string, ReactNode]] : []),
    ...own[span.key],
  ]
    .filter(([, value]) => Boolean(value))
    .map(([label, value]) => ({ label, value }))
}

const GRID =
  'grid grid-cols-[minmax(0,1fr)_84px] items-center gap-x-3 px-3.5 @min-[700px]:grid-cols-[190px_minmax(0,1fr)_84px]'

const BAR = {
  request: 'bg-muted-foreground',
  gateway: 'bg-(--series-3)',
  provider: 'bg-(--series-1)',
}

// 08.2, detailed: every step on one time axis. A step opens its facts, at the side or, on a narrow
// card, below it.
export function Waterfall({
  detail: d,
  spans,
  names,
}: {
  detail: RequestDetail
  spans: Span[]
  names: ContextNames
}) {
  const [zoomed, setZoomed] = useState(false)
  const [closed, setClosed] = useState<string[]>([])
  const [picked, setPicked] = useState<SpanKey>()

  const sides = [
    { side: 'gateway' as const, label: 'Gateway' },
    { side: 'provider' as const, label: 'Provider' },
  ].map((g) => ({ ...g, spans: spans.filter((s) => s.side === g.side) }))
  const [gateway] = sides
  const shown = sides.filter((g) => g.spans.length > 0 && (!zoomed || g.side === 'gateway'))
  const visible = shown.flatMap((g) => g.spans)
  const selected =
    visible.find((s) => s.key === picked) ??
    visible.find((s) => s.failed) ??
    visible.find((s) => s.key === (zoomed ? 'routing' : 'upstream')) ??
    visible[0]

  const end = Math.max(visible.at(-1)?.end ?? 0, 0.001)
  const scale = scaleLinear<number>({ domain: [0, end], range: [0, 96] }) // room for the last label
  const ticks = scale.ticks(4)
  const tick = (ms: number) =>
    ms === 0 ? '0' : end >= 1000 ? `${String(ms / 1000)} s` : `${String(ms)} ms`

  const bar = (tone: keyof typeof BAR, from: number, to: number, extra?: string) => (
    <span className="relative col-span-2 h-1.5 @min-[700px]:col-span-1 @min-[700px]:col-start-2 @min-[700px]:row-start-1 @min-[700px]:h-full">
      <span
        className={cn(
          'absolute top-0 h-1.5 min-w-[3px] rounded-[2px] @min-[700px]:top-1/2 @min-[700px]:h-3 @min-[700px]:-translate-y-1/2',
          BAR[tone],
          extra,
        )}
        style={{ left: `${String(scale(from))}%`, width: `${String(scale(to) - scale(from))}%` }}
      />
    </span>
  )
  const time = (ms: number) => (
    <span className="col-start-2 row-start-1 text-right font-mono text-xs @min-[700px]:col-start-3">
      {took(ms)}
    </span>
  )
  const ROW = cn(
    GRID,
    'w-full gap-y-1.5 py-2 text-left text-sm outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset @min-[700px]:h-9 @min-[700px]:py-0',
  )

  const toggle = (key: string) => {
    setClosed(closed.includes(key) ? closed.filter((k) => k !== key) : [...closed, key])
  }
  const group = (key: 'request' | 'gateway' | 'provider', label: string, own: Span[]) => {
    const open = !closed.includes(key)
    const Icon = open ? ChevronDown : ChevronRight
    return (
      <button
        type="button"
        aria-expanded={open}
        onClick={() => {
          toggle(key)
        }}
        className={cn(ROW, 'hover:bg-hover-band')}
      >
        <span className={cn('flex items-center gap-2 font-semibold', key !== 'request' && 'pl-4')}>
          <Icon className="size-3.5 text-muted-foreground" aria-hidden />
          {label}
        </span>
        {bar(key, own[0]?.start ?? 0, own.at(-1)?.end ?? 0, key === 'request' ? '' : 'opacity-50')}
        {time(lengthOf(own))}
      </button>
    )
  }

  const facts = selected && factsOf(d, selected, names)
  return (
    <div className="grid items-stretch gap-4 @min-[1000px]:grid-cols-[minmax(0,1fr)_324px]">
      <div className="min-w-0 overflow-hidden rounded-lg border">
        <div
          className={cn(
            GRID,
            'h-8 border-b bg-secondary text-2xs font-semibold tracking-[0.06em] text-muted-foreground',
          )}
        >
          <span className="hidden @min-[700px]:block">STEP</span>
          <span className="relative h-4 font-mono font-normal tracking-normal" aria-hidden>
            {ticks.map((t) => (
              <span
                key={t}
                className="absolute whitespace-nowrap"
                style={{ left: `${String(scale(t))}%` }}
              >
                {tick(t)}
              </span>
            ))}
          </span>
          <span className="text-right">TOOK</span>
        </div>
        <div className="relative">
          <div
            className={cn(GRID, 'pointer-events-none absolute inset-0 hidden @min-[700px]:grid')}
          >
            <span className="relative col-start-2 h-full" aria-hidden>
              {ticks.map((t) => (
                <span
                  key={t}
                  className="absolute inset-y-0 w-px bg-border"
                  style={{ left: `${String(scale(t))}%` }}
                />
              ))}
            </span>
          </div>
          <div className="relative">
            {!zoomed && group('request', 'Request', spans)}
            {(zoomed || !closed.includes('request')) &&
              shown.map((g) => (
                <div key={g.side}>
                  {group(g.side, g.label, g.spans)}
                  {!closed.includes(g.side) &&
                    g.spans.map((s) => {
                      const on = s === selected
                      return (
                        <div key={s.key}>
                          <button
                            type="button"
                            aria-pressed={on}
                            onClick={() => {
                              setPicked(s.key)
                            }}
                            className={cn(ROW, on ? 'bg-hover-band' : 'hover:bg-hover-band')}
                          >
                            <span
                              className={cn(
                                'truncate pl-[38px]',
                                on && 'font-semibold',
                                s.failed && 'text-status-5xx-text',
                              )}
                            >
                              {s.label}
                            </span>
                            {bar(g.side, s.start, s.end, s.failed ? 'bg-status-5xx' : '')}
                            {time(s.end - s.start)}
                          </button>
                          {on && facts && (
                            <div className="border-y bg-secondary p-3.5 @min-[1000px]:hidden">
                              <DetailsList items={facts} />
                            </div>
                          )}
                        </div>
                      )
                    })}
                </div>
              ))}
          </div>
        </div>
        {gateway && lengthOf(gateway.spans) > 0 && spans.length > gateway.spans.length && (
          <div className="flex justify-end border-t p-2">
            <Button
              variant="outline"
              size="sm"
              onClick={() => {
                setZoomed(!zoomed)
                setPicked(undefined)
              }}
            >
              {zoomed ? <ZoomOut /> : <ZoomIn />}
              {zoomed ? 'Show whole request' : 'Zoom to gateway'}
            </Button>
          </div>
        )}
      </div>
      {selected && facts && (
        <section
          aria-label={selected.label}
          className="hidden flex-col gap-3.5 rounded-lg border bg-secondary p-4 @min-[1000px]:flex"
        >
          <div className="flex items-baseline justify-between gap-3">
            <h3 className="text-sm font-semibold">{selected.label}</h3>
            <span className="font-mono text-xs text-muted-foreground">
              {took(selected.end - selected.start)}
            </span>
          </div>
          <DetailsList items={facts} />
        </section>
      )}
    </div>
  )
}
