import { ChevronRight, KeyRound } from 'lucide-react'
import { useState } from 'react'
import { Link, useParams } from 'react-router'
import { Card, CardHeader } from '@/components/card'
import { DetailsList } from '@/components/details-list'
import { EmptyState } from '@/components/empty-state'
import { ExpiryPicker } from '@/components/expiry-picker'
import { InlineAlert } from '@/components/inline-alert'
import { PageBody } from '@/components/layout/page-body'
import { PageHeader } from '@/components/layout/page-header'
import { OnSwitch } from '@/components/on-switch'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { UsageBar } from '@/components/usage-bar'
import { useBudget } from '@/features/budgets/api'
import {
  isEnforced,
  limitMoney,
  limitState,
  money,
  perWindow,
  resetsIn,
  usedRatio,
} from '@/features/budgets/budget'
import {
  useKey,
  useKeyUsage,
  useSetKeyExpiry,
  useSetKeyStatus,
  useUpdateRouting,
  type CreatedKey,
  type VirtualKey,
} from '@/features/keys/api'
import { DeleteKey, ReplaceKey } from '@/features/keys/key-actions'
import { AddRoute, RouteList } from '@/features/keys/routing'
import {
  fromConfigs,
  modeOf,
  routingProblem,
  toConfigs,
  type RouteDraft,
} from '@/features/keys/routing-utils'
import { SecretDialog } from '@/features/keys/secret-dialog'
import { ApiError } from '@/lib/api'
import { useClock } from '@/lib/clock'
import { formatCount } from '@/lib/format'
import { ago } from '@/lib/relative-time'
import { formatInZone, useTimezone } from '@/lib/timezone'
import { useSave } from '@/lib/use-save'

const BACK = { to: '/governance/virtual-keys', label: 'Virtual keys' }

function RoutingCard({ k }: { k: VirtualKey }) {
  const update = useUpdateRouting()
  const { save, pending, error } = useSave()
  const [edited, setEdited] = useState<RouteDraft[] | null>(null)
  const saved = fromConfigs(k.provider_configs)
  const drafts = edited ?? saved
  const changed = JSON.stringify(drafts) !== JSON.stringify(saved)
  const problem = changed ? routingProblem(drafts) : null

  return (
    <Card className="overflow-hidden">
      <div className="flex flex-col gap-4 p-[18px]">
        <div className="flex items-start gap-3">
          <div className="flex min-w-0 flex-1 flex-col gap-0.5">
            <h2 className="text-md font-semibold">Providers and models</h2>
            <p className="text-xs text-muted-foreground">
              How requests are shared when the app doesn't name a provider
            </p>
          </div>
          <AddRoute value={drafts} onChange={setEdited} />
        </div>
        <RouteList value={drafts} onChange={setEdited} />
        {error && (
          <InlineAlert tone="bad" title="Not saved">
            {error}
          </InlineAlert>
        )}
      </div>
      {changed && (
        <footer className="flex flex-wrap items-center gap-2.5 border-t bg-secondary px-[18px] py-3">
          <span
            role="status"
            className={`min-w-40 flex-1 text-xs ${problem ? 'text-status-5xx-text' : 'text-muted-foreground'}`}
          >
            {problem ?? 'Unsaved changes'}
          </span>
          <Button
            variant="outline"
            disabled={pending}
            onClick={() => {
              setEdited(null)
            }}
          >
            Discard
          </Button>
          <Button
            pending={pending}
            disabled={problem !== null}
            onClick={() =>
              void save(
                () =>
                  update.mutateAsync({
                    id: k.id,
                    body: {
                      mode: modeOf(drafts),
                      load_balancer: k.load_balancer,
                      provider_configs: toConfigs(drafts),
                    },
                  }),
                'Providers and models saved',
                () => {
                  setEdited(null)
                },
              )
            }
          >
            Save
          </Button>
        </footer>
      )}
    </Card>
  )
}

function BudgetCard({ id }: { id: string }) {
  const budget = useBudget(id)
  useClock(30_000) // keeps "resets in" current
  const b = budget.data
  const state = b ? limitState(usedRatio(b)) : 'ok'
  return (
    <Card className="flex flex-col gap-3.5 p-[18px]">
      <CardHeader title="Budget">
        {b && (
          <Link
            to={`/governance/budgets/${encodeURIComponent(id)}`}
            className="flex items-center gap-1 rounded-sm text-xs text-muted-foreground outline-none hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring"
          >
            View budget
            <ChevronRight className="size-3.5" aria-hidden />
          </Link>
        )}
      </CardHeader>
      {budget.isPending ? (
        <>
          <Skeleton className="h-7 w-40" />
          <Skeleton className="h-3 w-full" />
        </>
      ) : !b ? (
        <p className="text-xs text-muted-foreground">
          {budget.error instanceof ApiError && budget.error.status === 404
            ? 'The budget of this key was deleted, so its requests fail.'
            : 'The budget did not load.'}
        </p>
      ) : (
        <>
          <p className="flex flex-wrap items-baseline gap-x-2">
            <span className="text-2xl font-semibold tabular-nums">{money(b.total_spend ?? 0)}</span>
            <span className="text-xs text-muted-foreground">
              of {limitMoney(b.budget_limit)} {perWindow(b.budget_duration)}
            </span>
          </p>
          <UsageBar ratio={usedRatio(b)} state={state} label="Budget used" />
          <p className="text-xs text-muted-foreground">
            {isEnforced(b) ? 'Requests stop at the limit.' : 'Requests continue at the limit.'}{' '}
            Resets {resetsIn(b)}.
          </p>
        </>
      )}
    </Card>
  )
}

