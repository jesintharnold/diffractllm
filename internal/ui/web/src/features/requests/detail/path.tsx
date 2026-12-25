import {
  ArrowRight,
  Check,
  ChevronRight,
  CircleX,
  FileText,
  KeyRound,
  Monitor,
  Route,
  Undo2,
  Wallet,
  type LucideIcon,
} from 'lucide-react'
import type { ReactNode } from 'react'
import { Link } from 'react-router'
import { ProviderLogo } from '@/components/provider-logo'
import { StatusPill } from '@/components/status-pill'
import type { RequestDetail } from '@/features/requests/api'
import { affinityText } from '@/features/requests/affinity'
import type { ContextNames } from '@/features/requests/detail/context-names'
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
import { formatInZone, useTimezone } from '@/lib/timezone'
import { cn } from '@/lib/utils'

interface Step {
  label: string
  icon: ReactNode
  name: string
  to?: string // where the key, budget or credential is managed
  state: 'ok' | 'failed' | 'skipped'
  text: string
  time?: string
}

const icon = (Icon: LucideIcon) => (
  <Icon className="size-4 shrink-0 text-muted-foreground" aria-hidden />
)

function stepsOf(d: RequestDetail, spans: Span[], names: ContextNames) {
  const step = (
    keys: SpanKey[],
    good: string,
    rest: Pick<Step, 'label' | 'icon' | 'name' | 'to'>,
  ): Step => {
    const own = spans.filter((s) => keys.includes(s.key))
    if (own.length === 0) {
      return { ...rest, state: 'skipped', text: 'Not reached' }
    }
    const failed = own.some((s) => s.failed)
    return {
      ...rest,
      state: failed ? 'failed' : 'ok',
      text: failed ? reasonOf(d) : good,
      time: took(lengthOf(own)),
    }
  }
  const { provider } = d.model
  const attempts = d.upstream.attempts ?? 1
  const gateway = [
    step(['auth'], 'Accepted', {
      label: 'Virtual key',
      icon: icon(KeyRound),
      name: d.context.client_id ?? names.key?.label ?? 'Unknown',
      to: names.key?.to,
    }),
    step(['read_body', 'parse'], 'Valid', {
      label: 'Request',
      icon: icon(FileText),
      name: sentence(kindLabel(d.request_kind)) + (d.model.stream ? ', streamed' : ''),
    }),
    step(['admission'], 'Allowed', {
      label: 'Budget',
      icon: icon(Wallet),
      name: names.budget?.label ?? 'None',
      to: names.budget?.to,
    }),
    step(['routing'], d.session ? affinityText(d.session.affinity) : 'Credential picked', {
      label: 'Routing',
      icon: icon(Route),
      name: d.context.credential ?? '–',
      to:
        provider && d.context.credential
          ? `/models/api-keys/${encodeURIComponent(provider)}`
          : undefined,
    }),
  ]
  const upstream = step(
    ['upstream', 'first_token', 'response'],
    `Answered, ${String(attempts)} ${attempts === 1 ? 'attempt' : 'attempts'}`,
    {
      label: provider ? providerLabel(provider) : 'Provider',
      icon: <ProviderLogo provider={provider ?? ''} className="size-4" />,
      name: d.model.model ?? d.model.requested ?? '–',
    },
  )
  return { gateway, upstream }
}

const STATE = {
  ok: 'text-muted-foreground',
  failed: 'text-status-5xx-text',
  skipped: 'text-muted-foreground',
}

function State({ step }: { step: Step }) {
  return (
    <span className={cn('flex min-w-0 items-center gap-1.5 text-xs', STATE[step.state])}>
      {step.state === 'ok' && (
        <Check className="size-3.5 shrink-0 text-status-2xx-text" aria-hidden />
      )}
      {step.state === 'failed' && <CircleX className="size-3.5 shrink-0" aria-hidden />}
      <span className="truncate" title={step.text}>
        {step.text}
      </span>
    </span>
  )
}

