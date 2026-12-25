import { KeyRound, Plus } from 'lucide-react'
import { useCallback, useState } from 'react'
import { ListCard } from '@/components/card'
import { DataTable, type Column } from '@/components/data-table'
import { EmptyState } from '@/components/empty-state'
import { FilterChip } from '@/components/filter-chip'
import { PageBody } from '@/components/layout/page-body'
import { PageHeader } from '@/components/layout/page-header'
import { NeedsAttention } from '@/components/needs-attention'
import { OnSwitch } from '@/components/on-switch'
import { CardFooter, Pager } from '@/components/pager'
import { ProviderLogo } from '@/components/provider-logo'
import { SearchInput } from '@/components/search-input'
import { Button } from '@/components/ui/button'
import { useBudgets } from '@/features/budgets/api'
import { BudgetUse } from '@/features/budgets/budget-use'
import {
  useKeyList,
  useKeyUsage,
  useSetKeyStatus,
  type CreatedKey,
  type VirtualKey,
} from '@/features/keys/api'
import { keyIssues } from '@/features/keys/attention'
import { CreateKeyPanel } from '@/features/keys/create-panel'
import { SecretDialog } from '@/features/keys/secret-dialog'
import { useClock } from '@/lib/clock'
import { expiryDue, expiryText } from '@/lib/expiry'
import { formatCount } from '@/lib/format'
import { providerLabel } from '@/lib/provider-colors'
import { ago } from '@/lib/relative-time'
import { useTimezone } from '@/lib/timezone'
import { pageOf, useUrlState } from '@/lib/use-url-state'

const PAGE = 10

const STATUS = [
  { value: 'on', label: 'On' },
  { value: 'off', label: 'Off' },
  { value: 'expired', label: 'Expired' },
]

const statusOf = (k: VirtualKey, now: Date) =>
  !k.is_active ? 'off' : k.expires_at && new Date(k.expires_at) <= now ? 'expired' : 'on'

