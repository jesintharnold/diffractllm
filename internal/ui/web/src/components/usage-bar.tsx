import { cn } from '@/lib/utils'

const FILL = { ok: 'bg-foreground', near: 'bg-warning', reached: 'bg-destructive' }

// How much of a limit is used, as a thin bar. The number stands next to it in text.
export function UsageBar({
  ratio,
  state,
  label,
  className,
}: {
  ratio: number
  state: keyof typeof FILL
  label: string
  className?: string
}) {
  const percent = Math.min(Math.max(ratio, 0), 1) * 100
  return (
    <span
      role="meter"
      aria-label={label}
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={Math.round(percent)}
      className={cn('block h-1 overflow-hidden rounded-full bg-hover-band', className)}
    >
      <span
        className={cn('block h-full rounded-full', FILL[state])}
        style={{ width: `${String(percent)}%` }}
      />
    </span>
  )
}
