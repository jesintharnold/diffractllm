import { RotateCcw } from 'lucide-react'
import { useId, useRef, useState, type ReactNode } from 'react'
import { API } from '@/app/endpoints'
import { Card, CardHeader } from '@/components/card'
import { ConfirmDialog } from '@/components/confirm-dialog'
import { DetailsList } from '@/components/details-list'
import { InlineAlert } from '@/components/inline-alert'
import { PageBody } from '@/components/layout/page-body'
import { PageHeader } from '@/components/layout/page-header'
import { Segmented } from '@/components/segmented'
import { Button } from '@/components/ui/button'
import { SettingRow, useField } from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { Skeleton } from '@/components/ui/skeleton'
import { Switch } from '@/components/ui/switch'
import {
  useResetSettings,
  useSaveSettings,
  useSettings,
  type SettingsView,
} from '@/features/settings/api'
import {
  mistake,
  toDraft,
  toValues,
  valueText,
  type Draft,
  type SettingField,
  type Values,
} from '@/features/settings/fields'
import { useSave } from '@/lib/use-save'

export interface SettingsGroup {
  title: string
  fields: SettingField[]
}

const changes = (n: number) => `${String(n)} ${n === 1 ? 'change' : 'changes'}`

// What a save did: which part runs already and which part waits.
function outcome(view: SettingsView<Values>, fields: SettingField[]): string {
  const waiting = view.restart_required.length
  if (waiting === 0) return 'Applied now, no restart needed'
  const wait = `${changes(waiting)} ${waiting === 1 ? 'waits' : 'wait'} for a restart`
  const live = fields.find((f) => f.key === view.applied?.[0])
  return live ? `${live.name ?? live.label} applied, ${wait}` : wait
}

function SettingSwitch(props: { checked: boolean; onCheckedChange: (on: boolean) => void }) {
  return <Switch {...useField()} {...props} />
}

function Control({
  field,
  value,
  onChange,
}: {
  field: SettingField
  value: string | boolean | undefined // undefined while it loads
  onChange: (next: string | boolean) => void
}) {
  if (field.kind === 'number') {
    return value === undefined ? (
      <div className="flex h-9 items-center justify-between rounded-lg border bg-background px-3">
        <Skeleton className="h-2.5 w-9" />
        <span className="text-xs text-muted-foreground">{field.unit}</span>
      </div>
    ) : (
      <Input
        inputMode="numeric"
        unit={field.unit}
        className="font-mono"
        value={String(value)}
        onChange={(e) => {
          onChange(e.target.value)
        }}
      />
    )
  }
  if (value === undefined) {
    return <Skeleton className={field.kind === 'switch' ? 'h-5 w-[35px]' : 'h-9 w-full'} />
  }
  return field.kind === 'switch' ? (
    <SettingSwitch checked={value === true} onCheckedChange={onChange} />
  ) : (
    <Segmented
      fill
      label={field.label}
      value={String(value)}
      options={field.options}
      onChange={onChange}
    />
  )
}

