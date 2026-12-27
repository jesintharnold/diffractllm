import { ScrollText } from 'lucide-react'
import { useMemo, useState } from 'react'
import { Link, useLocation, useParams } from 'react-router'
import { Card, CardHeader } from '@/components/card'
import { CopyButton } from '@/components/copy-button'
import { DetailsList } from '@/components/details-list'
import { EmptyState } from '@/components/empty-state'
import { InlineAlert } from '@/components/inline-alert'
import { KpiStrip, type Kpi } from '@/components/kpi-strip'
import { PageBody } from '@/components/layout/page-body'
import { PageHeader } from '@/components/layout/page-header'
import { Segmented } from '@/components/segmented'
import { StatusPill } from '@/components/status-pill'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { isNotFound, useRequestDetail, type RequestDetail } from '@/features/requests/api'
import { useContextNames } from '@/features/requests/detail/context-names'
import { toolCallCounts } from '@/features/requests/detail/content'
import { ConversationCard } from '@/features/requests/detail/conversation'
import { CostCard } from '@/features/requests/detail/cost'
import { DetailsCard } from '@/features/requests/detail/details-card'
import { RequestPath } from '@/features/requests/detail/path'
import { PayloadCard } from '@/features/requests/detail/payload'
import { SessionCard } from '@/features/requests/detail/session-card'
import { ToolCallsCard } from '@/features/requests/detail/tools'
import { reasonOf, spansOf } from '@/features/requests/detail/trace'
import { Waterfall } from '@/features/requests/detail/waterfall'
import { formatCount, formatLatency, formatPercent, formatText, formatUSD } from '@/lib/format'
import { statusTone } from '@/lib/http-status'
import { providerLabel } from '@/lib/provider-colors'
import { formatInZone, useTimezone } from '@/lib/timezone'

const LIST = '/observability/requests'
const LABELS = ['Model', 'Latency', 'Tokens', 'Cached input', 'Cost']
const VIEWS = [
  { value: 'simple', label: 'Simple' },
  { value: 'detailed', label: 'Detailed' },
] as const

// The list the admin came from, filters and page included, so Back returns to the same view.
function useBack() {
  const state = useLocation().state as { back?: unknown } | null
  return {
    to: typeof state?.back === 'string' ? `${LIST}${state.back}` : LIST,
    label: 'Requests',
  }
}

function numbers(d: RequestDetail): Kpi[] {
  const calls = d.tool_calls ?? []
  const { input = 0, output = 0, cached_input: cached = 0, billed = 0 } = d.tokens
  return [
    {
      label: 'Model',
      value: d.model.model ?? d.model.requested,
      detail: d.model.provider ? providerLabel(d.model.provider) : 'No provider was called',
    },
    {
      label: 'Latency',
      value: formatText(formatLatency(d.latency_ms)),
      detail: d.model.stream ? 'Streamed' : 'Not streamed',
    },
    {
      label: 'Tokens',
      value: billed > 0 ? formatCount(billed) : undefined,
      detail: billed > 0 ? `${formatCount(input)} in, ${formatCount(output)} out` : undefined,
    },
    calls.length > 0
      ? {
          label: 'Tool calls',
          value: formatCount(calls.length),
          detail: toolCallCounts(calls),
        }
      : {
          label: 'Cached input',
          value: input > 0 ? formatCount(cached) : undefined,
          detail:
            input > 0
              ? `${formatText(formatPercent(Math.min(cached / input, 1)))} of input`
              : undefined,
        },
    {
      label: 'Cost',
      value: formatUSD(d.cost.total_usd).value,
      detail:
        d.cost.total_usd > 0 && billed > 0
          ? `${formatUSD((d.cost.total_usd / billed) * 1e6).value} per 1M tokens`
          : d.cost.total_usd > 0
            ? undefined
            : 'Nothing billed',
    },
  ]
}

