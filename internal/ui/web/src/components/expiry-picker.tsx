import { addDays } from 'date-fns'
import { Calendar as CalendarIcon, ChevronDown } from 'lucide-react'
import { useState } from 'react'
import { Button } from '@/components/ui/button'
import { Calendar } from '@/components/ui/calendar'
import { useField } from '@/components/ui/field'
import { Input, controlBox, controlFocus } from '@/components/ui/input'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { DAY_END, atTime, expiryField, expiryOn, isHHmm, timeOf } from '@/lib/expiry'
import { useTimezone, utcToZoned } from '@/lib/timezone'
import { cn } from '@/lib/utils'

const PRESETS = [
  { label: '30 days', days: 30 },
  { label: '90 days', days: 90 },
  { label: '180 days', days: 180 },
  { label: '1 year', days: 365 },
]

// The moment something stops working, in the display zone: a day from the calendar or a preset, at a
// time that starts at 23:59. Null never expires. Picking a day closes it; a new time applies at once.
export function ExpiryPicker({
  value,
  onChange,
  compact,
  disabled,
  label = 'Expires',
}: {
  value: Date | null
  onChange: (next: Date | null) => void
  compact?: boolean // a small button for a list of facts, not a form field
  disabled?: boolean
  label?: string // names the button where no field label does
}) {
  const field = useField()
  const [open, setOpen] = useState(false)
  const [time, setTime] = useState(DAY_END)
  const now = new Date()
  const { zone } = useTimezone()
  // The calendar works in plain days: the ones these instants fall on in the display zone.
  const today = utcToZoned(now, zone).day
  const day = value ? utcToZoned(value, zone).day : undefined
  const clock = isHHmm(time) ? time : DAY_END // half-typed: the end of the day
  const wrong =
    (time.length === 5 && !isHHmm(time)) ||
    (day !== undefined && isHHmm(time) && atTime(day, time, zone) <= now)
  const text = value ? expiryField(value, zone, now) : 'Never'
  const pick = (next: Date | null) => {
    onChange(next)
    setOpen(false)
  }

  return (
    <Popover
      open={open}
      onOpenChange={(next) => {
        if (next) setTime(value ? timeOf(value, zone) : DAY_END)
        setOpen(next)
      }}
    >
      <PopoverTrigger
        type="button"
        disabled={disabled}
        {...field}
        aria-label={field.id ? undefined : `${label}: ${text}`}
        className={cn(controlBox, controlFocus, compact && 'h-8 w-auto rounded-lg px-2.5 text-xs')}
      >
        <CalendarIcon className="size-3.5 shrink-0 text-muted-foreground" aria-hidden />
        <span className="flex-1 truncate text-left">{text}</span>
        <ChevronDown className="size-3.5 shrink-0 text-muted-foreground" aria-hidden />
      </PopoverTrigger>
      <PopoverContent align={compact ? 'end' : 'start'} className="w-auto gap-0 p-0">
        <div className="grid grid-cols-4 gap-1.5 border-b p-3">
          {PRESETS.map((p) => (
            <Button
              key={p.days}
              type="button"
              variant="outline"
              size="sm"
              onClick={() => {
                pick(expiryOn(addDays(today, p.days), DAY_END, zone))
              }}
            >
              {p.label}
            </Button>
          ))}
        </div>
        <Calendar
          mode="single"
          selected={day}
          defaultMonth={day ?? today}
          today={today}
          disabled={{ before: today }}
          onSelect={(d) => {
            if (d) pick(expiryOn(d, clock, zone))
          }}
          className="mx-auto p-3 [--cell-size:--spacing(8)]"
        />
        <div className="flex items-center justify-between gap-3 border-t px-3 py-2.5 text-xs">
          <label className="flex items-center gap-2 text-muted-foreground">
            Expires at
            <Input
              id={undefined}
              aria-describedby={undefined}
              value={time}
              inputMode="numeric"
              maxLength={5}
              placeholder={DAY_END}
              aria-invalid={wrong}
              onChange={(e) => {
                const next = e.target.value
                setTime(next)
                if (!day || !isHHmm(next)) return
                const at = atTime(day, next, zone)
                if (at > new Date()) onChange(at)
              }}
              className="h-8 w-18 px-2 font-mono text-xs text-foreground"
            />
          </label>
          <Button
            type="button"
            variant="ghost"
            size="sm"
            onClick={() => {
              pick(null)
            }}
          >
            Never expires
          </Button>
        </div>
      </PopoverContent>
    </Popover>
  )
}
