import type { SettingField } from '@/features/settings/fields'
import { SettingsPage, type SettingsGroup } from '@/features/settings/settings-page'
import { useGatewayStats } from '@/features/system/api'
import { DroppedFact, JobFact } from '@/features/system/job-fact'
import { formatCount } from '@/lib/format'

// The ranges are those of spec in internal/observability/settings.go, which checks them again.
const number = (
  key: string,
  label: string,
  detail: string,
  unit: string,
  min: number,
  max: number,
): SettingField => ({ key, label, detail, kind: 'number', unit, min, max })

const COLUMNS: [SettingsGroup[], SettingsGroup[]] = [
  [
    {
      title: 'Request log',
      fields: [
        {
          key: 'request_log_enabled',
          label: 'Record requests',
          detail: 'When off, the Requests page stays empty. Budgets still count.',
          kind: 'switch',
        },
        number(
          'events_retention_days',
          'Keep requests for',
          'Older requests are deleted once a day',
          'days',
          1,
          3650,
        ),
      ],
    },
    {
      title: 'Payloads',
      fields: [
        {
          key: 'payload_mode',
          label: 'Record bodies',
          detail: 'Full keeps every prompt, answer and tool call. They can contain customer data',
          kind: 'choice',
          options: [
            { value: 'none', label: 'None' },
            { value: 'errors_only', label: 'Errors only' },
            { value: 'full', label: 'Full' },
          ],
        },
        number(
          'payload_retention_days',
          'Keep bodies for',
          'Never longer than the request itself',
          'days',
          1,
          3650,
        ),
        number(
          'payload_max_kb',
          'Largest body',
          'Long texts in larger bodies are shortened',
          'KB',
          1,
          10_240,
        ),
      ],
    },
  ],
  [
    {
      title: 'Writing to disk',
      fields: [
        number(
          'flush_interval_seconds',
          'Flush interval',
          'A crash loses the requests not yet written',
          'seconds',
          1,
          3600,
        ),
        number(
          'buffer_capacity',
          'Buffer size',
          'Writes early at half full. When full, requests are not logged.',
          'requests',
          100,
          1_000_000,
        ),
      ],
    },
    {
      title: 'Gateway log',
      fields: [
        {
          key: 'log_level',
          label: 'Level',
          name: 'Log level',
          detail: 'Debug writes the most',
          kind: 'choice',
          options: [
            { value: 'debug', label: 'Debug' },
            { value: 'info', label: 'Info' },
            { value: 'warn', label: 'Warn' },
            { value: 'error', label: 'Error' },
          ],
        },
      ],
    },
  ],
]

// 09 · Observability settings: what is recorded of each request, for how long, and how it is written.
export default function ObservabilitySettingsPage() {
  const stats = useGatewayStats()
  const find = (name: string) => stats.data?.metrics?.find((j) => j.name === name)
  const loading = stats.isPending
  const pruned = (key: string) => (
    <JobFact
      daily
      job={find('events_prune')}
      did={(d) => `${formatCount(d[key] ?? 0)} deleted`}
      loading={loading}
    />
  )
  return (
    <SettingsPage
      title="Observability settings"
      subject="observability settings"
      subtitle="The log level applies at once. Other changes apply after a gateway restart."
      scope="observability"
      columns={COLUMNS}
      check={(v): Record<string, string> =>
        Number(v.payload_retention_days) > Number(v.events_retention_days)
          ? {
              payload_retention_days: `At most ${formatCount(Number(v.events_retention_days))}, like requests`,
            }
          : {}
      }
      facts={{
        events_retention_days: pruned('events_deleted'),
        payload_retention_days: pruned('payloads_deleted'),
        flush_interval_seconds: (
          <JobFact
            job={find('events_flush')}
            did={(d) => `${formatCount(d.written ?? 0)} requests written`}
            loading={loading}
          />
        ),
        buffer_capacity: (
          <DroppedFact
            job={find('events_flush')}
            dropped={(d) => (d.dropped ?? 0) + (d.lost ?? 0)}
            loading={loading}
          />
        ),
      }}
      resetText="Saved changes are removed and the values from server.yaml are used. The log level changes at once, the rest after the next restart."
    />
  )
}