// 05.1 · Virtual keys: what needs a person, then every key with its budget and its use.
export default function VirtualKeysPage() {
  const list = useKeyList()
  const budgets = useBudgets()
  const usage = useKeyUsage()
  const status = useSetKeyStatus()
  const { zone } = useTimezone()
  const now = new Date(useClock(10_000))
  const { get, set } = useUrlState()
  const [creating, setCreating] = useState(false)
  const [created, setCreated] = useState<CreatedKey | null>(null)

  const q = get('q').toLowerCase()
  const provider = get('provider')
  const wanted = get('status')
  const keys = list.data?.virtual_keys ?? []
  const matches = keys.filter(
    (k) =>
      [k.client_id, k.display_prefix].some((text) => text.toLowerCase().includes(q)) &&
      (!provider || k.provider_configs.some((c) => c.provider === provider)) &&
      (!wanted || statusOf(k, now) === wanted),
  )
  const filtered = matches.length !== keys.length
  const page = Math.min(pageOf(get('page')), Math.max(1, Math.ceil(matches.length / PAGE)))
  const providers = [...new Set(keys.flatMap((k) => k.provider_configs.map((c) => c.provider)))]
  const search = useCallback(
    (text: string) => {
      set({ q: text, page: '' })
    },
    [set],
  )

  const columns: Column<VirtualKey>[] = [
    {
      key: 'key',
      label: 'Key',
      width: 'w-auto',
      cell: (k) => (
        <span className="flex flex-col gap-0.5">
          <span className="truncate font-medium">{k.client_id}</span>
          <span className="truncate font-mono text-xs text-muted-foreground">
            {k.display_prefix}…
          </span>
        </span>
      ),
    },
    {
      key: 'providers',
      label: 'Providers',
      width: 'w-[104px]',
      priority: 3,
      cell: (k) => (
        <span className="flex gap-2">
          {k.provider_configs.map((c) => (
            <span key={c.provider} title={providerLabel(c.provider)}>
              <ProviderLogo provider={c.provider} className="size-[18px]" />
              <span className="sr-only">{providerLabel(c.provider)}</span>
            </span>
          ))}
        </span>
      ),
    },
    {
      key: 'budget',
      label: 'Budget used',
      width: 'w-[26%]',
      priority: 2,
      cell: (k) => {
        const b = budgets.data?.find((x) => x.id === k.budget_id)
        return b ? <BudgetUse budget={b} /> : '–'
      },
    },
    {
      key: 'requests',
      label: 'Requests',
      width: 'w-[96px]',
      align: 'right',
      cell: (k) => (
        <span className="font-mono text-xs">
          {usage.data ? formatCount(usage.data.get(k.id)?.requests ?? 0) : '–'}
        </span>
      ),
    },
    {
      key: 'used',
      label: 'Last used',
      width: 'w-[116px]',
      priority: 3,
      cell: (k) => {
        const at = usage.data?.get(k.id)?.last_used_at
        return at ? ago(at, now) : usage.data ? 'Never' : '–'
      },
    },
    {
      key: 'expires',
      label: 'Expires',
      width: 'w-[156px]',
      priority: 2,
      cell: (k) => (
        <span
          className={
            k.is_active && expiryDue(k.expires_at, zone, now) ? 'text-status-4xx-text' : undefined
          }
        >
          {expiryText(k.expires_at, zone, now)}
        </span>
      ),
    },
    {
      key: 'on',
      label: 'On',
      width: 'w-[68px]',
      align: 'right',
      control: true,
      cell: (k) => (
        <OnSwitch
          name={k.client_id}
          on={k.is_active}
          onToggle={(active) => status.mutateAsync({ id: k.id, active })}
        />
      ),
    },
  ]

  const create = (
    <Button
      onClick={() => {
        setCreating(true)
      }}
    >
      <Plus />
      Create key
    </Button>
  )
  const on = keys.filter((k) => k.is_active).length

  return (
    <>
      <PageHeader title="Virtual keys" actions={create} />
      <PageBody>
        {list.data && (
          <NeedsAttention
            icon={() => <KeyRound className="size-4" />}
            items={keyIssues(list.data, zone, now).map((i) => ({ ...i, action: 'Review' }))}
          />
        )}
        {list.data && keys.length === 0 ? (
          <ListCard>
            <EmptyState icon={KeyRound} title="No virtual keys yet" action={create}>
              Give each app or customer its own key, with its own models and budget.
            </EmptyState>
          </ListCard>
        ) : (
          <>
            <div className="flex flex-wrap items-center gap-2.5">
              <SearchInput
                label="Search by name or key"
                value={get('q')}
                onChange={search}
                className="min-w-60 flex-1"
              />
              <FilterChip
                label="Provider"
                value={provider}
                options={providers.sort().map((p) => ({ value: p, label: providerLabel(p) }))}
                onChange={(next) => {
                  set({ provider: next, page: '' })
                }}
              />
              <FilterChip
                label="Status"
                value={wanted}
                options={STATUS}
                onChange={(next) => {
                  set({ status: next, page: '' })
                }}
              />
            </div>
            <ListCard>
              <DataTable
                label="Virtual keys"
                columns={columns}
                rows={matches.slice((page - 1) * PAGE, page * PAGE)}
                rowKey={(k) => k.id}
                rowHref={(k) => `/governance/virtual-keys/${encodeURIComponent(k.id)}`}
                rowLabel={(k) => `Open ${k.client_id}`}
                dim={(k) => !k.is_active}
                height="lg"
                chevron
                loading={list.isPending}
                loadingRows={5}
                failure={list}
                empty={
                  <EmptyState
                    title="No keys match"
                    action={
                      <Button
                        variant="outline"
                        onClick={() => {
                          set({ q: '', provider: '', status: '', page: '' })
                        }}
                      >
                        Clear filters
                      </Button>
                    }
                  >
                    Try another name or remove a filter.
                  </EmptyState>
                }
              />
              {matches.length > PAGE || filtered ? (
                matches.length > 0 && (
                  <Pager
                    page={page}
                    size={PAGE}
                    total={matches.length}
                    noun={matches.length === 1 ? 'key' : 'keys'}
                    onPage={(next) => {
                      set({ page: next === 1 ? '' : String(next) })
                    }}
                  />
                )
              ) : (
                <CardFooter end="Requests in the last 24 hrs">
                  {list.data
                    ? `${String(keys.length)} ${keys.length === 1 ? 'key' : 'keys'}, ${String(on)} on`
                    : ''}
                </CardFooter>
              )}
            </ListCard>
          </>
        )}
      </PageBody>
      <CreateKeyPanel open={creating} onOpenChange={setCreating} onCreated={setCreated} />
      <SecretDialog
        secret={created?.key ?? null}
        title={`${created?.virtual_key.client_id ?? 'The key'} is ready`}
        onClose={() => {
          setCreated(null)
        }}
      />
    </>
  )
}
