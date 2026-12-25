import { Check, CircleAlert } from 'lucide-react'
import { Card, CardHeader } from '@/components/card'
import { DetailsList } from '@/components/details-list'
import { SettingsPage, type SettingsGroup } from '@/features/settings/settings-page'
import { useGatewayInfo, useReadiness } from '@/features/system/api'

// The ranges are those of internal/engine/affinity, which checks them again.
const COLUMNS: [SettingsGroup[], SettingsGroup[]] = [
  [
    {
      title: 'Session affinity',
      fields: [
        {
          key: 'session_affinity',
          label: 'Keep sessions on one credential',
          detail:
            "Reuses the provider's prompt cache. A session moves only if its credential fails.",
          kind: 'switch',
        },
        {
          key: 'session_affinity_ttl_seconds',
          label: 'Forget a session after',
          detail: 'Counted from its last request',
          kind: 'number',
          unit: 'seconds',
          short: 's',
          min: 60,
          max: 86_400,
        },
      ],
    },
  ],
  [],
]

const CHECKS = [
  { key: 'listening', label: 'Listening', good: 'Yes', bad: 'No' },
  { key: 'catalog', label: 'Model catalog', good: 'Loaded', bad: 'Not loaded' },
  { key: 'adapters', label: 'Provider adapters', good: 'Registered', bad: 'None' },
  { key: 'governance', label: 'Governance', good: 'Loaded', bad: 'Not loaded' },
  { key: 'hooks', label: 'Request checks', good: 'Registered', bad: 'None' },
]

function StatusCard() {
  const ready = useReadiness()
  const checks = ready.data?.checks
  const text = ready.isError
    ? 'No answer'
    : ready.data && (ready.data.status === 'ready' ? 'Ready' : 'Not ready')
  return (
    <Card>
      <CardHeader title="Status" className="border-b px-4 py-[7px]">
        <span
          role="status"
          className={
            text === 'Ready' ? 'text-xs text-muted-foreground' : 'text-xs text-status-5xx-text'
          }
        >
          {text}
        </span>
      </CardHeader>
      <div className="px-4 py-3.5">
        <DetailsList
          loading={ready.isPending}
          items={CHECKS.map(({ key, label, good, bad }) => {
            const ok = checks?.[key]
            return {
              label,
              value:
                ok === undefined ? (
                  '–'
                ) : ok ? (
                  <span className="flex items-center gap-1.5">
                    <Check className="size-3.5 text-status-2xx-text" aria-hidden />
                    {good}
                  </span>
                ) : (
                  <span className="flex items-center gap-1.5 text-status-5xx-text">
                    <CircleAlert className="size-3.5" aria-hidden />
                    {bad}
                  </span>
                ),
            }
          })}
        />
      </div>
    </Card>
  )
}

function BuildCard() {
  const info = useGatewayInfo()
  return (
    <Card>
      <CardHeader title="Build" className="border-b px-4 py-[7px]" />
      <div className="px-4 py-3.5">
        <DetailsList
          loading={info.isPending}
          items={[
            {
              label: 'Version',
              value: <span className="font-mono text-xs">{info.data?.version ?? '–'}</span>,
            },
            {
              label: 'License',
              value: info.data ? (info.data.license === 'free' ? 'Free' : 'Commercial') : '–',
            },
          ]}
        />
      </div>
    </Card>
  )
}

// 10 · Gateway settings: session affinity, and how the running gateway is doing.
export default function GatewaySettingsPage() {
  return (
    <SettingsPage
      title="Gateway settings"
      subject="session affinity"
      subtitle="Session affinity applies at once. The other values are read-only."
      scope="affinity"
      columns={COLUMNS}
      resetText="The saved setting is removed and the default is used at once."
      extra={[
        null,
        <div key="facts" className="flex flex-col gap-4">
          <StatusCard />
          <BuildCard />
        </div>,
      ]}
    />
  )
}
