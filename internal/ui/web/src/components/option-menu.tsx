import { ChevronDown } from 'lucide-react'
import { Swatch } from '@/components/swatch'
import { Button } from '@/components/ui/button'
import {
  Menu,
  MenuContent,
  MenuRadioGroup,
  MenuRadioItem,
  MenuTrigger,
} from '@/components/ui/dropdown-menu'

export interface MenuOption<T extends string> {
  value: T
  label: string
  color?: string
}

// A button that shows the current choice and opens the others: a status filter, "By provider".
export function OptionMenu<T extends string>({
  label,
  value,
  options,
  onChange,
}: {
  label: string // what is chosen, for a screen reader: "Status"
  value: T
  options: readonly MenuOption<T>[]
  onChange: (next: T) => void
}) {
  const current = options.find((o) => o.value === value)?.label ?? value
  return (
    <Menu>
      <MenuTrigger asChild>
        <Button
          variant="outline"
          aria-label={`${label}: ${current}`}
          className="h-[30px] gap-2 px-2.5 text-xs"
        >
          {current}
          <ChevronDown className="size-3.5 text-muted-foreground" />
        </Button>
      </MenuTrigger>
      <MenuContent>
        <MenuRadioGroup
          value={value}
          onValueChange={(next) => {
            onChange(next as T)
          }}
        >
          {options.map((o) => (
            <MenuRadioItem key={o.value} value={o.value}>
              {o.color && <Swatch color={o.color} />}
              {o.label}
            </MenuRadioItem>
          ))}
        </MenuRadioGroup>
      </MenuContent>
    </Menu>
  )
}
