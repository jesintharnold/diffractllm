import { InlineAlert } from '@/components/inline-alert'
import { KpiStrip } from '@/components/kpi-strip'
import { useCatalogSettings, useCatalogSummary, useSpend24h } from '@/features/catalog/api'
import { useClock } from '@/lib/clock'
import { formatCount, formatUSD } from '@/lib/format'
import { providerLabel } from '@/lib/provider-colors'
import { ago, duration } from '@/lib/relative-time'

// The key numbers of the catalog, and why the last sync failed when it did.
export function CatalogStrip({ syncing }: { syncing: boolean }) {
  const summary = useCatalogSummary()
  const settings = useCatalogSettings()
  const spend = useSpend24h()
  const now = new Date(useClock(10_000))
  const s = summary.data
  const synced = s?.last_sync_at ? ago(s.last_sync_at, now) : 'Never'

  const next = () => {
    if (syncing) return 'Syncing now'
    if (!settings.data || !s) return undefined
    if (!settings.data.auto_sync) return 'Auto sync is off'
    if (!s.last_run_at) return 'Not run yet'
    const due = Date.parse(s.last_run_at) + settings.data.interval_seconds * 1000
    const wait = (due - now.getTime()) / 1000
    return `Next ${s.last_error ? 'try ' : ''}${wait > 0 ? `in ${duration(wait)}` : 'soon'}`
  }

  return (
    <>
      {s?.last_error && (
        <InlineAlert tone="warn" title="The last sync failed">
          {s.last_error}. {s.last_sync_at && `Models and prices from ${synced} are still in use.`}
        </InlineAlert>
      )}
      {summary.isError && !s && (
        <InlineAlert
          tone="bad"
          title="The catalog did not load"
          retrying={summary.isFetching}
          onRetry={() => void summary.refetch()}
        >
          {summary.error.message}
        </InlineAlert>
      )}
      <KpiStrip
        label="Catalog summary"
        loading={summary.isPending}
        items={[
          {
            label: 'Providers',
            value: s && formatCount(s.providers.length),
            detail: s?.providers.map(providerLabel).join(', '),
          },
          {
            label: 'Models',
            value: s && formatCount(s.models),
            detail: s && `${formatCount(s.priced)} with a price`,
          },
          {
            label: 'Without a price',
            value: s && formatCount(s.unpriced),
            warn: s?.unpriced ? 'Needs attention' : undefined,
            detail:
              s?.unpriced && settings.data
                ? settings.data.missing_price === 'reject'
                  ? 'Requests are rejected'
                  : 'Charged as $0.00'
                : undefined,
          },
          {
            label: 'Spend',
            value: spend.data && formatUSD(spend.data.spend_usd).value,
            detail: spend.isError ? 'Metrics are not available' : 'Last 24 hrs',
          },
          { label: 'Last sync', value: s && synced, detail: next() },
        ]}
      />
    </>
  )
}
