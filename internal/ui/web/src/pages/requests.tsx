import { RefreshCw } from 'lucide-react'
import { useCallback, useEffect, useState } from 'react'
import { useLocation } from 'react-router'
import { ListCard } from '@/components/card'
import { EmptyState } from '@/components/empty-state'
import { FilterChip } from '@/components/filter-chip'
import { InlineAlert } from '@/components/inline-alert'
import { PageBody } from '@/components/layout/page-body'
import { PageHeader } from '@/components/layout/page-header'
import { Pager } from '@/components/pager'
import { SearchInput } from '@/components/search-input'
import { TimeRangePicker } from '@/components/time-range-picker'
import { Button } from '@/components/ui/button'
import { useSync } from '@/features/metrics/use-sync'
import { KpiRow } from '@/features/overview/kpi-row'
import {
  NO_FILTER,
  REQUEST_PAGE_SIZE,
  isFiltered,
  useRequestFilterOptions,
  useRequestLog,
  type RequestFilter,
  type StatusFilter,
} from '@/features/requests/api'
import { RequestColumns, RequestsTable } from '@/features/requests/request-table'
import { providerLabel } from '@/lib/provider-colors'
import { useRangeWindow, useTimeRange } from '@/lib/time-range'
import { pageOf, useUrlState } from '@/lib/use-url-state'
import { cn } from '@/lib/utils'

// How often a live table asks for newer requests, and how far past "now" a paused one looks.
const LIVE_MS = 5_000
const PAUSED_REACH_MS = 60_000

const STATUS: { value: Exclude<StatusFilter, ''>; label: string }[] = [
  { value: 'success', label: 'Success' },
  { value: 'error', label: 'All errors' },
  { value: '4xx', label: '4xx Client error' },
  { value: '5xx', label: '5xx Server error' },
  { value: 'cancelled', label: 'Cancelled' },
]

const same = (values: string[] = []) => values.map((v) => ({ value: v, label: v }))

function LiveButton({
  on,
  disabled,
  onToggle,
}: {
  on: boolean
  disabled: boolean
  onToggle: () => void
}) {
  return (
    <Button
      variant="outline"
      aria-pressed={on}
      disabled={disabled}
      onClick={onToggle}
      className={cn(on ? 'text-status-2xx-text' : 'text-muted-foreground')}
    >
      <span
        className={cn(
          'size-[7px] rounded-full',
          on ? 'bg-status-2xx motion-safe:animate-pulse' : 'border border-current',
        )}
        aria-hidden
      />
      Live
    </Button>
  )
}

// 08.1 · Requests: every request of the period, newest first. Live keeps page 1 up to date; page 2, a
// custom range or Live off hold the list still.
export default function RequestsPage() {
  const [spec, setSpec] = useTimeRange()
  const range = useRangeWindow(spec)
  const { get, set } = useUrlState()
  const address = useLocation().search
  const [live, setLive] = useState(true)
  const { sync, syncing } = useSync()

  const status = STATUS.find((s) => s.value === get('status'))?.value ?? ''
  const filter: RequestFilter = {
    q: get('q'),
    status,
    provider: get('provider'),
    model: get('model'),
    client: get('client'),
  }
  const page = pageOf(get('page'))
  const narrow = (patch: Partial<RequestFilter>) => {
    set({ ...patch, page: '' })
  }
  const search = useCallback(
    (q: string) => {
      set({ q, page: '' })
    },
    [set],
  )

  // Paused, a preset period reaches a minute past the last tick of the clock, so the rows that were on
  // screen a moment ago do not drop out of it.
  const liveOn = live && spec.kind === 'preset'
  const following = liveOn && page === 1
  const followed = useRangeWindow(spec, following ? LIVE_MS : undefined)
  const log = useRequestLog(
    following || spec.kind !== 'preset'
      ? followed
      : { from: range.from, to: new Date(range.to.getTime() + PAUSED_REACH_MS) },
    filter,
    page,
  )
  const options = useRequestFilterOptions(range).data
  const total = log.data?.total ?? 0
  const pages = Math.max(1, Math.ceil(total / REQUEST_PAGE_SIZE))

  // A shorter period can leave the address on a page that is gone.
  useEffect(() => {
    if (log.data && !log.isPlaceholderData && page > pages) {
      set({ page: pages === 1 ? '' : String(pages) })
    }
  }, [log.data, log.isPlaceholderData, page, pages, set])

  return (
    <>
      <PageHeader
        title="Requests"
        actions={
          <>
            <LiveButton
              on={liveOn}
              disabled={spec.kind !== 'preset'}
              onToggle={() => {
                setLive(!live)
              }}
            />
            <TimeRangePicker spec={spec} window={range} onChange={setSpec} />
          </>
        }
      />
      <PageBody>
        <KpiRow window={range} />
        {log.isError && (
          <InlineAlert
            tone="bad"
            title="The requests did not load"
            retrying={log.isFetching}
            onRetry={() => void log.refetch()}
          >
            {log.error.message}
          </InlineAlert>
        )}
        <ListCard>
          <div className="flex flex-wrap items-center gap-2 px-[18px] py-3">
            <SearchInput
              label="Search request ID, key or model"
              value={filter.q}
              onChange={search}
              className="min-w-60 flex-1"
            />
            <FilterChip
              label="Status"
              value={status}
              options={STATUS}
              onChange={(next) => {
                narrow({ status: next as StatusFilter })
              }}
            />
            <FilterChip
              label="Provider"
              value={filter.provider}
              options={(options?.providers ?? []).map((p) => ({
                value: p,
                label: providerLabel(p),
              }))}
              onChange={(provider) => {
                narrow({ provider })
              }}
            />
            <FilterChip
              label="Model"
              value={filter.model}
              options={same(options?.models)}
              onChange={(model) => {
                narrow({ model })
              }}
            />
            <FilterChip
              label="Virtual key"
              value={filter.client}
              options={same(options?.clients)}
              onChange={(client) => {
                narrow({ client })
              }}
            />
            <RequestColumns />
            <Button variant="outline" size="icon-lg" aria-label="Refresh" onClick={sync}>
              <RefreshCw className={cn('size-3.5', syncing && 'motion-safe:animate-spin')} />
            </Button>
          </div>
          <RequestsTable
            rows={log.data?.rows ?? []}
            loading={log.isPending}
            loadingRows={REQUEST_PAGE_SIZE}
            stale={log.isPlaceholderData}
            linkState={{ back: address }}
            empty={
              log.isError ? (
                'No requests to show.'
              ) : isFiltered(filter) ? (
                <EmptyState
                  title="No requests match"
                  action={
                    <Button
                      variant="outline"
                      onClick={() => {
                        narrow(NO_FILTER)
                      }}
                    >
                      Clear filters
                    </Button>
                  }
                >
                  Try a longer period or remove a filter.
                </EmptyState>
              ) : (
                'No requests in this period.'
              )
            }
          />
          {total > 0 && (
            <Pager
              page={Math.min(page, pages)}
              size={REQUEST_PAGE_SIZE}
              total={total}
              noun={total === 1 ? 'request' : 'requests'}
              onPage={(next) => {
                set({ page: next === 1 ? '' : String(next) })
              }}
            />
          )}
        </ListCard>
      </PageBody>
    </>
  )
}
