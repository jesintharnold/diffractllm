import { useState } from 'react'
import { Switch } from '@/components/ui/switch'
import { useSave } from '@/lib/use-save'

// The switch that turns one thing on or off at once. It shows the new state while the write runs, and
// goes back when the write fails.
export function OnSwitch({
  name,
  on,
  onToggle,
}: {
  name: string
  on: boolean
  onToggle: (next: boolean) => Promise<unknown>
}) {
  const { save, pending } = useSave(`${name} was not changed`)
  const [wanted, setWanted] = useState(on)
  return (
    <Switch
      checked={pending ? wanted : on}
      aria-busy={pending}
      aria-label={`${name} is on`}
      onCheckedChange={(next) => {
        setWanted(next)
        void save(() => onToggle(next), `${name} is ${next ? 'on' : 'off'}`)
      }}
    />
  )
}
