import { Settings } from 'lucide-react'
import { useState } from 'react'
import { DetailsList } from '@/components/details-list'
import { InlineAlert } from '@/components/inline-alert'
import { Segmented } from '@/components/segmented'
import { PanelForm, PanelGroup, SidePanel } from '@/components/side-panel'
import { SwitchRow } from '@/components/switch-row'
import { useUnsavedChanges } from '@/components/unsaved-changes'
import { Field } from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Skeleton } from '@/components/ui/skeleton'
import {
  useCatalogSettings,
  useSaveCatalogSettings,
  type CatalogSettings,
} from '@/features/catalog/api'
import { useSave } from '@/lib/use-save'

// Server limits (catalog/settings.go): interval 30 s to 7 days, timeout 1 to 300 s.
const MIN_INTERVAL = 30
const MAX_INTERVAL = 7 * 86_400
const MAX_TIMEOUT = 300

const UNITS = { seconds: 1, minutes: 60, hours: 3600 } as const
type Unit = keyof typeof UNITS

const unitFor = (seconds: number): Unit =>
  seconds % 3600 === 0 ? 'hours' : seconds % 60 === 0 ? 'minutes' : 'seconds'

const MISSING = [
  { value: 'reject', label: 'Reject the request' },
  { value: 'charge_zero', label: 'Charge $0.00' },
] as const

const MISSING_HINT = {
  reject: 'The request fails before it reaches the provider.',
  charge_zero:
    'The request runs and is logged with a cost of $0.00, so it does not count towards a budget.',
}

const whole = (text: string) => (/^\d+$/.test(text.trim()) ? Number(text) : NaN)
const outside = (n: number, min: number, max: number) => !(n >= min && n <= max)

function SettingsForm({ initial, onSaved }: { initial: CatalogSettings; onSaved: () => void }) {
  const write = useSaveCatalogSettings()
  const { save, pending, error } = useSave()
  const [auto, setAuto] = useState(initial.auto_sync)
  const [unit, setUnit] = useState<Unit>(unitFor(initial.interval_seconds))
  const [every, setEvery] = useState(
    String(initial.interval_seconds / UNITS[unitFor(initial.interval_seconds)]),
  )
  const [timeout, setTimeoutText] = useState(String(initial.timeout_seconds))
  const [missing, setMissing] = useState(initial.missing_price)

  const interval = whole(every) * UNITS[unit]
  const next: CatalogSettings = {
    ...initial,
    auto_sync: auto,
    interval_seconds: interval,
    timeout_seconds: whole(timeout),
    missing_price: missing,
  }
  const badInterval = outside(interval, MIN_INTERVAL, MAX_INTERVAL)
  const badTimeout = outside(next.timeout_seconds, 1, MAX_TIMEOUT)
  const changed = useUnsavedChanges(next)

  return (
    <PanelForm
      submit="Save"
      pending={pending}
      disabled={!changed || badInterval || badTimeout}
      error={error}
      onSubmit={() => void save(() => write.mutateAsync(next), 'Catalog settings saved', onSaved)}
    >
      <PanelGroup title="Sync">
        <SwitchRow
          title="Auto sync"
          detail="Keeps models and prices up to date"
          checked={auto}
          onChange={setAuto}
        />
        <div className="grid grid-cols-2 gap-3">
          <Field
            label="Sync every"
            error={badInterval ? 'Between 30 seconds and 7 days' : undefined}
          >
            <Input
              inputMode="numeric"
              value={every}
              onChange={(e) => {
                setEvery(e.target.value)
              }}
              className="pr-0 font-mono"
              end={
                <Select
                  value={unit}
                  onValueChange={(u) => {
                    setUnit(u as Unit)
                  }}
                >
                  <SelectTrigger
                    id={undefined}
                    aria-label="Unit of the interval"
                    className="h-full w-auto shrink-0 border-0 bg-transparent font-sans text-xs"
                  >
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent position="popper" align="end">
                    {Object.keys(UNITS).map((u) => (
                      <SelectItem key={u} value={u}>
                        {every === '1' ? u.slice(0, -1) : u}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              }
            />
          </Field>
          <Field label="Stop after" error={badTimeout ? 'Between 1 and 300 seconds' : undefined}>
            <Input
              inputMode="numeric"
              unit="seconds"
              value={timeout}
              onChange={(e) => {
                setTimeoutText(e.target.value)
              }}
              className="font-mono"
            />
          </Field>
        </div>
      </PanelGroup>
      <PanelGroup title="Pricing">
        <Field label="When a model has no price" hint={MISSING_HINT[missing]}>
          <Segmented
            fill
            label="When a model has no price"
            value={missing}
            options={MISSING}
            onChange={setMissing}
          />
        </Field>
        <div className="mt-1 border-t pt-3.5">
          <DetailsList
            items={[
              { label: 'Shown in', value: initial.display_currency },
              { label: 'Stored in', value: initial.ledger_unit },
            ]}
          />
        </div>
      </PanelGroup>
    </PanelForm>
  )
}

export function CatalogSettingsPanel({
  open,
  onOpenChange,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
}) {
  const settings = useCatalogSettings()
  return (
    <SidePanel
      open={open}
      onOpenChange={onOpenChange}
      width="sm"
      icon={<Settings className="size-4" />}
      title="Catalog settings"
      subtitle="Sync schedule and missing prices"
    >
      {settings.data ? (
        <SettingsForm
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
          <Skeleton className="h-16" />
          <Skeleton className="h-9" />
          <Skeleton className="h-9" />
        </div>
      )}
    </SidePanel>
  )
}
