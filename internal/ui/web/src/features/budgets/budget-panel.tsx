import { Wallet } from 'lucide-react'
import { useState } from 'react'
import { Segmented } from '@/components/segmented'
import { PanelForm, SidePanel } from '@/components/side-panel'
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
import {
  useCreateBudget,
  useUpdateBudget,
  type Budget,
  type BudgetPatch,
} from '@/features/budgets/api'
import {
  WINDOW_OPTIONS,
  dollarsText,
  draftOf,
  durationOf,
  firstResets,
  isEnforced,
  money,
  parseUSD,
  type CustomUnit,
  type WindowDraft,
} from '@/features/budgets/budget'
import { formatInZone, useTimezone } from '@/lib/timezone'
import { useSave } from '@/lib/use-save'

function Form({ budget, onDone }: { budget: Budget | null; onDone: () => void }) {
  const create = useCreateBudget()
  const update = useUpdateBudget()
  const { save, pending, error } = useSave()
  const { zone } = useTimezone()
  const [name, setName] = useState(budget?.name ?? '')
  const [limit, setLimit] = useState(budget ? dollarsText(budget.budget_limit) : '')
  const [resets, setResets] = useState<WindowDraft>(() => draftOf(budget?.budget_duration ?? '1D'))
  const [full, setFull] = useState(false) // the first window is a full one, from now
  const [stops, setStops] = useState(budget ? isEnforced(budget) : true)
  const [tried, setTried] = useState(false)
  const changed = useUnsavedChanges([name, limit, resets, full, stops])

  const nano = parseUSD(limit)
  const duration = durationOf(resets)
  const first = firstResets(resets.kind, zone)

  const submit = () => {
    setTried(true)
    if (!name.trim() || nano === null || duration === null) return
    if (budget) {
      const patch: BudgetPatch = {
        ...(nano !== budget.budget_limit && { budget_limit: nano }),
        ...(duration.toLowerCase() !== budget.budget_duration.toLowerCase() && {
          budget_duration: duration,
        }),
        ...(stops !== isEnforced(budget) && { enforce: stops }),
      }
      void save(() => update.mutateAsync({ id: budget.id, patch }), `${budget.name} saved`, onDone)
      return
    }
    void save(
      () =>
        create.mutateAsync({
          name: name.trim(),
          budget_limit: nano,
          budget_duration: duration,
          enforce: stops,
          ...(first[0] && !full && { last_budget_refresh_at: first[0].value }),
        }),
      `${name.trim()} created`,
      onDone,
    )
  }

  return (
    <PanelForm
      submit={budget ? 'Save' : 'Create budget'}
      pending={pending}
      disabled={budget !== null && !changed}
      error={error}
      onSubmit={submit}
    >
      {!budget && (
        <Field
          label="Name"
          hint="It cannot be changed later."
          error={tried && !name.trim() ? 'Enter a name' : undefined}
        >
          <Input
            value={name}
            placeholder="acme-prod"
            onChange={(e) => {
              setName(e.target.value)
            }}
          />
        </Field>
      )}
      <Field label="Limit" error={tried && nano === null ? 'Enter an amount above $0' : undefined}>
        <Input
          prefix="$"
          unit="USD"
          inputMode="decimal"
          value={limit}
          placeholder="0.00"
          onChange={(e) => {
            setLimit(e.target.value)
          }}
        />
      </Field>
      <Field label="Resets">
        <Segmented
          fill
          label="Resets"
          value={resets.kind}
          options={WINDOW_OPTIONS}
          onChange={(kind) => {
            setResets({ ...resets, kind })
          }}
        />
      </Field>
      {resets.kind === 'custom' && (
        <div className="grid grid-cols-2 items-start gap-3">
          <Field
            label="Every"
            error={tried && duration === null ? 'From 1 hour to 365 days' : undefined}
          >
            <Input
              inputMode="numeric"
              value={resets.count}
              placeholder="6"
              onChange={(e) => {
                setResets({ ...resets, count: e.target.value })
              }}
            />
          </Field>
          <Field label="Unit">
            <Select
              value={resets.unit}
              onValueChange={(unit) => {
                setResets({ ...resets, unit: unit as CustomUnit })
              }}
            >
              <SelectTrigger>
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="h">Hours</SelectItem>
                <SelectItem value="d">Days</SelectItem>
              </SelectContent>
            </Select>
          </Field>
        </div>
      )}
      {!budget && first.length > 0 && (
        <Field label="First reset">
          <Select
            value={full ? 'full' : 'round'}
            onValueChange={(next) => {
              setFull(next === 'full')
            }}
          >
            <SelectTrigger>
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="round">{first[0]?.label}</SelectItem>
              <SelectItem value="full">{first[1]?.label}</SelectItem>
            </SelectContent>
          </Select>
        </Field>
      )}
      <SwitchRow
        title="Stop requests at the limit"
        detail="When off, spend is tracked but requests continue."
        checked={stops}
        onChange={setStops}
      />
      {budget && (
        <p className="text-xs text-muted-foreground">
          Changes apply at once, to the current window too.
        </p>
      )}
    </PanelForm>
  )
}

// Create a budget (06.3) or change one (06.4).
export function BudgetPanel({
  open,
  onOpenChange,
  budget = null,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  budget?: Budget | null
}) {
  const { zone } = useTimezone()
  return (
    <SidePanel
      open={open}
      onOpenChange={onOpenChange}
      width="sm"
      icon={<Wallet className="size-4" />}
      title={budget ? `Edit ${budget.name}` : 'Create budget'}
      subtitle={
        budget
          ? `${money(budget.total_spend ?? 0)} spent since ${formatInZone(new Date(budget.last_budget_refresh_at), zone, 'MMM d, HH:mm')}`
          : 'One budget covers one key'
      }
    >
      <Form
        budget={budget}
        onDone={() => {
          onOpenChange(false)
        }}
      />
    </SidePanel>
  )
}