function Name({ step }: { step: Step }) {
  if (!step.to || step.state === 'skipped') {
    return (
      <span className="truncate text-sm font-semibold" title={step.name}>
        {step.name}
      </span>
    )
  }
  return (
    <Link
      to={step.to}
      className="flex w-fit max-w-full min-w-0 items-center gap-1 rounded-sm text-sm font-semibold outline-none hover:underline focus-visible:ring-2 focus-visible:ring-ring"
    >
      <span className="truncate" title={step.name}>
        {step.name}
      </span>
      <ChevronRight className="size-3.5 shrink-0 text-muted-foreground" aria-hidden />
    </Link>
  )
}

const box = (step: Step) =>
  cn(
    'relative rounded-lg border bg-card',
    step.state === 'failed' && 'border-status-5xx',
    step.state === 'skipped' && 'border-dashed opacity-60',
  )

// Side by side: the way there from left to right, and the answer back below it. The answer starts at
// the step where the request ended.
function Wide({
  client,
  gateway,
  upstream,
  pod,
  inGateway,
  answer,
  good,
}: Parts & { answer: ReactNode }) {
  const steps = [client, ...gateway, upstream]
  const failedAt = steps.findIndex((s) => s.state === 'failed')
  const from = failedAt > 0 ? failedAt : steps.length - 1
  const column = (i: number) => i * 2 + 1
  const line = good ? 'border-status-2xx' : 'border-status-5xx'
  const whole = from === steps.length - 1
  return (
    <div className="hidden grid-cols-[minmax(0,140fr)_40px_minmax(0,160fr)_24px_minmax(0,160fr)_24px_minmax(0,160fr)_24px_minmax(0,160fr)_40px_minmax(0,200fr)] grid-rows-[44px_92px_52px_auto] @min-[900px]:grid">
      <div className="col-[3/10] row-[1/3] -mx-3.5 -mb-3.5 rounded-xl border bg-secondary" />
      <div className="col-[3/10] row-1 flex items-center justify-between self-center text-xs">
        <Gateway pod={pod} />
        <span className="shrink-0 pl-3 text-muted-foreground">{inGateway}</span>
      </div>
      {steps.map((s, i) => (
        <div
          key={s.label}
          style={{ gridColumn: column(i) }}
          className={cn(box(s), 'row-2 flex min-w-0 flex-col justify-center gap-2 px-3')}
        >
          <span className="flex min-w-0 items-center gap-2 text-xs">
            {s.icon}
            <span className="truncate text-muted-foreground">{s.label}</span>
            {s.time && (
              <span className="ml-auto font-mono text-2xs whitespace-nowrap text-muted-foreground">
                {s.time}
              </span>
            )}
          </span>
          <Name step={s} />
          <State step={s} />
        </div>
      ))}
      {steps.slice(1).map((s, i) => (
        <ArrowRight
          key={s.label}
          style={{ gridColumn: column(i) + 1 }}
          className={cn(
            'relative row-2 size-4 place-self-center text-muted-foreground',
            s.state === 'skipped' && 'opacity-40',
          )}
          aria-hidden
        />
      ))}
      <span
        className={cn('relative col-1 row-3 mt-2 w-1/2 justify-self-end border-b border-l', line)}
        aria-hidden
      >
        <span
          className={cn('absolute -top-px -left-[4.5px] size-2 rotate-45 border-t border-l', line)}
        />
      </span>
      <span
        style={{ gridColumn: `2 / ${String(column(from))}` }}
        className={cn('row-3 mt-2 border-b', line)}
        aria-hidden
      />
      <span
        style={{ gridColumn: column(from) }}
        className={cn('relative row-3 w-1/2 border-r border-b', line)}
        aria-hidden
      />
      <span
        className={cn(
          'z-1 flex h-6 w-fit items-center gap-2 text-sm font-medium',
          whole
            ? 'col-[2/10] row-3 translate-y-3 self-end bg-card px-2.5'
            : 'col-[1/-1] row-4 mt-3',
        )}
      >
        {answer}
      </span>
    </div>
  )
}

