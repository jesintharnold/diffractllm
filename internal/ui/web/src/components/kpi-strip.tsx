import { ArrowDown, ArrowUp, TriangleAlert } from 'lucide-react'
import { Card } from '@/components/card'
import { Skeleton } from '@/components/ui/skeleton'
import { cn } from '@/lib/utils'

export interface KpiChange {
  up: boolean
  text: string // "12.4%"
  tone: 'good' | 'bad' | 'neutral'
}

export interface Kpi {
  label: string
  value?: string // undefined shows a dash
  change?: KpiChange
  detail?: string
  warn?: string // what is wrong with the value, for a screen reader: "Needs attention"
}

const TONE = {
  good: 'text-status-2xx-text',
  bad: 'text-status-5xx-text',
  neutral: 'text-muted-foreground',
}

// The key numbers of a page in one card. It follows the width of the card and not of the window:
// two columns on a phone, three on a tablet, all in one row beside the sidebar.
export function KpiStrip({
  label,
  items,
  loading,
  stale,
}: {
  label: string
  items: Kpi[]
  loading?: boolean
  stale?: boolean // numbers of the range before, while the new ones load
}) {
  return (
    <Card aria-label={label} aria-busy={loading ?? stale} className="@container">
      <dl
        className={cn(
          'grid grid-cols-2 gap-y-4 py-3.5 transition-opacity duration-200 @min-[560px]:grid-cols-3 @min-[860px]:auto-cols-fr @min-[860px]:grid-flow-col @min-[860px]:grid-cols-none',
          stale && 'opacity-60',
        )}
      >
        {items.map((kpi) => (
          <div
            key={kpi.label}
            className="relative flex min-w-0 flex-col gap-1 px-4 last:odd:col-span-2 @min-[560px]:last:odd:col-span-1 @min-[860px]:px-5 @min-[860px]:not-first:before:absolute @min-[860px]:not-first:before:inset-y-1.5 @min-[860px]:not-first:before:left-0 @min-[860px]:not-first:before:w-px @min-[860px]:not-first:before:bg-border"
          >
            <dt className="text-sm leading-[17px] text-muted-foreground">{kpi.label}</dt>
            <dd className="flex min-w-0 flex-col gap-1">
              {loading ? (
                <>
                  <Skeleton className="my-[3px] h-6 w-24" />
                  <Skeleton className="my-0.5 h-3 w-20" />
                </>
              ) : (
                <>
                  <span className="flex flex-wrap items-baseline gap-x-2">
                    <span className="text-[22px] leading-[30px] font-semibold wrap-anywhere tracking-[-0.01em] tabular-nums @min-[1120px]:text-[26px]">
                      {kpi.value ?? '–'}
                    </span>
                    {kpi.warn && (
                      <TriangleAlert
                        className="size-4 self-center text-warning"
                        aria-label={kpi.warn}
                      />
                    )}
                    {kpi.change && (
                      <span
                        className={cn(
                          'flex items-center gap-0.5 text-xs tabular-nums',
                          TONE[kpi.change.tone],
                        )}
                      >
                        {kpi.change.up ? (
                          <ArrowUp className="size-3" aria-label="up" />
                        ) : (
                          <ArrowDown className="size-3" aria-label="down" />
                        )}
                        {kpi.change.text}
                      </span>
                    )}
                  </span>
                  <span className="min-h-4 truncate text-xs text-muted-foreground tabular-nums">
                    {kpi.detail}
                  </span>
                </>
              )}
            </dd>
          </div>
        ))}
      </dl>
    </Card>
  )
}
