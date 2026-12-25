import { KeyRound } from 'lucide-react'
import { useState } from 'react'
import { Link } from 'react-router'
import { ExpiryPicker } from '@/components/expiry-picker'
import { PanelForm, PanelGroup, SidePanel } from '@/components/side-panel'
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
import { useBudgets } from '@/features/budgets/api'
import { limitMoney, perWindow } from '@/features/budgets/budget'
import { useCreateKey, type CreatedKey } from '@/features/keys/api'
import { AddRoute, RouteList } from '@/features/keys/routing'
import {
  modeOf,
  newDraft,
  routingProblem,
  toConfigs,
  type RouteDraft,
} from '@/features/keys/routing-utils'
import { useAllCredentials } from '@/features/providers/api'
import { useSave } from '@/lib/use-save'

function Form({ onCreated }: { onCreated: (created: CreatedKey) => void }) {
  const create = useCreateKey()
  const { save, pending, error } = useSave()
  const credentials = useAllCredentials().data ?? []
  const budgets = useBudgets()
  const [name, setName] = useState('')
  const [budget, setBudget] = useState('')
  const [expires, setExpires] = useState<Date | null>(null)
  const [edited, setEdited] = useState<RouteDraft[] | null>(null)
  const [tried, setTried] = useState(false)
  useUnsavedChanges([name, budget, expires, edited])

  // A budget serves one key, so only the unused ones are offered.
  const free = (budgets.data ?? []).filter((b) => b.status !== 'bound')
  // Starts with the first provider that has a credential, until the list is changed.
  const first = credentials.map((c) => c.provider).sort()[0]
  const drafts = edited ?? (first ? [newDraft(first)] : [])
  const problem = routingProblem(drafts)

  return (
    <PanelForm
      submit="Create key"
      pending={pending}
      error={error}
      onSubmit={() => {
        setTried(true)
        if (!name.trim() || !budget || problem) return
        void save(
          () =>
            create.mutateAsync({
              client_id: name.trim(),
              budget_id: budget,
              mode: modeOf(drafts),
              load_balancer: 'round_robin', // the only balancer there is today
              provider_configs: toConfigs(drafts),
              ...(expires && { expires_at: expires.toISOString() }),
            }),
          '', // the panel with the new key says it
          onCreated,
        )
      }}
    >
      <Field
        label="Name"
        hint="The app or the customer that uses it. It cannot be changed later."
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
      <div className="grid items-start gap-3 sm:grid-cols-2">
        <Field
          label="Budget"
          error={tried && !budget ? 'Choose a budget' : undefined}
          hint={
            <>
              {budgets.data && free.length === 0 ? 'Every budget has a key. ' : ''}
              <Link
                to="/governance/budgets?new=1"
                className="underline underline-offset-2 hover:text-foreground"
              >
                Create a budget
              </Link>
            </>
          }
        >
          <Select value={budget} onValueChange={setBudget} disabled={free.length === 0}>
            <SelectTrigger>
              <SelectValue placeholder="Choose a budget" />
            </SelectTrigger>
            <SelectContent position="popper" className="max-h-72">
              {free.map((b) => (
                <SelectItem key={b.id} value={b.id}>
                  {b.name}, {limitMoney(b.budget_limit)} {perWindow(b.budget_duration)}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </Field>
        <Field label="Expires">
          <ExpiryPicker value={expires} onChange={setExpires} />
        </Field>
      </div>
      <PanelGroup
        title="Providers and models"
        end={<AddRoute value={drafts} onChange={setEdited} />}
      >
        <RouteList value={drafts} onChange={setEdited} />
        {tried && problem && (
          <p role="alert" className="text-xs text-status-5xx-text">
            {problem}
          </p>
        )}
      </PanelGroup>
    </PanelForm>
  )
}

export function CreateKeyPanel({
  open,
  onOpenChange,
  onCreated,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  onCreated: (created: CreatedKey) => void
}) {
  return (
    <SidePanel
      open={open}
      onOpenChange={onOpenChange}
      icon={<KeyRound className="size-4" />}
      title="Create key"
      subtitle="The full key is shown once, after you create it"
    >
      <Form
        onCreated={(created) => {
          onOpenChange(false)
          onCreated(created)
        }}
      />
    </SidePanel>
  )
}