function Loading() {
  return (
    <>
      <KpiStrip label="Request" loading items={LABELS.map((label) => ({ label }))} />
      <Card className="flex flex-col gap-4 p-4" aria-busy>
        <CardHeader title="Request path" />
        <div className="grid grid-cols-2 gap-6 pb-14 sm:grid-cols-3 lg:grid-cols-6">
          {LABELS.concat('Provider').map((label) => (
            <Skeleton key={label} className="h-[92px] rounded-lg" />
          ))}
        </div>
      </Card>
      <div className="grid items-start gap-4 lg:grid-cols-[minmax(0,1fr)_340px]">
        <Card className="flex flex-col gap-3.5 p-[18px]">
          <CardHeader title="Cost" />
          <DetailsList
            loading
            items={['Input', 'Cached input', 'Output', 'Total'].map((label) => ({
              label,
              value: '',
            }))}
          />
        </Card>
        <Card className="flex flex-col gap-3.5 p-[18px]">
          <CardHeader title="Details" />
          <DetailsList
            loading
            items={[
              'Key',
              'Client request ID',
              'Endpoint',
              'Requested model',
              'Provider model',
            ].map((label) => ({ label, value: '' }))}
          />
        </Card>
      </div>
    </>
  )
}

function Shown({ detail: d }: { detail: RequestDetail }) {
  const names = useContextNames(d)
  const spans = useMemo(() => spansOf(d), [d])
  const [view, setView] = useState<(typeof VIEWS)[number]['value']>('simple')
  const calls = d.tool_calls ?? []
  return (
    <>
      <KpiStrip label="Request" items={numbers(d)} />
      {d.error && (
        <InlineAlert tone="bad" title={reasonOf(d)}>
          {d.error.message}
        </InlineAlert>
      )}
      <Card className="@container flex flex-col gap-3 p-4">
        <CardHeader title="Request path">
          {spans.length > 0 && (
            <Segmented
              fill
              className="w-[176px]"
              label="Request path"
              value={view}
              options={VIEWS}
              onChange={setView}
            />
          )}
        </CardHeader>
        {spans.length === 0 ? (
          <p className="pb-2 text-sm text-muted-foreground">
            No times were recorded for this request.
          </p>
        ) : view === 'simple' ? (
          <RequestPath detail={d} spans={spans} names={names} />
        ) : (
          <Waterfall detail={d} spans={spans} names={names} />
        )}
      </Card>
      {(d.request_kind === 'chat' || d.request_kind === 'responses') && (
        <ConversationCard detail={d} />
      )}
      {calls.length > 0 && <ToolCallsCard detail={d} calls={calls} />}
      <div className="grid items-start gap-4 lg:grid-cols-[minmax(0,1fr)_340px]">
        <div className="flex min-w-0 flex-col gap-4">
          {d.session ? (
            <div className="grid gap-4 xl:grid-cols-2">
              <SessionCard detail={d} session={d.session} />
              <CostCard detail={d} />
            </div>
          ) : (
            <CostCard detail={d} />
          )}
          <PayloadCard detail={d} />
        </div>
        <DetailsCard detail={d} names={names} />
      </div>
    </>
  )
}

// 08.2 · one request: where it went, how long each step took, what was asked and answered, and what it cost.
export default function RequestPage() {
  const { id = '' } = useParams()
  const request = useRequestDetail(id)
  const back = useBack()
  const { zone } = useTimezone()
  const d = request.data
  return (
    <>
      <PageHeader
        title={d?.id ?? id}
        titleClassName="font-mono text-md"
        icon={<ScrollText className="size-4" />}
        back={back}
        badges={
          d && (
            <>
              <CopyButton label="Copy request ID" of={() => document.querySelector('h1')} />
              {d.result === 'client_abort' ? (
                <StatusPill tone="neutral">Cancelled</StatusPill>
              ) : (
                <StatusPill tone={statusTone(d.http_status)} className="font-mono">
                  {d.http_status}
                </StatusPill>
              )}
            </>
          )
        }
        aside={d && formatInZone(new Date(d.started_at), zone, 'MMM d, yyyy, HH:mm:ss.SSS')}
      />
      <PageBody>
        {d ? (
          <Shown key={d.id} detail={d} />
        ) : isNotFound(request.error) ? (
          <Card>
            <EmptyState
              icon={ScrollText}
              title="This request is not in the log"
              action={
                <Button variant="outline" asChild>
                  <Link to={back.to}>View requests</Link>
                </Button>
              }
            >
              It is not written yet, or it was deleted when its time to keep it ended.
            </EmptyState>
          </Card>
        ) : request.isError ? (
          <InlineAlert
            tone="bad"
            title="The request did not load"
            retrying={request.isFetching}
            onRetry={() => void request.refetch()}
          >
            {request.error.message}
          </InlineAlert>
        ) : (
          <Loading />
        )}
      </PageBody>
    </>
  )
}
