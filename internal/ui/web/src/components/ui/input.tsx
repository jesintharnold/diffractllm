import type { LucideIcon } from 'lucide-react'
import * as React from 'react'
import { useField } from '@/components/ui/field'
import { cn } from '@/lib/utils'

// The box that every control of a form shares, so inputs, selects and pickers line up.
export const controlBox =
  'flex h-9 w-full min-w-0 items-center gap-2 rounded-lg border border-border bg-background px-3 text-sm transition-[border-color,box-shadow] outline-none hover:border-input'
export const controlFocus =
  'focus-visible:border-ring focus-visible:ring-1 focus-visible:ring-ring data-[state=open]:border-ring aria-invalid:border-status-5xx disabled:cursor-not-allowed disabled:opacity-50'

// A text field. `prefix` ("$") and `unit` ("seconds") stand inside the box and are not part of the value.
function Input({
  className,
  icon: Icon,
  prefix,
  unit,
  end,
  ...props
}: Omit<React.ComponentProps<'input'>, 'prefix'> & {
  icon?: LucideIcon
  prefix?: string
  unit?: string
  end?: React.ReactNode // a control at the right edge
}) {
  const field = useField()
  return (
    <div
      className={cn(
        controlBox,
        'has-[input:focus-visible]:border-ring has-[input:focus-visible]:ring-1 has-[input:focus-visible]:ring-ring has-[input:disabled]:opacity-50 has-[input[aria-invalid=true]]:border-status-5xx has-[input[aria-invalid=true]]:ring-status-5xx',
        className,
      )}
    >
      {Icon && <Icon className="size-3.5 shrink-0 text-muted-foreground" aria-hidden />}
      {prefix && <span className="-mr-1 text-muted-foreground">{prefix}</span>}
      <input
        data-slot="input"
        className="h-full w-full min-w-0 flex-1 bg-transparent text-inherit outline-none [text-align:inherit] placeholder:text-muted-foreground disabled:cursor-not-allowed"
        {...field}
        {...props}
      />
      {unit && <span className="shrink-0 font-sans text-xs text-muted-foreground">{unit}</span>}
      {end}
    </div>
  )
}

export { Input }
