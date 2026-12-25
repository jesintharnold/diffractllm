import { useQuery } from '@tanstack/react-query'
import { API } from '@/app/endpoints'
import { ApiError, apiGet } from '@/lib/api'

// Gateway health for the sidebar footer (GET /ready).
export interface Readiness {
  status: 'ready' | 'not ready'
  checks?: Record<string, boolean>
}

// GET /v1/admin/stats: one entry per background job. Durations are Go nanoseconds.
export interface JobStats {
  name: string
  interval: number
  running: boolean
  last_run_at?: string
  last_success_at?: string
  last_duration: number
  last_error?: string
  consecutive_failures: number
  last_detail?: Record<string, number>
}

export interface GatewayStats {
  governance: JobStats[] | null
  metrics: JobStats[] | null // null while the request log is off
}

export const gatewayStats = {
  queryKey: ['gateway', 'stats'] as const,
  queryFn: ({ signal }: { signal: AbortSignal }) =>
    apiGet<GatewayStats>(API.admin.stats, undefined, signal),
}

export const useGatewayStats = () => useQuery({ ...gatewayStats, refetchInterval: 10_000 })

// /ready answers 503 with the same body when a check fails, so both are a valid answer.
async function fetchReadiness(signal: AbortSignal): Promise<Readiness> {
  try {
    return await apiGet<Readiness>(API.ready, undefined, signal)
  } catch (err) {
    if (err instanceof ApiError && err.status === 503) return err.body as Readiness
    throw err
  }
}

// Build facts (GET /v1/info). They never change while the binary runs, so fetch once.
export interface GatewayInfo {
  version: string
  license: 'free' | 'commercial'
}

export function useGatewayInfo() {
  return useQuery({
    queryKey: ['system', 'info'],
    queryFn: ({ signal }) => apiGet<GatewayInfo>(API.info, undefined, signal),
    staleTime: Infinity,
  })
}

export function useReadiness() {
  return useQuery({
    queryKey: ['system', 'ready'],
    queryFn: ({ signal }) => fetchReadiness(signal),
    refetchInterval: 15_000,
  })
}
