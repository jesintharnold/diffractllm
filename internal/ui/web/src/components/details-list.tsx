import type { ReactNode } from 'react'
import { Skeleton } from '@/components/ui/skeleton'

// Facts as a list of terms and values: the label at the left, the value at the right edge.
export function DetailsList({
  items,
  loading,
}: {
  items: readonly { label: string; value: ReactNode }[]
  loading?: boolean
}) {
  return (
    <dl className="flex flex-col gap-3 text-sm">
      {items.map(({ label, value }) => (
        <div key={label} className="flex min-h-5 items-center justify-between gap-4">
          <dt className="shrink-0 text-muted-foreground">{label}</dt>
          <dd
            className="min-w-0 truncate text-right font-medium tabular-nums"
            title={typeof value === 'string' ? value : undefined}
          >
            {loading ? <Skeleton className="h-2.5 w-20" /> : value}
          </dd>
        </div>
      ))}
    </dl>
  )
}
