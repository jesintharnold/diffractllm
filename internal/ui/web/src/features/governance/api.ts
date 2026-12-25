import { useMutation, useQueryClient } from '@tanstack/react-query'
import { API } from '@/app/endpoints'
import { gatewayStats, type GatewayStats, type JobStats } from '@/features/system/api'
import { apiSend } from '@/lib/api'
import { runAndWatch } from '@/lib/run-and-watch'

// The governance worker jobs (internal/governance/governance.go).
export type JobName = 'virtual_keys_sync' | 'budget_sync' | 'budget_flush_roll' | 'usage_flush'

const WATCH_EVERY_MS = 300 // the jobs finish in milliseconds
const GIVE_UP_MS = 30_000

// Run one job now: queue it, then watch the stats until that run has finished. A run that
// recorded an error rejects, so the caller can report it.
export function useRunJob(job: JobName) {
  const queryClient = useQueryClient()
  const find = (stats: GatewayStats) => stats.governance?.find((j) => j.name === job)

  return useMutation({
    mutationFn: async (): Promise<JobStats> => {
      const done = await runAndWatch({
        trigger: () => apiSend<{ status: string }>('POST', API.admin.governance.runJob(job)),
        read: () => queryClient.query({ ...gatewayStats, staleTime: 0 }),
        probe: (stats) => ({
          running: find(stats)?.running ?? false,
          lastRunAt: find(stats)?.last_run_at,
        }),
        everyMs: WATCH_EVERY_MS,
        giveUpMs: GIVE_UP_MS,
      })
      const stats = done && find(done)
      if (!stats) throw new Error('no result after 30 seconds')
      if (stats.last_error) throw new Error(stats.last_error)
      return stats
    },
  })
}
