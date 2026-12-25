import { KeyRound, Plus, Settings } from 'lucide-react'
import { useState } from 'react'
import { useParams } from 'react-router'
import { Card, CardHeader, ListCard } from '@/components/card'
import { DataTable, type Column } from '@/components/data-table'
import { EmptyState } from '@/components/empty-state'
import { KpiStrip } from '@/components/kpi-strip'
import { PageBody } from '@/components/layout/page-body'
import { PageHeader } from '@/components/layout/page-header'
import { OnSwitch } from '@/components/on-switch'
import { CardFooter } from '@/components/pager'
import { ProviderLogo } from '@/components/provider-logo'
import { Tag } from '@/components/tag'
import { Button } from '@/components/ui/button'
import { useProviderUsage24h } from '@/features/catalog/api'
import {
  isSupported,
  useAllCredentials,
  useCredentialUsage,
  useProviders,
  useUpdateCredential,
  type Credential,
} from '@/features/providers/api'
import { isLive, servesAll } from '@/features/providers/attention'
import { CredentialPanel } from '@/features/providers/credential-panel'
import { ProviderSettingsPanel } from '@/features/providers/settings-panel'
import { useClock } from '@/lib/clock'
import { expiryDue, expiryText } from '@/lib/expiry'
import { formatCount, formatUSD } from '@/lib/format'
import { providerLabel } from '@/lib/provider-colors'
import { ago } from '@/lib/relative-time'
import { useTimezone } from '@/lib/timezone'
import { useUrlState } from '@/lib/use-url-state'

const SIGN_IN = {
  azure_api_key: 'API key',
  azure_service_principal: 'Entra ID',
  azure_default_credential: 'Default',
}

// "All, 3 deployments" · "gpt-4o, gpt-4o-mini"
function modelsOf(c: Credential): string {
  const mapped = Object.keys(c.aliases ?? {}).length
  const deployments =
    mapped > 0 ? `, ${String(mapped)} ${mapped === 1 ? 'deployment' : 'deployments'}` : ''
  return `${servesAll(c) ? 'All' : c.allowed_models.join(', ')}${deployments}`
}

