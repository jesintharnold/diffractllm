import { useCallback } from 'react'
import { ListCard } from '@/components/card'
import { DataTable, type Column } from '@/components/data-table'
import { EmptyState } from '@/components/empty-state'
import { FilterChip } from '@/components/filter-chip'
import { KindTag } from '@/components/kind-tag'
import { Pager } from '@/components/pager'
import { ProviderName } from '@/components/provider-name'
import { SearchInput } from '@/components/search-input'
import { Button } from '@/components/ui/button'
import {
  MODELS_PAGE,
  pricingOf,
  useCatalogModels,
  useCatalogSummary,
  type CatalogModel,
  type CatalogPricing,
  type TokenPricing,
} from '@/features/catalog/api'
import { formatCompact, formatPrice, formatText } from '@/lib/format'
import { providerLabel } from '@/lib/provider-colors'
import { pageOf, useUrlState } from '@/lib/use-url-state'

// Every type the catalog stores (core ModelType), so a filter can find any model it lists.
const TYPES = [
  'chat',
  'completion',
  'responses',
  'embedding',
  'image_generation',
  'image_edit',
  'audio_transcription',
  'audio_speech',
  'moderation',
  'rerank',
  'search',
  'video_generation',
  'realtime',
  'ocr',
  'vector_store',
  '3d',
  'decisions',
  'evaluation',
  'guardrail',
  'extraction',
].map((value) => {
  const text = value.replaceAll('_', ' ')
  return { value, label: text.charAt(0).toUpperCase() + text.slice(1) }
})

const PRICES = [
  { value: 'priced', label: 'Set' },
  { value: 'unpriced', label: 'Missing' },
]

// A model priced only by token-count tiers (no flat rate) shows its first tier, the rate a normal
// request pays.
const rateOf = (p: CatalogPricing | undefined, key: keyof TokenPricing) =>
  p?.[key] ?? p?.tiered_pricing?.[0]?.[key]

const rate = (key: keyof TokenPricing, label: string, priority: 2 | 3): Column<CatalogModel> => ({
  key,
  label,
  width: 'w-[104px]',
  align: 'right',
  priority,
  cell: (m) => {
    const perToken = rateOf(m.pricing, key)
    return perToken === undefined ? (
      <span className="text-muted-foreground">–</span>
    ) : (
      <span className="font-mono text-xs">{formatPrice(perToken * 1e6)}</span>
    )
  },
})

const BASE: Column<CatalogModel>[] = [
  {
    key: 'model',
    label: 'Model',
    width: 'w-auto',
    cell: (m) => (
      <span className="font-medium" title={m.model_name}>
        {m.model_name}
      </span>
    ),
  },
  {
    key: 'provider',
    label: 'Provider',
    width: 'w-[124px]',
    cell: (m) => <ProviderName provider={m.provider} />,
  },
  {
    key: 'type',
    label: 'Type',
    width: 'w-[140px]',
    priority: 3,
    cell: (m) => <KindTag kind={m.model_type} />,
  },
  {
    key: 'context',
    label: 'Context',
    width: 'w-[84px]',
    align: 'right',
    priority: 3,
    cell: (m) => (
      <span className="font-mono text-xs">
        {m.limits.context_window ? formatText(formatCompact(m.limits.context_window)) : '–'}
      </span>
    ),
  },
]

const PRICED = [
  ...BASE,
  rate('input_cost_per_token', 'Input', 2),
  rate('output_cost_per_token', 'Output', 2),
  rate('cache_read_input_token_cost', 'Cache read', 3),
  rate('cache_creation_input_token_cost', 'Cache write', 3),
]

const UNPRICED: Column<CatalogModel>[] = [
  ...BASE,
  {
    key: 'price',
    label: 'Price',
    width: 'w-[104px]',
    align: 'right',
    cell: () => <span className="text-status-4xx-text">No price</span>,
  },
]

// Every model of the configured providers. The server searches and filters, so the result covers all
// pages; the filters are in the address.
export function ModelsTab() {
  const summary = useCatalogSummary()
  const { get, set } = useUrlState()
  const filters = {
    q: get('q'),
    provider: get('provider'),
    type: get('type'),
    pricing: pricingOf(get('price')),
  }
  const page = pageOf(get('page'))
  const models = useCatalogModels(filters, page)
  const total = models.data?.total ?? 0
  const filtered = Object.values(filters).some(Boolean)

  // Each change of a filter starts from the first page.
  const filter = (key: string) => (value: string) => {
    set({ [key]: value, page: '' })
  }
  const search = useCallback(
    (q: string) => {
      set({ q, page: '' })
    },
    [set],
  )

  return (
    <div className="flex flex-col gap-3">
      <div className="flex flex-wrap items-center gap-2.5">
        <SearchInput
          label="Search models"
          value={filters.q}
          onChange={search}
          className="min-w-60 flex-1"
        />
        <FilterChip
          label="Provider"
          value={filters.provider}
          options={(summary.data?.providers ?? []).map((p) => ({
            value: p,
            label: providerLabel(p),
          }))}
          onChange={filter('provider')}
        />
        <FilterChip label="Type" value={filters.type} options={TYPES} onChange={filter('type')} />
        <FilterChip
          label="Price"
          value={filters.pricing}
          options={PRICES}
          onChange={filter('price')}
        />
      </div>
      <ListCard>
        <DataTable
          label="Models"
          columns={filters.pricing === 'unpriced' ? UNPRICED : PRICED}
          rows={models.data?.models ?? []}
          rowKey={(m) => `${m.provider}/${m.model_name}/${m.model_type}`}
          loading={models.isPending}
          loadingRows={MODELS_PAGE}
          stale={models.isPlaceholderData}
          failure={models}
          empty={
            <EmptyState
              title="No models match"
              action={
                filtered && (
                  <Button
                    variant="outline"
                    onClick={() => {
                      set({ q: '', provider: '', type: '', price: '', page: '' })
                    }}
                  >
                    Clear filters
                  </Button>
                )
              }
            >
              Try another name or remove a filter.
            </EmptyState>
          }
        />
        {total > 0 && (
          <Pager
            page={page}
            size={MODELS_PAGE}
            total={total}
            noun={filters.pricing === 'unpriced' ? 'models without a price' : 'models'}
            onPage={(next) => {
              set({ page: next === 1 ? '' : String(next) })
            }}
          />
        )}
      </ListCard>
    </div>
  )
}
