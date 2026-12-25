import type { ReactNode } from 'react'
import type { JobName } from '@/features/governance/api'
import { JOBS } from '@/features/governance/jobs'
import { RunJobButton } from '@/features/governance/run-job-button'
import type { SettingField } from '@/features/settings/fields'
import { SettingsPage, type SettingsGroup } from '@/features/settings/settings-page'
import { useGatewayStats } from '@/features/system/api'
import { DroppedFact, JobFact } from '@/features/system/job-fact'

// The ranges are those of settingsSpec in internal/governance/settings.go, which checks them again.
const interval = (key: string, label: string, name: string, detail: string): SettingField => ({
  key: `${key}_interval_seconds`,
  label,
  name,
  detail,
  kind: 'number',
  unit: 'seconds',
  short: 's',
  min: 1,
  max: 3600,
})

const COLUMNS: [SettingsGroup[], SettingsGroup[]] = [
  [
    {
      title: 'Virtual keys',
      fields: [
        interval(
          'vkey_sync',
          'Sync interval',
          'Virtual key sync interval',
          'Picks up keys changed in the database',
        ),
      ],
    },
    {
      title: 'Budgets',
      fields: [
        interval(
          'budget_sync',
          'Sync interval',
          'Budget sync interval',
          'Picks up budgets changed in the database',
        ),
        interval(
          'budget_flush',
          'Flush interval',
          'Budget flush interval',
          'Limits crash loss and how late budgets reset',
        ),
      ],
    },
  ],
  [
    {
      title: 'Usage records',
      fields: [
        interval(
          'usage_flush',
          'Flush interval',
          'Usage flush interval',
          'A crash loses the records not yet written',
        ),
        {
          key: 'usage_buffer_size',
          label: 'Buffer size',
          name: 'Usage buffer size',
          detail: 'When it is full, new records are dropped',
          kind: 'number',
          unit: 'records',
          min: 1000,
          max: 1_000_000,
        },
      ],
    },
    {
      title: 'Stored responses',
      fields: [
        {
          key: 'allow_unmanaged_response_ids',
          label: 'Accept response IDs from outside this gateway',
          detail:
            'For responses created directly at the provider. Leave off when virtual keys share a credential.',
          kind: 'switch',
        },
      ],
    },
  ],
]

const JOB_OF: Record<string, JobName> = {
  vkey_sync_interval_seconds: 'virtual_keys_sync',
  budget_sync_interval_seconds: 'budget_sync',
  budget_flush_interval_seconds: 'budget_flush_roll',
  usage_flush_interval_seconds: 'usage_flush',
}

// 07 · Governance settings: how often keys, budgets and usage move between memory and the database.
export default function GovernanceSettingsPage() {
  const stats = useGatewayStats()
  const find = (name: JobName) => stats.data?.governance?.find((j) => j.name === name)
  const facts: Record<string, ReactNode> = {
    usage_buffer_size: (
      <DroppedFact
        job={find('usage_flush')}
        dropped={(d) => d.records_dropped ?? 0}
        waiting="records_pending"
        loading={stats.isPending}
      />
    ),
  }
  const actions: Record<string, ReactNode> = {}
  for (const [key, name] of Object.entries(JOB_OF)) {
    facts[key] = <JobFact job={find(name)} did={JOBS[name].did} loading={stats.isPending} />
    actions[key] = <RunJobButton job={name} />
  }
  return (
    <SettingsPage
      title="Governance settings"
      subject="governance settings"
      subtitle="Changes apply after a gateway restart."
      scope="governance"
      columns={COLUMNS}
      facts={facts}
      actions={actions}
      resetText="Saved changes are removed and the values from server.yaml are used after the next restart."
    />
  )
}
