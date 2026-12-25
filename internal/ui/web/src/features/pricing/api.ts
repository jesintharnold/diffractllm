import { keepPreviousData, useQueries, useQuery } from '@tanstack/react-query'
import { API } from '@/app/endpoints'
import { CATALOG_KEY, type CatalogModel } from '@/features/catalog/api'
import { apiDelete, apiGet, apiSend } from '@/lib/api'
import { useWrite } from '@/lib/use-write'

// Prices are per token, keyed by core.Pricing's json names; absent = not set.
export type PricingFields = Record<string, number | undefined>

export type Scope = 'global' | 'provider' | 'virtualkey'

export interface Override {
  id: string
  name: string
  model_name: string
  model_type: string
  pricing: PricingFields
  scope_type: Scope
  scope_virtual_key_id?: string
  scope_provider?: string
  created_at: string
  updated_at: string
}

export interface OverrideRequest {
  name: string
  model_name: string
  model_type: string
  pricing: PricingFields
  scope_type: Scope
  scope_virtual_key_id?: string
  scope_provider?: string
}

const OVERRIDES_KEY = ['pricing', 'overrides'] as const

export function useOverrides() {
  return useQuery({
    queryKey: OVERRIDES_KEY,
    queryFn: ({ signal }) => apiGet<Override[]>(API.admin.pricing.overrides, undefined, signal),
  })
}

export interface ModelOption {
  model_name: string
  model_type: string
}

// Priced models matching q (substring), limited to one provider when given. The catalog lists a
// model once per provider; each name and type is offered once.
export function useModelSearch(q: string, provider: string, enabled: boolean) {
  return useQuery({
    enabled,
    queryKey: [...CATALOG_KEY, 'search', q, provider],
    queryFn: ({ signal }) =>
      apiGet<{ models: CatalogModel[] }>(
        API.admin.catalog.models,
        { q, provider, pricing: 'priced', limit: 200 },
        signal,
      ),
    select: (d): ModelOption[] => {
      const seen = new Map<string, ModelOption>()
      for (const m of d.models) seen.set(`${m.model_name}\u0000${m.model_type}`, m)
      return [...seen.values()]
    },
    placeholderData: keepPreviousData,
  })
}

// The base prices of some models, one entry per provider that has the model, in the order asked. The
// server matches by substring, so only the exact name is kept.
export function useBasePrices(models: ModelOption[]) {
  return useQueries({
    queries: models.map(({ model_name, model_type }) => ({
      queryKey: [...CATALOG_KEY, 'base', model_name, model_type],
      queryFn: ({ signal }: { signal: AbortSignal }) =>
        apiGet<{ models: CatalogModel[] }>(
          API.admin.catalog.models,
          { q: model_name, type: model_type, limit: 100 },
          signal,
        ),
      select: (d: { models: CatalogModel[] }) =>
        d.models.filter((m) => m.model_name === model_name && m.pricing),
    })),
  })
}

export const useCreateOverride = () =>
  useWrite(
    (req: OverrideRequest) => apiSend<Override>('POST', API.admin.pricing.overrides, req),
    [OVERRIDES_KEY],
  )

// The server's update takes the prices only; name, model and scope are fixed once created.
export const useUpdateOverride = () =>
  useWrite(
    ({ id, pricing }: { id: string; pricing: PricingFields }) =>
      apiSend<Override>('PUT', API.admin.pricing.override(id), pricing),
    [OVERRIDES_KEY],
  )

export const useDeleteOverride = () =>
  useWrite((id: string) => apiDelete(API.admin.pricing.override(id)), [OVERRIDES_KEY])
