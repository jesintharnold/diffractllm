import { useCallback } from 'react'
import { Tag } from 'lucide-react'
import { Link } from 'react-router'
import { CardHeader, ListCard } from '@/components/card'
import { DataTable, type Column } from '@/components/data-table'
import { EmptyState } from '@/components/empty-state'
import { FilterChip } from '@/components/filter-chip'
import { Pager } from '@/components/pager'
import { SearchInput } from '@/components/search-input'
import { Button } from '@/components/ui/button'
import type { CatalogModel } from '@/features/catalog/api'
import { useKeyList } from '@/features/keys/api'
import { useBasePrices, useOverrides, type Override } from '@/features/pricing/api'
import { changeText, rateFields, rateText } from '@/features/pricing/fields'
import { AppliesTo } from '@/features/pricing/scope-tag'
import { pageOf, useUrlState } from '@/lib/use-url-state'

const PAGE = 10

const SCOPES = [
  { value: 'virtualkey', label: 'Virtual key' },
  { value: 'provider', label: 'Provider' },
  { value: 'global', label: 'All requests' },
]

// The base price that a custom price stands next to: the one of its provider, or of the first
// provider that has the model.
const baseOf = (price: Override, bases: CatalogModel[] = []) =>
  rateFields(
    bases.find((m) => price.scope_type !== 'provider' || m.provider === price.scope_provider)
      ?.pricing,
  )

// "$2.50 $2.00": the base price struck out, then the custom one.
function Rate({ field, price, base }: { field: string; price: Override; base?: number }) {
  const custom = price.pricing[field]
  if (custom === undefined) {
    return (
      <span className="text-muted-foreground">
        {base === undefined ? (
          '–'
        ) : (
          <span className="font-mono text-xs">{rateText(field, base)}</span>
        )}
      </span>
    )
  }
  return (
    <span className="font-mono text-xs">
      {base !== undefined && base !== custom && (
        <s className="mr-2 text-muted-foreground">
          <span className="sr-only">Base price </span>
          {rateText(field, base)}
        </s>
      )}
      <span className="font-semibold">{rateText(field, custom)}</span>
    </span>
  )
}

// Every custom price. A row opens it in the panel.
export function PricesTable({ onOpen }: { onOpen: (price: Override) => void }) {
  const prices = useOverrides()
  const keys = useKeyList().data?.virtual_keys
  const { get, set } = useUrlState()
  const q = get('q')
  const scope = get('scope')

  const nameOf = (id?: string) => keys?.find((k) => k.id === id)?.client_id
  const matches = (prices.data ?? []).filter(
    (p) =>
      (!scope || p.scope_type === scope) &&
      [p.name, p.model_name, nameOf(p.scope_virtual_key_id) ?? ''].some((text) =>
        text.toLowerCase().includes(q.toLowerCase()),
      ),
  )
  const pages = Math.max(1, Math.ceil(matches.length / PAGE))
  const page = Math.min(pageOf(get('page')), pages)
  const rows = matches.slice((page - 1) * PAGE, page * PAGE)

  // Only the models on this page are looked up, each once.
  const models = [...new Map(rows.map((p) => [`${p.model_name}/${p.model_type}`, p])).entries()]
  const lookups = useBasePrices(models.map(([, p]) => p))
  const bases = new Map(models.map(([key], i) => [key, lookups[i]?.data]))
  const base = (p: Override) => baseOf(p, bases.get(`${p.model_name}/${p.model_type}`))

  const change = (p: Override) => {
    const of = base(p)
    const texts = new Set(
      Object.entries(rateFields(p.pricing)).map(([key, custom]) => changeText(of[key], custom)),
    )
    return texts.size > 1 ? 'Varies' : ([...texts][0] ?? '–')
  }

  const search = useCallback(
    (next: string) => {
      set({ q: next, page: '' })
    },
    [set],
  )

  const rate = (field: string, label: string): Column<Override> => ({
    key: field,
    label,
    width: 'w-[140px]',
    align: 'right',
    priority: 2,
    cell: (p) => <Rate field={field} price={p} base={base(p)[field]} />,
  })
  const columns: Column<Override>[] = [
    {
      key: 'name',
      label: 'Name',
      width: 'w-auto',
      cell: (p) => <span className="font-medium">{p.name}</span>,
    },
    {
      key: 'scope',
      label: 'Applies to',
      width: 'w-[25%]',
      priority: 2,
      cell: (p) => <AppliesTo price={p} keyName={nameOf(p.scope_virtual_key_id)} />,
    },
    { key: 'model', label: 'Model', width: 'w-[20%]', priority: 3, cell: (p) => p.model_name },
    rate('input_cost_per_token', 'Input'),
    rate('output_cost_per_token', 'Output'),
    {
      key: 'change',
      label: 'Change',
      width: 'w-[84px]',
      align: 'right',
      cell: (p) => <span className="font-mono text-xs">{change(p)}</span>,
    },
  ]

  if (prices.data?.length === 0) {
    return (
      <ListCard>
        <EmptyState
          icon={Tag}
          title="Every model uses its base price"
          action={
            <Button variant="outline" asChild>
              <Link to="/models/catalog?tab=models">View base prices</Link>
            </Button>
          }
        >
          Add a custom price to give one customer a discount, or to match a contract with a
          provider.
        </EmptyState>
      </ListCard>
    )
  }

  return (
    <>
      <div className="flex flex-wrap items-center gap-2.5">
        <SearchInput
          label="Search by name, key or model"
          value={q}
          onChange={search}
          className="min-w-60 flex-1"
        />
        <FilterChip
          label="Applies to"
          value={scope}
          options={SCOPES}
          onChange={(next) => {
            set({ scope: next, page: '' })
          }}
        />
      </div>
      <ListCard>
        <CardHeader
          title="Custom prices"
          note="USD per 1M tokens, next to the base price"
          className="border-b px-[18px] py-2.5"
        />
        <DataTable
          label="Custom prices"
          columns={columns}
          rows={rows}
          rowKey={(p) => p.id}
          rowLabel={(p) => `Edit ${p.name}`}
          onRow={onOpen}
          height="md"
          chevron
          loading={prices.isPending}
          loadingRows={5}
          failure={prices}
          empty={
            <EmptyState
              title="No custom prices match"
              action={
                <Button
                  variant="outline"
                  onClick={() => {
                    set({ q: '', scope: '', page: '' })
                  }}
                >
                  Clear filters
                </Button>
              }
            >
              Try another name or remove the filter.
            </EmptyState>
          }
        />
        {matches.length > 0 && (
          <Pager
            page={page}
            size={PAGE}
            total={matches.length}
            noun={matches.length === 1 ? 'custom price' : 'custom prices'}
            onPage={(next) => {
              set({ page: next === 1 ? '' : String(next) })
            }}
          />
        )}
      </ListCard>
      <p className="text-xs text-muted-foreground">
        If several match, the first one applies: Virtual key › Provider › All requests › Base price
      </p>
    </>
  )
}
