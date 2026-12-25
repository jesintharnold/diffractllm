import { Plus, Trash2 } from 'lucide-react'
import { useState } from 'react'
import { ConfirmDialog } from '@/components/confirm-dialog'
import { InlineAlert } from '@/components/inline-alert'
import { LineTabs, TabPanel } from '@/components/line-tabs'
import { ProviderLogo } from '@/components/provider-logo'
import { Segmented } from '@/components/segmented'
import { PanelForm, PanelGroup, SidePanel } from '@/components/side-panel'
import { SwitchRow } from '@/components/switch-row'
import { useUnsavedChanges } from '@/components/unsaved-changes'
import { Button } from '@/components/ui/button'
import { Field } from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { Skeleton } from '@/components/ui/skeleton'
import {
  useProviderSettings,
  useSaveProviderSettings,
  type NetworkConfig,
  type ProviderSettings,
  type ProxyType,
} from '@/features/providers/api'
import { formatCount } from '@/lib/format'
import { providerLabel } from '@/lib/provider-colors'
import { useSave } from '@/lib/use-save'

const TABS = [
  { value: 'network', label: 'Network' },
  { value: 'retries', label: 'Retries' },
  { value: 'proxy', label: 'Proxy' },
  { value: 'headers', label: 'Headers' },
] as const
type Tab = (typeof TABS)[number]['value']

// The number fields: how each reads, and how many stored units (nanoseconds, bytes) one shown unit is.
const NUMBERS = {
  request_timeout: { label: 'Request timeout', unit: 'sec', scale: 1e9, tab: 'network' },
  stream_idle_timeout: {
    label: 'Stop a stream after no data for',
    unit: 'sec',
    scale: 1e9,
    tab: 'network',
  },
  max_conns_per_host: { label: 'Connections per host', unit: '', scale: 1, tab: 'network' },
  max_response_bytes: { label: 'Largest response', unit: 'MB', scale: 1 << 20, tab: 'network' },
  max_retries: { label: 'Retries', unit: '', scale: 1, tab: 'retries' },
  retry_backoff: { label: 'Wait before a retry', unit: 'ms', scale: 1e6, tab: 'retries' },
} as const
type NumberKey = keyof typeof NUMBERS
const NUMBER_KEYS = Object.keys(NUMBERS) as NumberKey[]

const PROXIES = [
  { value: 'none', label: 'None' },
  { value: 'http', label: 'HTTP' },
  { value: 'socks5', label: 'SOCKS5' },
  { value: 'environment', label: 'Environment' },
] as const

const FLAGS = ['allow_private_network', 'insecure_skip_verify', 'retry_ambiguous_status'] as const

interface Form {
  numbers: Record<NumberKey, string> // '' uses the default of the gateway
  flags: Record<(typeof FLAGS)[number], boolean>
  proxy: { type: ProxyType | 'none'; url: string; username: string; password: string }
  headers: { key: string; value: string }[]
}

const toForm = ({ overrides: o, proxy_config: p }: ProviderSettings): Form => ({
  numbers: Object.fromEntries(
    NUMBER_KEYS.map((k) => {
      const stored = o[k]
      return [k, stored === undefined ? '' : String(stored / NUMBERS[k].scale)]
    }),
  ) as Form['numbers'],
  flags: Object.fromEntries(FLAGS.map((k) => [k, o[k] ?? false])) as Form['flags'],
  proxy: {
    type: p?.type ?? 'none',
    url: p?.url ?? '',
    username: p?.username ?? '',
    password: p?.password ?? '',
  },
  headers: Object.entries(o.headers ?? {}).map(([key, value]) => ({ key, value })),
})

const badNumber = (key: NumberKey, text: string) => {
  if (!text.trim()) return undefined
  const n = Number(text)
  // Zero retries is a choice; zero for a limit or a time would only mean the default.
  if (key === 'max_retries' ? !(n >= 0) : !(n > 0)) {
    return `Enter ${key === 'max_retries' ? '0 or more' : 'more than 0'}, or leave it empty`
  }
  return NUMBERS[key].unit === '' && !Number.isInteger(n) ? 'Enter a whole number' : undefined
}

const byHand = (type: Form['proxy']['type']) => type === 'http' || type === 'socks5'

