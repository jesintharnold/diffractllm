import { ChevronDown, X } from 'lucide-react'
import {
  Menu,
  MenuContent,
  MenuRadioGroup,
  MenuRadioItem,
  MenuTrigger,
} from '@/components/ui/dropdown-menu'
import { cn } from '@/lib/utils'

// One filter of a list: "Provider All". With a choice made it stands out and carries its own clear.
export function FilterChip({
  label,
  value,
  options,
  onChange,
}: {
  label: string
  value: string // '' is no filter
  options: readonly { value: string; label: string }[]
  onChange: (next: string) => void
}) {
  const on = value !== ''
  const current = on ? (options.find((o) => o.value === value)?.label ?? value) : 'All'
  return (
    <div
      className={cn(
        'flex h-9 shrink-0 items-center rounded-lg border bg-card text-xs shadow-card transition-colors hover:bg-accent has-[[data-state=open]]:border-foreground',
        on && 'border-input bg-accent',
      )}
    >
      <Menu>
        <MenuTrigger
          aria-label={`${label}: ${current}`}
          className={cn(
            'flex h-full items-center gap-2 rounded-lg pl-3 outline-none focus-visible:ring-2 focus-visible:ring-ring',
            on ? 'pr-1' : 'pr-3',
          )}
        >
          <span className="text-muted-foreground">{label}</span>
          <span className="max-w-40 truncate font-semibold">{current}</span>
          {!on && <ChevronDown className="size-3.5 text-muted-foreground" aria-hidden />}
        </MenuTrigger>
        <MenuContent className="max-h-80 overflow-y-auto">
          <MenuRadioGroup value={value} onValueChange={onChange}>
            <MenuRadioItem value="">All</MenuRadioItem>
            {options.map((o) => (
              <MenuRadioItem key={o.value} value={o.value}>
                {o.label}
              </MenuRadioItem>
            ))}
          </MenuRadioGroup>
        </MenuContent>
      </Menu>
      {on && (
        <button
          type="button"
          aria-label={`Clear ${label.toLowerCase()} filter`}
          onClick={() => {
            onChange('')
          }}
          className="mr-1.5 grid size-6 place-items-center rounded-sm text-muted-foreground outline-none hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring"
        >
          <X className="size-3.5" />
        </button>
      )}
    </div>
  )
}