function DetailsCard({ k }: { k: VirtualKey }) {
  const usage = useKeyUsage()
  const expiry = useSetKeyExpiry()
  const { save, pending } = useSave('The date was not changed')
  const { zone } = useTimezone()
  const now = new Date(useClock(10_000))
  const used = usage.data?.get(k.id)
  return (
    <Card className="flex flex-col gap-3.5 p-[18px]">
      <CardHeader title="Details" />
      <DetailsList
        items={[
          { label: 'Key', value: <span className="font-mono text-xs">{k.display_prefix}…</span> },
          {
            label: 'Mode',
            value: k.mode === 'weighted' ? 'Shared by weight' : 'One provider',
          },
          {
            label: 'Load balancer',
            value: k.load_balancer === 'round_robin' ? 'Round robin' : k.load_balancer,
          },
          {
            label: 'Requests, last 24 hrs',
            value: usage.data ? formatCount(used?.requests ?? 0) : '–',
          },
          {
            label: 'Last used',
            value: used ? ago(used.last_used_at, now) : usage.data ? 'Never' : '–',
          },
          { label: 'Created', value: formatInZone(new Date(k.created_at), zone, 'MMM d, yyyy') },
          {
            label: 'Expires',
            value: (
              <ExpiryPicker
                compact
                disabled={pending}
                value={k.expires_at ? new Date(k.expires_at) : null}
                onChange={(next) =>
                  void save(
                    () => expiry.mutateAsync({ id: k.id, expiresAt: next?.toISOString() ?? null }),
                    next ? 'Expiry date saved' : 'The key never expires',
                  )
                }
              />
            ),
          },
        ]}
      />
    </Card>
  )
}

function Loading() {
  return (
    <div className="grid items-start gap-4 lg:grid-cols-[minmax(0,1fr)_340px]" aria-busy>
      <Card className="flex flex-col gap-4 p-[18px]">
        <h2 className="text-md font-semibold">Providers and models</h2>
        <Skeleton className="h-14" />
        <Skeleton className="h-14" />
      </Card>
      <div className="flex flex-col gap-4">
        {['Budget', 'Details'].map((title) => (
          <Card key={title} className="flex flex-col gap-4 p-[18px]">
            <h2 className="text-md font-semibold">{title}</h2>
            <Skeleton className="h-3 w-2/3" />
            <Skeleton className="h-3" />
            <Skeleton className="h-3 w-1/2" />
          </Card>
        ))}
      </div>
    </div>
  )
}

// 05.2 · one virtual key: where its requests go, its budget and its facts.
export default function VirtualKeyPage() {
  const { id = '' } = useParams()
  const key = useKey(id)
  const status = useSetKeyStatus()
  const [asking, setAsking] = useState<'replace' | 'delete' | null>(null)
  const [created, setCreated] = useState<CreatedKey | null>(null)
  const k = key.data
  const missing = key.error instanceof ApiError && key.error.status === 404

  return (
    <>
      <PageHeader
        title={k?.client_id ?? 'Virtual key'}
        icon={<KeyRound className="size-4" />}
        back={BACK}
        actions={
          k && (
            <>
              <span className="mr-1.5 flex items-center gap-2 text-xs font-medium">
                On
                <OnSwitch
                  name={k.client_id}
                  on={k.is_active}
                  onToggle={(active) => status.mutateAsync({ id: k.id, active })}
                />
              </span>
              <Button
                variant="outline"
                onClick={() => {
                  setAsking('replace')
                }}
              >
                Replace key
              </Button>
              <Button
                variant="danger"
                onClick={() => {
                  setAsking('delete')
                }}
              >
                Delete
              </Button>
            </>
          )
        }
      />
      <PageBody>
        {k ? (
          <div className="grid items-start gap-4 lg:grid-cols-[minmax(0,1fr)_340px]">
            <RoutingCard k={k} />
            <div className="flex min-w-0 flex-col gap-4">
              <BudgetCard id={k.budget_id} />
              <DetailsCard k={k} />
            </div>
          </div>
        ) : missing ? (
          <Card>
            <EmptyState
              icon={KeyRound}
              title="This key does not exist"
              action={
                <Button variant="outline" asChild>
                  <Link to={BACK.to}>View all keys</Link>
                </Button>
              }
            >
              It was deleted, or the address is wrong.
            </EmptyState>
          </Card>
        ) : key.isError ? (
          <InlineAlert
            tone="bad"
            title="The key did not load"
            retrying={key.isFetching}
            onRetry={() => void key.refetch()}
          >
            {key.error.message}
          </InlineAlert>
        ) : (
          <Loading />
        )}
      </PageBody>
      {k && (
        <>
          <ReplaceKey
            k={k}
            open={asking === 'replace'}
            onOpenChange={() => {
              setAsking(null)
            }}
            onReplaced={setCreated}
          />
          <DeleteKey
            k={k}
            open={asking === 'delete'}
            onOpenChange={() => {
              setAsking(null)
            }}
          />
          <SecretDialog
            secret={created?.key ?? null}
            title={`The new key for ${k.client_id}`}
            onClose={() => {
              setCreated(null)
            }}
          />
        </>
      )}
    </>
  )
}
