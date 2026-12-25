import { ChevronRight, Plus } from 'lucide-react'
import { Link } from 'react-router'
import { Card } from '@/components/card'
import { DetailsList } from '@/components/details-list'
import { InlineAlert } from '@/components/inline-alert'
import { PageBody } from '@/components/layout/page-body'
import { PageHeader } from '@/components/layout/page-header'
import { NeedsAttention } from '@/components/needs-attention'
import { ProviderLogo } from '@/components/provider-logo'
import { Button } from '@/components/ui/button'
import { Menu, MenuContent, MenuItem, MenuTrigger } from '@/components/ui/dropdown-menu'
import { Skeleton } from '@/components/ui/skeleton'
import { useProviderUsage24h } from '@/features/catalog/api'
import {
  DESCRIPTIONS,
  SUPPORTED,
  useAllCredentials,
  useProviders,
  type Credential,
} from '@/features/providers/api'
import { credentialIssues, isLive } from '@/features/providers/attention'
import { useClock } from '@/lib/clock'
import { formatCount, formatUSD } from '@/lib/format'
import { providerLabel } from '@/lib/provider-colors'
import { useTimezone } from '@/lib/timezone'

const pageOf = (provider: string) => `/models/api-keys/${encodeURIComponent(provider)}`

// The providers this build can set up: supported by the console, with an adapter in the gateway.
function useAvailable() {
  const rows = useProviders().data ?? []
  return SUPPORTED.filter((p) => rows.some((r) => r.name === p && r.adapter_enabled))
}

function LogoTile({ provider }: { provider: string }) {
  return (
    <span className="grid size-9 shrink-0 place-items-center rounded-lg border bg-secondary">
      <ProviderLogo provider={provider} />
    </span>
  )
}

function ProviderText({ provider }: { provider: (typeof SUPPORTED)[number] }) {
  return (
    <span className="flex min-w-0 flex-1 flex-col gap-0.5">
      <span className="text-sm font-semibold">{providerLabel(provider)}</span>
      <span className="truncate text-xs text-muted-foreground">{DESCRIPTIONS[provider]}</span>
    </span>
  )
}

function AddProvider() {
  const available = useAvailable()
  return (
    <Menu>
      <MenuTrigger asChild>
        <Button>
          <Plus />
          Add provider
        </Button>
      </MenuTrigger>
      <MenuContent className="w-80 max-w-[calc(100vw-2rem)]">
        {available.map((p) => (
          <MenuItem key={p} asChild className="gap-3 py-2">
            <Link to={pageOf(p)}>
              <LogoTile provider={p} />
              <ProviderText provider={p} />
            </Link>
          </MenuItem>
        ))}
      </MenuContent>
    </Menu>
  )
}

// 04.0: nothing is set up. Choosing a provider opens its page, where the key is added.
function FirstProvider() {
  const available = useAvailable()
  return (
    <div className="flex flex-1 items-center justify-center py-6">
      <Card className="flex w-full max-w-160 flex-col gap-5 rounded-2xl p-6">
        <div className="flex flex-col gap-1">
          <h2 className="text-base font-semibold">Add your first provider</h2>
          <p className="text-sm text-muted-foreground">
            Choose a provider, then enter its API key.
          </p>
        </div>
        <ul className="flex flex-col gap-2">
          {available.map((p) => (
            <li key={p}>
              <Link
                to={pageOf(p)}
                className="flex items-center gap-3 rounded-lg border p-3 transition-colors outline-none hover:bg-nav-selected focus-visible:ring-2 focus-visible:ring-ring"
              >
                <LogoTile provider={p} />
                <ProviderText provider={p} />
                <ChevronRight className="size-4 text-muted-foreground" aria-hidden />
              </Link>
            </li>
          ))}
        </ul>
      </Card>
    </div>
  )
}

function ProviderCard({ provider, credentials }: { provider: string; credentials: Credential[] }) {
  const usage = useProviderUsage24h()
  const used = usage.data?.rows.find((r) => r.provider === provider)
  const on = credentials.filter((c) => isLive(c)).length
  return (
    <Card className="relative flex flex-col gap-4 p-4 transition-colors hover:bg-nav-selected">
      <div className="flex items-center gap-3">
        <LogoTile provider={provider} />
        <h3 className="min-w-0 flex-1 truncate text-md font-semibold">
          <Link
            to={pageOf(provider)}
            className="outline-none after:absolute after:inset-0 after:rounded-xl focus-visible:after:ring-2 focus-visible:after:ring-ring"
          >
            {providerLabel(provider)}
          </Link>
        </h3>
        <ChevronRight className="size-4 text-muted-foreground" aria-hidden />
      </div>
      <div className="border-t pt-3.5">
        <DetailsList
          items={[
            {
              label: 'Credentials',
              value: `${String(on)} of ${String(credentials.length)} on`,
            },
            { label: 'Requests', value: usage.data ? formatCount(used?.requests ?? 0) : '–' },
            { label: 'Spend', value: usage.data ? formatUSD(used?.spend_usd ?? 0).value : '–' },
          ]}
        />
      </div>
    </Card>
  )
}

const GRID = 'grid gap-4 md:grid-cols-2 xl:grid-cols-3'

// 04.1 · API keys: what needs a person, then one card for each provider that is set up.
export default function ProvidersPage() {
  const credentials = useAllCredentials()
  const providers = useProviders()
  const { zone } = useTimezone()
  useClock(60_000) // keeps "expires in 3 days" current

  const all = credentials.data ?? []
  const configured = [...new Set(all.map((c) => c.provider))].sort()
  const loading = credentials.isPending || providers.isPending
  const failed = credentials.isError ? credentials : providers.isError ? providers : null

  return (
    <>
      <PageHeader title="API keys" actions={<AddProvider />} />
      <PageBody>
        {failed && all.length === 0 ? (
          <InlineAlert
            tone="bad"
            title="The providers did not load"
            retrying={failed.isFetching}
            onRetry={() => void failed.refetch()}
          >
            {failed.error.message}
          </InlineAlert>
        ) : !loading && configured.length === 0 ? (
          <FirstProvider />
        ) : (
          <>
            <NeedsAttention
              icon={(i) => (
                <ProviderLogo provider={all.find((c) => c.id === i.id)?.provider ?? ''} />
              )}
              items={credentialIssues(all, zone).map((i) => ({
                id: i.id,
                title: i.title,
                detail: `${providerLabel(i.provider)} · ${i.detail}`,
                action: 'Review',
                to: `${pageOf(i.provider)}?edit=${encodeURIComponent(i.id)}`,
              }))}
            />
            <div className="flex items-baseline gap-3">
              <h2 className="text-md font-semibold">Providers</h2>
              <span className="text-xs text-muted-foreground">Usage in the last 24 hrs</span>
            </div>
            <div className={GRID} aria-busy={loading}>
              {loading
                ? [0, 1].map((i) => (
                    <Card key={i} className="flex flex-col gap-4 p-4">
                      <Skeleton className="h-9 w-32" />
                      <Skeleton className="h-3 w-full" />
                      <Skeleton className="h-3 w-full" />
                      <Skeleton className="h-3 w-full" />
                    </Card>
                  ))
                : configured.map((p) => (
                    <ProviderCard
                      key={p}
                      provider={p}
                      credentials={all.filter((c) => c.provider === p)}
                    />
                  ))}
            </div>
          </>
        )}
      </PageBody>
    </>
  )
}
