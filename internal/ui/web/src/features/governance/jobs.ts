import { ArrowDownToLine, RefreshCw } from 'lucide-react'
import type { JobName } from '@/features/governance/api'
import { formatCount } from '@/lib/format'

type Detail = Record<string, number>

const amount = (d: Detail, key: string, one: string) => {
  const n = d[key] ?? 0
  return `${formatCount(n)} ${one}${n === 1 ? '' : 's'}`
}

// The two kinds of button: read from the database, or write to it. `busy` shows while it runs.
export const ACTIONS = {
  sync: { label: 'Sync now', busy: 'Syncing…', icon: RefreshCw },
  flush: { label: 'Flush now', busy: 'Flushing…', icon: ArrowDownToLine },
} as const

// What a run did, for the line under its setting and for the toast.
export const JOBS: Record<
  JobName,
  { action: keyof typeof ACTIONS; done: string; failed: string; did: (d: Detail) => string }
> = {
  virtual_keys_sync: {
    action: 'sync',
    done: 'Virtual keys synced',
    failed: 'The virtual keys were not synced',
    did: (d) => `${amount(d, 'virtual_keys_loaded', 'key')} loaded`,
  },
  budget_sync: {
    action: 'sync',
    done: 'Budgets synced',
    failed: 'The budgets were not synced',
    did: (d) => `${amount(d, 'budgets_loaded', 'budget')} loaded`,
  },
  budget_flush_roll: {
    action: 'flush',
    done: 'Budgets flushed',
    failed: 'The budgets were not flushed',
    did: (d) =>
      `${amount(d, 'budgets_flushed', 'budget')} written${d.windows_rolled ? `, ${formatCount(d.windows_rolled)} reset` : ''}`,
  },
  usage_flush: {
    action: 'flush',
    done: 'Usage records flushed',
    failed: 'The usage records were not flushed',
    did: (d) => `${amount(d, 'records_written', 'record')} written`,
  },
}