function Row({ step, last }: { step: Step; last?: boolean }) {
  return (
    <li
      className={cn(
        box(step),
        'grid grid-cols-[20px_minmax(0,1fr)_auto] items-center gap-x-3 gap-y-1 px-3 py-2 @min-[560px]:h-11 @min-[560px]:grid-cols-[20px_110px_minmax(0,1fr)_minmax(0,1fr)_70px] @min-[560px]:py-0',
        !last &&
          'after:absolute after:top-full after:left-[21px] after:h-2.5 after:w-px after:bg-input',
      )}
    >
      <span className="row-span-2 @min-[560px]:row-span-1">{step.icon}</span>
      <span className="text-xs text-muted-foreground">{step.label}</span>
      <span className="col-start-2 row-start-2 min-w-0 @min-[560px]:col-start-3 @min-[560px]:row-start-1">
        <Name step={step} />
      </span>
      <span className="col-start-3 row-start-2 min-w-0 @min-[560px]:col-start-4 @min-[560px]:row-start-1">
        <State step={step} />
      </span>
      <span className="col-start-3 row-start-1 text-right font-mono text-xs text-muted-foreground @min-[560px]:col-start-5">
        {step.time}
      </span>
    </li>
  )
}

// The same steps below each other, for a tablet and a phone.
function Stacked({
  client,
  gateway,
  upstream,
  pod,
  inGateway,
  answer,
  good,
}: Parts & { answer: ReactNode }) {
  return (
    <ol className="flex flex-col gap-2.5 @min-[900px]:hidden">
      <Row step={client} />
      <li className="-mx-2 rounded-xl border bg-secondary p-2 pt-0">
        <div className="flex h-9 items-center justify-between px-1 text-xs">
          <Gateway pod={pod} />
          <span className="shrink-0 pl-3 text-muted-foreground">{inGateway}</span>
        </div>
        <ol className="flex flex-col gap-2.5">
          {gateway.map((s, i) => (
            <Row key={s.label} step={s} last={i === gateway.length - 1} />
          ))}
        </ol>
      </li>
      <Row step={upstream} />
      <li
        className={cn(
          'flex min-h-11 flex-wrap items-center gap-3 rounded-lg border px-3 py-2 text-sm font-medium',
          good ? 'border-status-2xx' : 'border-status-5xx',
        )}
      >
        <Undo2
          className={cn('size-4', good ? 'text-status-2xx-text' : 'text-status-5xx-text')}
          aria-hidden
        />
        {answer}
      </li>
    </ol>
  )
}

// The gateway, and which of its pods served the request.
function Gateway({ pod }: { pod?: string }) {
  return (
    <span className="flex min-w-0 gap-2">
      <span className="font-semibold">DiffractLLM</span>
      {pod && (
        <span className="truncate font-mono text-muted-foreground" title={pod}>
          {pod}
        </span>
      )}
    </span>
  )
}

interface Parts {
  client: Step
  gateway: Step[]
  upstream: Step
  pod?: string
  inGateway: string
  good: boolean
}

// 08.2, simple: who the request passed, what each of them said, and what went back.
export function RequestPath({
  detail: d,
  spans,
  names,
}: {
  detail: RequestDetail
  spans: Span[]
  names: ContextNames
}) {
  const { zone } = useTimezone()
  const input = d.tokens.input ?? 0
  const output = d.tokens.output ?? 0
  const good = d.result === 'ok'
  const parts: Parts = {
    ...stepsOf(d, spans, names),
    client: {
      label: 'Client',
      icon: icon(Monitor),
      name: input > 0 ? `${formatCount(input)} tokens` : 'Sent a request',
      state: 'ok',
      text: `Sent ${formatInZone(new Date(d.started_at), zone, 'HH:mm:ss')}`,
    },
    pod: d.pod,
    inGateway: `${took(lengthOf(spans.filter((s) => s.side === 'gateway')))} in the gateway`,
    good,
  }
  const answer = (
    <>
      {d.http_status > 0 && (
        <StatusPill tone={statusTone(d.http_status)} className="font-mono">
          {d.http_status}
        </StatusPill>
      )}
      <span className="min-w-0">
        {[
          good ? (output > 0 ? `${formatCount(output)} tokens back` : 'Answered') : reasonOf(d),
          d.ttft_ms && `first at ${took(d.ttft_ms)}`,
          `finished at ${took(d.latency_ms)}`,
        ]
          .filter(Boolean)
          .join(', ')}
      </span>
    </>
  )
  return (
    <>
      <Wide {...parts} answer={answer} />
      <Stacked {...parts} answer={answer} />
    </>
  )
}