function toBody({ numbers, flags, proxy, headers }: Form) {
  const named = headers.filter((h) => h.key.trim())
  const network_config: NetworkConfig = {
    ...Object.fromEntries(
      NUMBER_KEYS.filter((k) => numbers[k].trim()).map((k) => [
        k,
        Math.round(Number(numbers[k]) * NUMBERS[k].scale),
      ]),
    ),
    ...Object.fromEntries(FLAGS.filter((k) => flags[k]).map((k) => [k, true])),
    ...(named.length > 0 && {
      headers: Object.fromEntries(named.map((h) => [h.key.trim(), h.value])),
    }),
  }
  if (proxy.type === 'none') return { network_config }
  return {
    network_config,
    proxy_config: {
      type: proxy.type,
      ...(byHand(proxy.type) && { url: proxy.url.trim() }),
      ...(byHand(proxy.type) && proxy.username && { username: proxy.username }),
      ...(byHand(proxy.type) && proxy.password && { password: proxy.password }),
    },
  }
}

function SettingsForm({
  provider,
  initial,
  onSaved,
}: {
  provider: string
  initial: ProviderSettings
  onSaved: () => void
}) {
  const write = useSaveProviderSettings()
  const { save, pending, error } = useSave()
  const [form, setForm] = useState(() => toForm(initial))
  const [tab, setTab] = useState<Tab>('network')
  const [asking, setAsking] = useState(false)
  const changed = useUnsavedChanges(form)
  const set = (patch: Partial<Form>) => {
    setForm({ ...form, ...patch })
  }

  const wrongNumber = NUMBER_KEYS.find((k) => badNumber(k, form.numbers[k]))
  const wrongProxy =
    byHand(form.proxy.type) && !/^(https?|socks5):\/\/\S+$/.test(form.proxy.url.trim())
  const body = toBody(form)
  const unsafe = form.flags.allow_private_network || form.flags.insecure_skip_verify

  const send = () =>
    void save(
      () => write.mutateAsync({ provider, body: { ...body, confirm_unsafe: unsafe } }),
      `${providerLabel(provider)} settings saved`,
      onSaved,
    )

  const number = (key: NumberKey) => {
    const { label, unit, scale } = NUMBERS[key]
    const used = initial.network_config[key]
    return (
      <Field label={label} error={badNumber(key, form.numbers[key])}>
        <Input
          inputMode="decimal"
          unit={unit}
          value={form.numbers[key]}
          placeholder={
            used === undefined || initial.overrides[key] !== undefined
              ? 'Default'
              : `Default, ${formatCount(used / scale)}`
          }
          onChange={(e) => {
            set({ numbers: { ...form.numbers, [key]: e.target.value } })
          }}
        />
      </Field>
    )
  }
  const flag = (key: (typeof FLAGS)[number], title: string, detail: string) => (
    <SwitchRow
      title={title}
      detail={detail}
      checked={form.flags[key]}
      onChange={(on) => {
        set({ flags: { ...form.flags, [key]: on } })
      }}
    />
  )
  const proxy = (key: 'url' | 'username' | 'password', label: string, placeholder?: string) => (
    <Field
      label={label}
      error={
        key === 'url' && wrongProxy && form.proxy.url
          ? 'Enter a full URL, http://proxy:3128'
          : undefined
      }
    >
      <Input
        type={key === 'password' ? 'password' : 'text'}
        autoComplete={key === 'password' ? 'new-password' : 'off'}
        value={form.proxy[key]}
        placeholder={placeholder}
        onChange={(e) => {
          set({ proxy: { ...form.proxy, [key]: e.target.value } })
        }}
      />
    </Field>
  )
  const header = (i: number, key: 'key' | 'value', label: string) => (
    <Input
      value={form.headers[i]?.[key] ?? ''}
      placeholder={label}
      aria-label={`${label}, row ${String(i + 1)}`}
      onChange={(e) => {
        set({
          headers: form.headers.map((h, j) => (j === i ? { ...h, [key]: e.target.value } : h)),
        })
      }}
    />
  )

  return (
    <LineTabs
      label="Settings"
      value={tab}
      onChange={setTab}
      tabs={TABS}
      className="min-h-0 flex-1 gap-0"
      listClassName="px-2"
    >
      <PanelForm
        submit="Save"
        pending={pending}
        disabled={!changed}
        error={error}
        onSubmit={() => {
          if (wrongNumber) setTab(NUMBERS[wrongNumber].tab)
          else if (wrongProxy) setTab('proxy')
          else if (unsafe) setAsking(true)
          else send()
        }}
      >
        <TabPanel value="network" className="flex flex-col gap-5">
          <div className="grid items-start gap-3 sm:grid-cols-2">
            {number('request_timeout')}
            {number('stream_idle_timeout')}
            {number('max_conns_per_host')}
            {number('max_response_bytes')}
          </div>
          <PanelGroup title="Security">
            {flag(
              'allow_private_network',
              'Allow private network addresses',
              'For a provider that runs in your own network',
            )}
            {flag(
              'insecure_skip_verify',
              'Skip certificate checks',
              'Anyone on the network path can read the traffic. Only for tests.',
            )}
          </PanelGroup>
        </TabPanel>
        <TabPanel value="retries" className="flex flex-col gap-5">
          <div className="grid items-start gap-3 sm:grid-cols-2">
            {number('max_retries')}
            {number('retry_backoff')}
          </div>
          {flag(
            'retry_ambiguous_status',
            'Retry when the result is not clear',
            'The provider may have done the work already, so a request can be billed twice.',
          )}
        </TabPanel>
        <TabPanel value="proxy" className="flex flex-col gap-5">
          <Field
            label="Proxy"
            hint={
              form.proxy.type === 'environment'
                ? 'Uses HTTP_PROXY, HTTPS_PROXY and NO_PROXY of the gateway'
                : undefined
            }
          >
            <Segmented
              fill
              label="Proxy"
              value={form.proxy.type}
              options={PROXIES}
              onChange={(type) => {
                set({ proxy: { ...form.proxy, type } })
              }}
            />
          </Field>
          {byHand(form.proxy.type) && (
            <>
              {proxy(
                'url',
                'Address',
                form.proxy.type === 'http' ? 'http://proxy:3128' : 'socks5://proxy:1080',
              )}
              <div className="grid gap-3 sm:grid-cols-2">
                {proxy('username', 'User name')}
                {proxy('password', 'Password')}
              </div>
            </>
          )}
        </TabPanel>
        <TabPanel value="headers" className="flex flex-col gap-3">
          <p className="text-xs text-muted-foreground">
            Sent with every request to {providerLabel(provider)}.
          </p>
          {form.headers.map((_, i) => (
            <div key={i} className="grid grid-cols-[2fr_3fr_34px] items-center gap-2">
              {header(i, 'key', 'Name')}
              {header(i, 'value', 'Value')}
              <Button
                type="button"
                variant="ghost"
                size="icon"
                aria-label={`Remove header, row ${String(i + 1)}`}
                onClick={() => {
                  set({ headers: form.headers.filter((__, j) => j !== i) })
                }}
              >
                <Trash2 />
              </Button>
            </div>
          ))}
          <Button
            type="button"
            variant="outline"
            className="self-start"
            onClick={() => {
              set({ headers: [...form.headers, { key: '', value: '' }] })
            }}
          >
            <Plus />
            Add header
          </Button>
        </TabPanel>
        <ConfirmDialog
          open={asking}
          onOpenChange={setAsking}
          title="Save with weaker security?"
          text={[
            form.flags.allow_private_network &&
              'The gateway can send requests to private addresses of your network.',
            form.flags.insecure_skip_verify &&
              'The gateway accepts any certificate, so the traffic can be read on the way.',
          ]
            .filter(Boolean)
            .join(' ')}
          confirm="Save anyway"
          onConfirm={() => {
            setAsking(false)
            send()
          }}
        />
      </PanelForm>
    </LineTabs>
  )
}

// The network settings that every credential of a provider uses.
export function ProviderSettingsPanel({
  provider,
  open,
  onOpenChange,
}: {
  provider: string
  open: boolean
  onOpenChange: (open: boolean) => void
}) {
  const settings = useProviderSettings(provider, open)
  return (
    <SidePanel
      open={open}
      onOpenChange={onOpenChange}
      icon={<ProviderLogo provider={provider} />}
      title={`${providerLabel(provider)} settings`}
      subtitle={`Used by every ${providerLabel(provider)} credential`}
    >
      {settings.data ? (
        <SettingsForm
          provider={provider}
          initial={settings.data}
          onSaved={() => {
            onOpenChange(false)
          }}
        />
      ) : settings.isError ? (
        <div className="p-5">
          <InlineAlert
            tone="bad"
            title="The settings did not load"
            retrying={settings.isFetching}
            onRetry={() => void settings.refetch()}
          >
            {settings.error.message}
          </InlineAlert>
        </div>
      ) : (
        <div className="flex flex-col gap-4 p-5">
          <Skeleton className="h-9" />
          <Skeleton className="h-9" />
          <Skeleton className="h-16" />
        </div>
      )}
    </SidePanel>
  )
}
