import { ChevronDown, Plus, Trash2 } from 'lucide-react'
import { useId, useState } from 'react'
import { ProviderLogo } from '@/components/provider-logo'
import { Segmented } from '@/components/segmented'
import { Button } from '@/components/ui/button'
import { Menu, MenuContent, MenuItem, MenuTrigger } from '@/components/ui/dropdown-menu'
import { Field } from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { newDraft, rebalance, type RouteDraft } from '@/features/keys/routing-utils'
import { useAllCredentials } from '@/features/providers/api'
import { ModelChips } from '@/features/providers/model-chips'
import { providerLabel } from '@/lib/provider-colors'
import { cn } from '@/lib/utils'

const MODELS = [
  { value: 'all', label: 'All models' },
  { value: 'some', label: 'Only selected' },
] as const

// "All models, 1 blocked" · "gpt-4o, gpt-4o-mini"
function summary(d: RouteDraft): string {
  const allowed = d.allModels ? 'All models' : d.allowed.join(', ') || 'No models selected'
  return d.blocked.length > 0 ? `${allowed}, ${String(d.blocked.length)} blocked` : allowed
}

// Only a provider that has a credential can serve requests.
export function AddRoute({
  value,
  onChange,
}: {
  value: RouteDraft[]
  onChange: (next: RouteDraft[]) => void
}) {
  const credentials = useAllCredentials().data ?? []
  const options = [...new Set(credentials.map((c) => c.provider))]
    .filter((p) => !value.some((d) => d.provider === p))
    .sort()
  return (
    <Menu>
      <MenuTrigger asChild>
        <Button type="button" variant="outline" disabled={options.length === 0}>
          <Plus />
          Add provider
        </Button>
      </MenuTrigger>
      <MenuContent>
        {options.map((p) => (
          <MenuItem
            key={p}
            onSelect={() => {
              onChange(rebalance([...value, newDraft(p)]))
            }}
          >
            <ProviderLogo provider={p} className="size-4" />
            {providerLabel(p)}
          </MenuItem>
        ))}
      </MenuContent>
    </Menu>
  )
}

function Route({
  draft: d,
  only,
  open,
  onOpen,
  onChange,
  onRemove,
}: {
  draft: RouteDraft
  only: boolean
  open: boolean
  onOpen: () => void
  onChange: (next: RouteDraft) => void
  onRemove: () => void
}) {
  const id = useId()
  const name = providerLabel(d.provider)
  return (
    <li className="overflow-hidden rounded-lg border">
      <div className="relative flex min-h-14 items-center gap-3 px-3 transition-colors hover:bg-nav-selected">
        <span className="grid size-9 shrink-0 place-items-center rounded-lg border bg-secondary">
          <ProviderLogo provider={d.provider} />
        </span>
        <button
          type="button"
          aria-expanded={open}
          aria-controls={id}
          onClick={onOpen}
          className="flex min-w-0 flex-1 flex-col text-left outline-none after:absolute after:inset-0 after:rounded-lg focus-visible:after:ring-2 focus-visible:after:ring-ring focus-visible:after:ring-inset"
        >
          <span className="text-sm font-semibold">{name}</span>
          <span className="w-full truncate text-xs text-muted-foreground">{summary(d)}</span>
        </button>
        <Input
          inputMode="decimal"
          unit="%"
          aria-label={`Share of ${name}`}
          value={only ? '100' : d.weight}
          disabled={only}
          onChange={(e) => {
            onChange({ ...d, weight: e.target.value })
          }}
          className="relative z-1 w-20 shrink-0 text-right font-mono text-xs"
        />
        <ChevronDown
          className={cn(
            'size-4 shrink-0 text-muted-foreground transition-transform duration-200',
            open && 'rotate-180',
          )}
          aria-hidden
        />
      </div>
      {open && (
        <div id={id} className="flex flex-col gap-4 border-t bg-secondary p-3.5">
          <Field label="Models">
            <Segmented
              fill
              label={`Models of ${name}`}
              value={d.allModels ? 'all' : 'some'}
              options={MODELS}
              onChange={(next) => {
                onChange({ ...d, allModels: next === 'all' })
              }}
            />
          </Field>
          {!d.allModels && (
            <Field label="Selected models">
              <ModelChips
                provider={d.provider}
                value={d.allowed}
                onChange={(allowed) => {
                  onChange({ ...d, allowed })
                }}
              />
            </Field>
          )}
          <Field
            label="Blocked models"
            hint="A blocked model is never used, also when it is selected"
          >
            <ModelChips
              provider={d.provider}
              value={d.blocked}
              onChange={(blocked) => {
                onChange({ ...d, blocked })
              }}
            />
          </Field>
          {!only && (
            <Button type="button" variant="danger" className="self-start" onClick={onRemove}>
              <Trash2 />
              Remove {name}
            </Button>
          )}
        </div>
      )}
    </li>
  )
}

// The providers of a key: the models each may serve, and its share of the requests.
export function RouteList({
  value,
  onChange,
}: {
  value: RouteDraft[]
  onChange: (next: RouteDraft[]) => void
}) {
  const [open, setOpen] = useState<string>()
  if (value.length === 0) {
    return (
      <p className="rounded-lg border border-dashed p-5 text-center text-xs text-muted-foreground">
        No provider yet. Add one to say where the requests of this key go.
      </p>
    )
  }
  return (
    <ul className="flex flex-col gap-2">
      {value.map((d) => (
        <Route
          key={d.provider}
          draft={d}
          only={value.length === 1}
          open={open === d.provider}
          onOpen={() => {
            setOpen(open === d.provider ? undefined : d.provider)
          }}
          onChange={(next) => {
            onChange(value.map((x) => (x.provider === d.provider ? next : x)))
          }}
          onRemove={() => {
            onChange(rebalance(value.filter((x) => x.provider !== d.provider)))
          }}
        />
      ))}
    </ul>
  )
}
