import { ChevronLeft, ChevronRight } from 'lucide-react'
import type { ReactNode } from 'react'
import { Button } from '@/components/ui/button'
import { formatCount } from '@/lib/format'

// The last line of a list card: what is shown, and something at the right edge.
export function CardFooter({ children, end }: { children: ReactNode; end?: ReactNode }) {
  return (
    <footer className="flex min-h-12 flex-wrap items-center justify-between gap-x-4 gap-y-1 border-t px-[18px] py-2 text-xs text-muted-foreground">
      <span className="tabular-nums">{children}</span>
      {end}
    </footer>
  )
}

// "11–20 of 121 models" and the page buttons. Pages start at 1; one page has no buttons.
export function Pager({
  page,
  size,
  total,
  noun,
  onPage,
}: {
  page: number
  size: number
  total: number
  noun: string // "models"
  onPage: (page: number) => void
}) {
  const pages = Math.max(1, Math.ceil(total / size))
  if (pages === 1) return <CardFooter>{`${formatCount(total)} ${noun}`}</CardFooter>
  const first = (page - 1) * size + 1
  return (
    <CardFooter
      end={
        <div className="flex items-center gap-2.5">
          <Button
            variant="outline"
            size="icon-sm"
            aria-label="Previous page"
            disabled={page <= 1}
            onClick={() => {
              onPage(page - 1)
            }}
          >
            <ChevronLeft />
          </Button>
          <span className="text-foreground tabular-nums">
            {formatCount(page)} of {formatCount(pages)}
          </span>
          <Button
            variant="outline"
            size="icon-sm"
            aria-label="Next page"
            disabled={page >= pages}
            onClick={() => {
              onPage(page + 1)
            }}
          >
            <ChevronRight />
          </Button>
        </div>
      }
    >
      {`${formatCount(first)}–${formatCount(Math.min(first + size - 1, total))} of ${formatCount(total)} ${noun}`}
    </CardFooter>
  )
}
