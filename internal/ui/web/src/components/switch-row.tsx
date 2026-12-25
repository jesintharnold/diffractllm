import { useId } from 'react'
import { Switch } from '@/components/ui/switch'

// One setting that is on or off, with what it does, in a box of its own.
export function SwitchRow({
  title,
  detail,
  checked,
  onChange,
}: {
  title: string
  detail: string
  checked: boolean
  onChange: (next: boolean) => void
}) {
  const id = useId()
  return (
    <div className="flex items-center gap-3 rounded-lg border bg-secondary px-3.5 py-2.5">
      <div className="flex min-w-0 flex-1 flex-col gap-0.5">
        <label htmlFor={id} className="w-fit text-sm font-medium">
          {title}
        </label>
        <span id={`${id}-note`} className="text-xs text-muted-foreground">
          {detail}
        </span>
      </div>
      <Switch
        id={id}
        checked={checked}
        onCheckedChange={onChange}
        aria-describedby={`${id}-note`}
      />
    </div>
  )
}