// 04.2 · one provider and its credentials. `?edit=` opens one of them, from "Needs attention".
export default function ProviderPage() {
  const { provider = '' } = useParams()
  const label = providerLabel(provider)
  const credentials = useAllCredentials()
  const row = useProviders().data?.find((p) => p.name === provider)
  const usage = useCredentialUsage(provider)
  const day = useProviderUsage24h()
  const update = useUpdateCredential()
  const { zone } = useTimezone()
  const now = new Date(useClock(10_000))
  const { get, set } = useUrlState()
  const [adding, setAdding] = useState(false)
  const [settingsOpen, setSettingsOpen] = useState(false)

  const all = credentials.data ?? []
  const rows = all
    .filter((c) => c.provider === provider)
    .sort((a, b) => a.name.localeCompare(b.name))
  const on = rows.filter((c) => isLive(c, now)).length
  const used = day.data?.rows.find((r) => r.provider === provider)
  const supported = isSupported(provider) && row?.adapter_enabled !== false

  const asked = rows.find((c) => c.id === get('edit'))
  const [shown, setShown] = useState<Credential | null>(null)
  const editing = asked ?? (adding ? null : shown) // stays while the panel slides out
  const open = (c: Credential) => {
    setShown(c)
    set({ edit: c.id })
  }

  const columns: Column<Credential>[] = [
    {
      key: 'name',
      label: 'Name',
      width: 'w-auto',
      cell: (c) => <span className="font-medium">{c.name}</span>,
    },
    {
      key: 'auth',
      label: 'Sign-in',
      width: 'w-[120px]',
      priority: 3,
      cell: (c) => <Tag>{SIGN_IN[c.settings?.azure?.auth_mode ?? 'azure_api_key']}</Tag>,
    },
    { key: 'models', label: 'Models', width: 'w-[20%]', priority: 2, cell: modelsOf },
    {
      key: 'expires',
      label: 'Expires',
      width: 'w-[160px]',
      priority: 2,
      cell: (c) => (
        <span
          className={
            c.enabled && expiryDue(c.expires_at, zone, now) ? 'text-status-4xx-text' : undefined
          }
        >
          {expiryText(c.expires_at, zone, now)}
        </span>
      ),
    },
    {
      key: 'used',
      label: 'Last used',
      width: 'w-[110px]',
      priority: 3,
      cell: (c) => {
        const at = usage.data?.get(c.id)?.last_used_at
        return at ? ago(at, now) : usage.data ? 'Never' : '–'
      },
    },
    {
      key: 'requests',
      label: 'Requests',
      width: 'w-[96px]',
      align: 'right',
      cell: (c) => (
        <span className="font-mono text-xs">
          {usage.data ? formatCount(usage.data.get(c.id)?.requests ?? 0) : '–'}
        </span>
      ),
    },
    {
      key: 'on',
      label: 'On',
      width: 'w-[68px]',
      align: 'right',
      control: true,
      cell: (c) => (
        <OnSwitch
          name={c.name}
          on={c.enabled}
          onToggle={(enabled) =>
            update.mutateAsync({ provider: c.provider, id: c.id, patch: { enabled } })
          }
        />
      ),
    },
  ]

  const add = (
    <Button
      onClick={() => {
        setAdding(true)
      }}
    >
      <Plus />
      Add credential
    </Button>
  )

  return (
    <>
      <PageHeader
        title={label}
        icon={<ProviderLogo provider={provider} />}
        back={{ to: '/models/api-keys', label: 'API keys' }}
        actions={
          supported && (
            <>
              <Button
                variant="outline"
                onClick={() => {
                  setSettingsOpen(true)
                }}
              >
                <Settings className="text-muted-foreground" />
                Settings
              </Button>
              {add}
            </>
          )
        }
      />
      <PageBody>
        {!supported ? (
          <Card>
            <EmptyState icon={KeyRound} title={`${label} is not available`}>
              This version of the gateway cannot send requests to {label}.
            </EmptyState>
          </Card>
        ) : (
          <>
            <KpiStrip
              label={`${label} summary`}
              loading={credentials.isPending}
              items={[
                {
                  label: 'Credentials',
                  value: credentials.data && String(rows.length),
                  detail:
                    rows.length === 0
                      ? 'Add one to use this provider'
                      : on === rows.length
                        ? ({ 1: 'On', 2: 'Both on' }[on] ?? 'All on')
                        : `${String(on)} on`,
                },
                {
                  label: 'Models',
                  value: row && formatCount(row.model_count),
                  detail: 'In the catalog',
                },
                {
                  label: 'Requests',
                  value: day.data && formatCount(used?.requests ?? 0),
                  detail: day.isError ? 'Metrics are not available' : 'Last 24 hrs',
                },
                {
                  label: 'Spend',
                  value: day.data && formatUSD(used?.spend_usd ?? 0).value,
                  detail: day.isError ? 'Metrics are not available' : 'Last 24 hrs',
                },
              ]}
            />
            <ListCard>
              <CardHeader
                title="Credentials"
                note="Requests in the last 24 hrs"
                className="border-b px-[18px] py-2.5"
              />
              <DataTable
                label="Credentials"
                columns={provider === 'azure' ? columns : columns.filter((c) => c.key !== 'auth')}
                rows={rows}
                rowKey={(c) => c.id}
                rowLabel={(c) => `Edit ${c.name}`}
                onRow={open}
                dim={(c) => !c.enabled}
                height="md"
                chevron
                loading={credentials.isPending}
                loadingRows={3}
                failure={credentials}
                empty={
                  <EmptyState icon={KeyRound} title="No credentials yet" action={add}>
                    Add an API key to send requests to {label}.
                  </EmptyState>
                }
              />
              {rows.length > 0 && (
                <CardFooter>Requests rotate through the credentials that are on</CardFooter>
              )}
            </ListCard>
          </>
        )}
      </PageBody>
      {supported && (
        <>
          <CredentialPanel
            provider={provider}
            editing={editing}
            open={adding || asked !== undefined}
            onOpenChange={(next) => {
              if (next) return
              setAdding(false)
              setShown(editing)
              set({ edit: '' })
            }}
          />
          <ProviderSettingsPanel
            provider={provider}
            open={settingsOpen}
            onOpenChange={setSettingsOpen}
          />
        </>
      )}
    </>
  )
}
