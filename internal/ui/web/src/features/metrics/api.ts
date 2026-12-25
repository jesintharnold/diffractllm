import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { API } from '@/app/endpoints'
import { apiGet } from '@/lib/api'
import { MAX_RANGE_MS, windowParams, type RangeWindow } from '@/lib/time-range'

// GET /v1/admin/metrics/stats. Money arrives in USD, latency in ms (log-engine.md §3).
export interface OverviewTiles {
  requests: number
  errors: number
  client_errors: number // failed with a 4xx status
  server_errors: number // every other failure
  cancelled: number
  error_rate: number
  p95_latency_ms: number
  p99_latency_ms: number
  total_tokens: number
  spend_usd: number
}

// Every metrics query is keyed on the page's shared window, so tiles and charts agree.
// keepPreviousData holds the old numbers on screen while a new range loads.
export function useOverviewStats(window: RangeWindow) {
  const params = windowParams(window)
  return useQuery({
    queryKey: ['metrics', 'stats', params.from, params.to],
    queryFn: ({ signal }) => apiGet<OverviewTiles>(API.admin.metrics.stats, params, signal),
    placeholderData: keepPreviousData,
  })
}

// Has the gateway served anything in the whole retained window (90 days)? False only on a
// fresh install, where empty charts are noise. Cached for 5 minutes; independent of the picker.
export const HAS_TRAFFIC_KEY = ['metrics', 'has-traffic'] as const

export function useHasTraffic() {
  return useQuery({
    queryKey: HAS_TRAFFIC_KEY,
    queryFn: async ({ signal }) => {
      const to = new Date()
      const params = windowParams({ from: new Date(to.getTime() - MAX_RANGE_MS), to })
      const tiles = await apiGet<OverviewTiles>(API.admin.metrics.stats, params, signal)
      return tiles.requests > 0
    },
    staleTime: 5 * 60_000,
  })
}

// What session affinity did for a request. The server writes these words, see reqctx/affinity.go.
export type Affinity = 'none' | 'new' | 'hit' | 'rebound' | 'pinned' | 'skipped'

// GET /v1/admin/metrics/requests: one row per request, newest first. `provider` is empty for
// requests rejected before routing; `result` tells a cancelled request (client_abort) from a 200.
export interface RequestLogRow {
  id: string
  request_id?: string
  started_at: string
  request_kind: string
  provider: string
  model: string
  latency_ms: number
  input_tokens: number
  output_tokens: number
  cost_usd: number
  http_status: number
  result: string
  client_id: string
  cached_input_tokens: number
  credential?: string
  pod?: string
  session_id?: string
  affinity?: Affinity
  affinity_reason?: string
}

// GET /v1/admin/metrics/requests/summary. The server picks the bucket from the range
// (Bifrost's table) and aligns bars to clock boundaries; empty buckets come back as zeros.
interface Outcomes {
  success: number
  errors: number
  cancelled: number
}

export interface RequestSummary {
  from: string
  to: string
  bucket_seconds: number
  points: {
    t: string
    errors: number
    cancelled: number
    statuses: { status: number; count: number }[] // without the cancelled requests
    providers: ({ provider: string } & Outcomes)[]
    models: ({ model: string } & Outcomes)[]
  }[]
}

// `bucket` (seconds) picks the bar size when zoomed in; `zone` makes bars start on the viewer's
// hours and midnights. Without them the server picks from the range and cuts on UTC.
export function useRequestSummary(
  window: RangeWindow,
  view: { bucket?: number; zone?: string } = {},
) {
  const params = { ...windowParams(window), bucket: view.bucket, tz: view.zone }
  return useQuery({
    queryKey: [
      'metrics',
      'summary',
      params.from,
      params.to,
      params.bucket ?? 'auto',
      params.tz ?? 'utc',
    ],
    queryFn: ({ signal }) =>
      apiGet<RequestSummary>(API.admin.metrics.requestSummary, params, signal),
    placeholderData: keepPreviousData,
  })
}
