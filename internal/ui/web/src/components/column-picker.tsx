import { Columns3 } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import type { ColumnChoice } from '@/lib/column-choice'

export function ColumnPicker({
  columns,
  choice,
}: {
  columns: { key: string; label: string }[]
  choice: ColumnChoice
}) {
  const hidden = choice.useHidden()
  const last = columns.length - hidden.length === 1

  return (
    <Popover>
      <PopoverTrigger asChild>
        <Button variant="outline" className="h-[30px] px-2.5 text-xs">
          <Columns3 className="size-3.5" />
          Columns
        </Button>
      </PopoverTrigger>
      <PopoverContent align="end" className="w-56 gap-0 p-1.5">
        <div className="flex items-center justify-between px-2 py-1.5">
          <span className="text-2xs font-semibold tracking-[0.06em] text-muted-foreground uppercase">
            Columns
          </span>
          <button
            type="button"
            onClick={choice.reset}
            className="rounded-sm text-xs font-medium outline-none hover:underline focus-visible:ring-2 focus-visible:ring-ring"
          >
            Reset
          </button>
        </div>
        {columns.map((c) => {
          const on = !hidden.includes(c.key)
          return (
            <label
              key={c.key}
              className="flex h-8 cursor-pointer items-center gap-2.5 rounded-sm px-2 text-xs hover:bg-hover-band"
            >
              <Checkbox
                checked={on}
                disabled={on && last}
                onCheckedChange={() => {
                  choice.toggle(c.key)
                }}
              />
              {c.label}
            </label>
          )
        })}
      </PopoverContent>
    </Popover>
  )
}