// A page of settings (07, 09, 10): the whole form is saved at once, and the server keeps what differs
// from server.yaml. A page only lists its fields and what the gateway reports about them.
export function SettingsPage({
  title,
  subject,
  subtitle,
  scope,
  columns,
  resetText,
  check,
  facts = {},
  actions = {},
  extra,
}: {
  title: string
  subject: string // "governance settings"
  subtitle: string
  scope: string
  columns: readonly [SettingsGroup[], SettingsGroup[]]
  resetText: string
  check?: (values: Values) => Record<string, string> // rules between two settings
  facts?: Record<string, ReactNode>
  actions?: Record<string, ReactNode>
  extra?: readonly [ReactNode, ReactNode] // cards below the settings of each column
}) {
  const url = API.admin.settings(scope)
  const settings = useSettings<Values>(url)
  const saveAll = useSaveSettings<Values>(url)
  const resetAll = useResetSettings<Values>(url)
  const saving = useSave()
  const resetting = useSave()
  const [edits, setEdits] = useState<Draft>({}) // only what was typed, so a refresh cannot undo it
  const [asking, setAsking] = useState(false)
  const form = useRef<HTMLFormElement>(null)
  const id = useId()

  const view = settings.data
  const fields = columns.flat().flatMap((g) => g.fields)
  const saved = view ? toDraft(view.settings) : {}
  const draft = { ...saved, ...edits }
  const changed = fields.filter((f) => draft[f.key] !== saved[f.key])
  const errors: Record<string, string | undefined> = {}
  if (view) {
    for (const f of fields) errors[f.key] = mistake(f, draft[f.key])
    const between = Object.values(errors).some(Boolean) ? {} : check?.(toValues(draft, fields))
    Object.assign(errors, between)
  }
  const wrong = Object.values(errors).some(Boolean)
  const overridden = view ? fields.filter((f) => view.settings[f.key] !== view.defaults[f.key]) : []

  const noteOf = (f: SettingField) => {
    if (!view) return undefined
    if (changed.includes(f)) {
      const base = view.defaults[f.key]
      return `Default ${f.kind === 'number' ? Number(base).toLocaleString('en-US') : valueText(f, base)}`
    }
    if (view.restart_required.includes(f.key)) return 'Applies after restart'
    return view.applied?.includes(f.key) ? 'Applied now' : undefined
  }

  const submit = () => {
    if (changed.length === 0) return
    if (wrong) {
      form.current?.querySelector<HTMLElement>('[aria-invalid=true]')?.focus()
      return
    }
    void saving.save(
      () => saveAll.mutateAsync(toValues(draft, fields)),
      (next) => ({ title: 'Settings saved', detail: outcome(next, fields) }),
      () => {
        setEdits({})
      },
    )
  }

  return (
    <>
      <PageHeader
        title={title}
        subtitle={subtitle}
        actions={
          <>
            <Button
              variant="outline"
              disabled={overridden.length === 0}
              onClick={() => {
                setAsking(true)
              }}
            >
              <RotateCcw />
              Reset to default
            </Button>
            <Button
              type="submit"
              form={id}
              disabled={changed.length === 0}
              pending={saving.pending}
            >
              Save settings
            </Button>
          </>
        }
      />
      <PageBody>
        {saving.error && (
          <InlineAlert tone="bad" title="The settings were not saved">
            {saving.error}
          </InlineAlert>
        )}
        {view && view.restart_required.length > 0 && (
          <InlineAlert
            tone="warn"
            title={`Restart the gateway to apply ${changes(view.restart_required.length)}`}
          />
        )}
        {settings.isError && !view ? (
          <InlineAlert
            tone="bad"
            title="The settings did not load"
            retrying={settings.isFetching}
            onRetry={() => void settings.refetch()}
          >
            {settings.error.message}
          </InlineAlert>
        ) : (
          <form
            id={id}
            ref={form}
            noValidate
            aria-busy={!view}
            className="grid items-start gap-4 lg:grid-cols-2"
            onSubmit={(e) => {
              e.preventDefault()
              submit()
            }}
          >
            {columns.map((groups, side) => (
              <div key={side} className="flex min-w-0 flex-col gap-4">
                {groups.map((g) => (
                  <Card key={g.title}>
                    <CardHeader title={g.title} className="border-b px-4 py-[7px]" />
                    {g.fields.map((f) => (
                      <SettingRow
                        key={f.key}
                        label={f.label}
                        detail={f.detail}
                        fact={facts[f.key]}
                        note={noteOf(f)}
                        error={errors[f.key]}
                        action={actions[f.key]}
                        width={
                          f.kind === 'switch'
                            ? 'w-auto justify-items-end'
                            : f.kind === 'choice' || actions[f.key]
                              ? 'w-full sm:w-[264px]'
                              : 'w-full sm:w-[180px]'
                        }
                      >
                        <Control
                          field={f}
                          value={draft[f.key]}
                          onChange={(next) => {
                            setEdits({ ...edits, [f.key]: next })
                          }}
                        />
                      </SettingRow>
                    ))}
                  </Card>
                ))}
                {extra?.[side]}
              </div>
            ))}
          </form>
        )}
      </PageBody>
      <ConfirmDialog
        open={asking}
        onOpenChange={setAsking}
        title={`Reset ${subject}?`}
        text={resetText}
        confirm="Reset to default"
        pending={resetting.pending}
        error={resetting.error}
        onConfirm={() =>
          void resetting.save(
            () => resetAll.mutateAsync(),
            (next) => ({ title: 'Settings reset to default', detail: outcome(next, fields) }),
            () => {
              setEdits({})
              setAsking(false)
            },
          )
        }
      >
        {view && (
          <div className="rounded-lg border bg-secondary px-3.5 py-3">
            <DetailsList
              items={overridden.map((f) => ({
                label: f.name ?? f.label,
                value: `${valueText(f, view.settings[f.key])} to ${valueText(f, view.defaults[f.key])}`,
              }))}
            />
          </div>
        )}
      </ConfirmDialog>
    </>
  )
}
