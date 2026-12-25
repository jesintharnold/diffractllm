import { ChevronsUpDown, Plus, Search, X } from 'lucide-react'
import { useState, type ReactNode } from 'react'
import {
  Command,
  CommandEmpty,
  CommandInput,
  CommandItem,
  CommandList,
} from '@/components/ui/command'
import { useField } from '@/components/ui/field'
import { controlBox, controlFocus } from '@/components/ui/input'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { cn } from '@/lib/utils'

export interface ComboOption {
  value: string
  label: string
  note?: string
}

// What both pickers need: the options for the typed text, which the caller searches for.
interface Search {
  query: string
  onQuery: (q: string) => void
  options: ComboOption[]
  searching?: boolean
  placeholder: string
}

function Picker({
  search,
  trigger,
  open,
  onOpenChange,
  selected,
  onPick,
  typed,
  disabled,
}: {
  search: Search
  trigger: ReactNode
  open: boolean
  onOpenChange: (open: boolean) => void
  selected?: string
  onPick: (value: string) => void
  typed?: string // text that can be added although no option has it
  disabled?: boolean
}) {
  const field = useField()
  return (
    <Popover
      open={open}
      onOpenChange={(next) => {
        search.onQuery('')
        onOpenChange(next)
      }}
    >
      <PopoverTrigger
        type="button"
        role="combobox"
        aria-expanded={open}
        disabled={disabled}
        aria-label={field.id ? undefined : search.placeholder}
        className={cn(controlBox, controlFocus, 'text-left')}
        {...field}
      >
        {trigger}
      </PopoverTrigger>
      <PopoverContent align="start" className="w-(--radix-popover-trigger-width) min-w-64 p-0">
        <Command shouldFilter={false}>
          <CommandInput
            value={search.query}
            onValueChange={search.onQuery}
            placeholder={search.placeholder}
          />
          <CommandList>
            <CommandEmpty className="py-4 text-xs text-muted-foreground">
              {search.searching ? 'Searching' : 'Nothing matches'}
            </CommandEmpty>
            {search.options.map((o) => (
              <CommandItem
                key={o.value}
                value={o.value}
                data-checked={o.value === selected}
                onSelect={() => {
                  onPick(o.value)
                }}
                className="min-h-8 text-xs"
              >
                <span className="min-w-0 flex-1 truncate">{o.label}</span>
                {o.note && <span className="text-muted-foreground">{o.note}</span>}
              </CommandItem>
            ))}
            {typed && (
              <CommandItem
                value={`add:${typed}`}
                onSelect={() => {
                  onPick(typed)
                }}
                className="min-h-8 text-xs"
              >
                <Plus className="size-3.5" />
                <span className="truncate">Add “{typed}”</span>
              </CommandItem>
            )}
          </CommandList>
        </Command>
      </PopoverContent>
    </Popover>
  )
}

// A select for a list that is too long to scroll: type, then pick one.
export function Combobox({
  value,
  label,
  onChange,
  disabled,
  ...search
}: Search & {
  value: string
  label?: string // how the value reads
  onChange: (next: string) => void
  disabled?: boolean
}) {
  const [open, setOpen] = useState(false)
  return (
    <Picker
      search={search}
      open={open}
      onOpenChange={setOpen}
      disabled={disabled}
      selected={value}
      onPick={(next) => {
        onChange(next)
        search.onQuery('')
        setOpen(false)
      }}
      trigger={
        <>
          <span className={cn('min-w-0 flex-1 truncate', !value && 'text-muted-foreground')}>
            {value ? (label ?? value) : search.placeholder}
          </span>
          <ChevronsUpDown className="size-3.5 shrink-0 text-muted-foreground" aria-hidden />
        </>
      }
    />
  )
}

// Collects several values as chips. A name that no option has can be added as typed.
export function ChipsPicker({
  value,
  onChange,
  ...search
}: Search & { value: string[]; onChange: (next: string[]) => void }) {
  const [open, setOpen] = useState(false)
  const typed = search.query.trim()
  const known = [...value, ...search.options.map((o) => o.value)]
  return (
    <div className="flex flex-col gap-2">
      <Picker
        search={{ ...search, options: search.options.filter((o) => !value.includes(o.value)) }}
        open={open}
        onOpenChange={setOpen}
        typed={typed && !known.includes(typed) ? typed : undefined}
        onPick={(next) => {
          onChange([...value, next])
          search.onQuery('')
        }}
        trigger={
          <>
            <Search className="size-3.5 shrink-0 text-muted-foreground" aria-hidden />
            <span className="truncate text-muted-foreground">{search.placeholder}</span>
          </>
        }
      />
      {value.length > 0 && (
        <ul className="flex flex-wrap gap-1.5">
          {value.map((v) => (
            <li
              key={v}
              className="flex h-7 max-w-full items-center gap-1 rounded-lg border bg-card pr-1 pl-2.5 text-xs"
            >
              <span className="truncate">{v}</span>
              <button
                type="button"
                aria-label={`Remove ${v}`}
                onClick={() => {
                  onChange(value.filter((x) => x !== v))
                }}
                className="grid size-6 shrink-0 place-items-center rounded-sm text-muted-foreground outline-none hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring"
              >
                <X className="size-3" />
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
