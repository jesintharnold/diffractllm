import { Swatch } from '@/components/swatch'

export interface TooltipRow {
  key: string
  color?: string // the mark it belongs to
  code?: string // an HTTP status, before its name
  label: string
  value: string
}

// What a chart says about the point under the pointer. Every chart uses it.
export function ChartTooltip({
  title,
  rows,
  total,
  hint,
}: {
  title: string
  rows: TooltipRow[]
  total?: { label: string; value: string }
  hint?: string
}) {
  return (
    <div className="flex w-[220px] flex-col gap-2 rounded-xl border border-tag-edge bg-background p-3 text-xs shadow-menu">
      <span className="font-semibold">{title}</span>
      {rows.map((r) => (
        <span key={r.key} className="flex items-center gap-2">
          {r.color && <Swatch color={r.color} />}
          {r.code && <span className="font-mono">{r.code}</span>}
          <span className="min-w-0 flex-1 truncate text-muted-foreground">{r.label}</span>
          <span className="font-mono">{r.value}</span>
        </span>
      ))}
      {total && (
        <span className="flex justify-between border-t pt-2 font-semibold">
          {total.label} <span className="font-mono">{total.value}</span>
        </span>
      )}
      {hint && <span className="text-2xs text-muted-foreground">{hint}</span>}
    </div>
  )
}
