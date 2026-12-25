import { createContext, useContext, useId, type ReactNode } from 'react'
import { cn } from '@/lib/utils'

interface FieldState {
  id: string
  describedBy?: string
  invalid: boolean
}

const FieldContext = createContext<FieldState | null>(null)

// What a control inside a Field takes over: its id, its hint or error, and whether it is wrong.
export function useField() {
  const field = useContext(FieldContext)
  if (!field) return {}
  return {
    id: field.id,
    'aria-describedby': field.describedBy,
    'aria-invalid': field.invalid || undefined,
  }
}

// One setting of a page: what it is and how it is doing at the left, its control at the right with a
// note or an error under it. Same ids as Field.
export function SettingRow({
  label,
  detail,
  fact,
  note,
  error,
  action,
  width,
  children,
}: {
  label: string
  detail: string
  fact?: ReactNode
  note?: string
  error?: string
  action?: ReactNode // a button beside the control
  width: string
  children: ReactNode
}) {
  const id = useId()
  const under = error ?? note
  return (
    <FieldContext
      value={{
        id,
        describedBy: `${id}-detail${under ? ` ${id}-note` : ''}`,
        invalid: Boolean(error),
      }}
    >
      <div className="flex min-h-[72px] flex-wrap items-center justify-between gap-x-4 gap-y-3 px-4 py-3 not-last:border-b">
        <div className="flex min-w-0 flex-[1_1_220px] flex-col items-start gap-1">
          <label htmlFor={id} className="text-sm font-medium">
            {label}
          </label>
          <p id={`${id}-detail`} className="text-xs text-muted-foreground">
            {detail}
          </p>
          {fact}
        </div>
        <div
          className={cn(
            'grid gap-x-2 gap-y-1',
            action ? 'grid-cols-[minmax(0,1fr)_auto] items-center' : 'grid-cols-[minmax(0,1fr)]',
            width,
          )}
        >
          {children}
          {action}
          {under && (
            <p
              id={`${id}-note`}
              className={cn(
                'text-xs',
                action && 'col-span-2',
                error ? 'text-status-5xx-text' : 'text-muted-foreground',
              )}
            >
              {under}
            </p>
          )}
        </div>
      </div>
    </FieldContext>
  )
}

// A label above a control, with a hint or an error below it. They are joined by ids and the label does
// not wrap the control, so a click on the hint does not press a button.
export function Field({
  label,
  hint,
  error,
  children,
  className,
}: {
  label: string
  hint?: ReactNode
  error?: string
  children: ReactNode
  className?: string
}) {
  const id = useId()
  const note = error ?? hint
  return (
    <FieldContext
      value={{ id, describedBy: note ? `${id}-note` : undefined, invalid: Boolean(error) }}
    >
      <div className={cn('flex min-w-0 flex-col gap-1.5', className)}>
        <label htmlFor={id} className="w-fit text-xs text-muted-foreground">
          {label}
        </label>
        {children}
        {note && (
          <p
            id={`${id}-note`}
            className={cn('text-xs', error ? 'text-status-5xx-text' : 'text-muted-foreground')}
          >
            {note}
          </p>
        )}
      </div>
    </FieldContext>
  )
}
