import type { LucideIcon } from 'lucide-react'
import { ToggleGroup } from 'radix-ui'
import { useField } from '@/components/ui/field'
import { cn } from '@/lib/utils'

export interface SegmentedOption<T extends string> {
  value: T
  label: string
  icon?: LucideIcon // shows the icon; the label is then read out and shown as the title
}

// One choice out of a few, always visible. The arrow keys move between the options.
export function Segmented<T extends string>({
  label,
  value,
  options,
  onChange,
  fill,
  disabled,
  className,
}: {
  label: string
  value: T
  options: readonly SegmentedOption<T>[]
  onChange: (next: T) => void
  fill?: boolean // the height of an input, with options of one width
  disabled?: boolean
  className?: string
}) {
  const field = useField()
  return (
    <ToggleGroup.Root
      id={field.id}
      aria-describedby={field['aria-describedby']}
      disabled={disabled}
      type="single"
      value={value}
      aria-label={label}
      onValueChange={(next) => {
        if (next) onChange(next as T) // a click on the selected option clears it: keep it
      }}
      className={cn(
        'flex items-center gap-0.5 rounded-lg border bg-background p-0.5',
        fill ? 'h-9' : 'h-[30px]',
        className,
      )}
    >
      {options.map(({ value: v, label: text, icon: Icon }) => (
        <ToggleGroup.Item
          key={v}
          value={v}
          aria-label={Icon ? text : undefined}
          title={Icon ? text : undefined}
          className={cn(
            'flex h-full min-w-[30px] items-center justify-center rounded-sm px-2 text-xs font-medium text-muted-foreground transition-colors outline-none hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring disabled:cursor-not-allowed disabled:opacity-50 data-[state=on]:bg-hover-band data-[state=on]:text-foreground',
            fill && 'min-w-0 flex-1 data-[state=on]:font-semibold',
          )}
        >
          {Icon ? <Icon className="size-3.5" aria-hidden /> : text}
        </ToggleGroup.Item>
      ))}
    </ToggleGroup.Root>
  )
}
