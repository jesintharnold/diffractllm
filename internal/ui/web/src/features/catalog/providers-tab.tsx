import { ListCard } from '@/components/card'
import { DataTable, type Column } from '@/components/data-table'
import { ProviderName } from '@/components/provider-name'
import { useCatalogSummary, useProviderUsage24h } from '@/features/catalog/api'
import { formatCompact, formatCount, formatText, formatUSD } from '@/lib/format'
import { providerLabel } from '@/lib/provider-colors'

interface Row {
  name: string
  models: number
  requests: number
  tokens: number
  spend: number
}

const sum = (rows: Row[], key: Exclude<keyof Row, 'name'>) => rows.reduce((n, r) => n + r[key], 0)

// Each provider that has a credential, with its models and the last 24 hours of traffic.
export function ProvidersTab() {
  const summary = useCatalogSummary()
  const usage = useProviderUsage24h()
  const used = new Map((usage.data?.rows ?? []).map((u) => [u.provider, u]))
  const rows: Row[] = (summary.data?.providers ?? [])
    .map((name) => ({
      name,
      models: summary.data?.provider_models[name] ?? 0,
      requests: used.get(name)?.requests ?? 0,
      tokens: used.get(name)?.tokens ?? 0,
      spend: used.get(name)?.spend_usd ?? 0,
    }))
    .sort((a, b) => b.spend - a.spend || b.requests - a.requests || a.name.localeCompare(b.name))

  // Without metrics a zero would be a lie, so the numbers show a dash.
  const measured = (text: string) => (usage.data ? text : '–')
  const tokens = (n: number) => measured(formatText(formatCompact(n)))
  const spend = (n: number) => measured(formatUSD(n).value)

  const columns: Column<Row>[] = [
    {
      key: 'name',
      label: 'Provider',
      width: 'w-[34%]',
      cell: (r) => (
        <span className="font-medium">
          <ProviderName provider={r.name} />
        </span>
      ),
      total: 'Total',
    },
    {
      key: 'models',
      label: 'Models',
      width: 'w-[14%]',
      align: 'right',
      priority: 2,
      cell: (r) => <span className="font-mono">{formatCount(r.models)}</span>,
      total: <span className="font-mono">{formatCount(sum(rows, 'models'))}</span>,
    },
    {
      key: 'requests',
      label: 'Requests',
      width: 'w-[16%]',
      align: 'right',
      cell: (r) => <span className="font-mono">{measured(formatCount(r.requests))}</span>,
      total: <span className="font-mono">{measured(formatCount(sum(rows, 'requests')))}</span>,
    },
    {
      key: 'tokens',
      label: 'Tokens',
      width: 'w-[16%]',
      align: 'right',
      priority: 2,
      cell: (r) => <span className="font-mono">{tokens(r.tokens)}</span>,
      total: <span className="font-mono">{tokens(sum(rows, 'tokens'))}</span>,
    },
    {
      key: 'spend',
      label: 'Spend',
      width: 'w-[16%]',
      align: 'right',
      cell: (r) => <span className="font-mono">{spend(r.spend)}</span>,
      total: <span className="font-mono">{spend(sum(rows, 'spend'))}</span>,
    },
  ]

  return (
    <ListCard>
      <DataTable
        label="Providers"
        columns={columns}
        rows={rows}
        rowKey={(r) => r.name}
        rowHref={(r) => `/models/api-keys/${encodeURIComponent(r.name)}`}
        rowLabel={(r) => `Open ${providerLabel(r.name)}`}
        height="md"
        chevron
        loading={summary.isPending}
        loadingRows={3}
        failure={summary}
        empty="No providers."
      />
    </ListCard>
  )
}
