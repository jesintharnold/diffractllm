import { ArrowRight, TriangleAlert } from 'lucide-react'
import { useState, type ReactNode } from 'react'
import { Link } from 'react-router'
import { cn } from '@/lib/utils'

export interface AttentionItem {
  id: string
  title: string
  detail: string
  action: string // "Review budget"
  to?: string // nothing to open when left out
}

const FIRST = 3

// What a person has to act on, most urgent first. With nothing to report it is not on the page. A page
// about one kind of thing passes its `icon`: the card then has a title line and two lines per item.
export function NeedsAttention({
  items,
  icon,
}: {
  items: AttentionItem[]
  icon?: (item: AttentionItem) => ReactNode
}) {
  const [all, setAll] = useState(false)
  if (items.length === 0) return null
  const rest = items.length - FIRST

  return (
    <section
      aria-label="Needs attention"
      className="overflow-hidden rounded-xl border border-warning bg-card shadow-card"
    >
      {icon && (
        <h2 className="flex h-10 items-center gap-2.5 border-b px-4 text-sm font-semibold">
          <TriangleAlert className="size-3.5 text-warning" aria-hidden />
          Needs attention
        </h2>
      )}
      <ul className="divide-y">
        {(all ? items : items.slice(0, FIRST)).map((item) => (
          <li
            key={item.id}
            className={cn(
              'relative flex items-start gap-2.5 px-4 py-3 transition-colors hover:bg-nav-selected',
              icon
                ? 'min-h-[54px] items-center gap-3 py-2'
                : 'lg:min-h-[42px] lg:items-center lg:py-2',
            )}
          >
            {icon ? (
              <span className="grid size-5 shrink-0 place-items-center text-muted-foreground">
                {icon(item)}
              </span>
            ) : (
              <TriangleAlert className="mt-0.5 size-4 shrink-0 text-warning lg:mt-0" aria-hidden />
            )}
            <div
              className={cn(
                'flex min-w-0 flex-1 flex-col gap-0.5',
                !icon && 'lg:flex-row lg:items-baseline lg:gap-2.5',
              )}
            >
              <span className="text-sm font-semibold wrap-anywhere lg:shrink-0">{item.title}</span>
              <span className={cn('min-w-0 text-xs text-muted-foreground', !icon && 'lg:truncate')}>
                {item.detail}
              </span>
            </div>
            {item.to && (
              <Link
                to={item.to}
                aria-label={`${item.action}: ${item.title}`}
                className="flex shrink-0 items-center gap-1.5 text-xs font-medium outline-none after:absolute after:inset-0 focus-visible:after:ring-2 focus-visible:after:ring-ring focus-visible:after:ring-inset"
              >
                <span className="hidden sm:inline">{item.action}</span>
                <ArrowRight className="size-3.5" aria-hidden />
              </Link>
            )}
          </li>
        ))}
      </ul>
      {rest > 0 && (
        <button
          type="button"
          aria-expanded={all}
          onClick={() => {
            setAll(!all)
          }}
          className="w-full border-t py-2 text-xs font-medium text-muted-foreground outline-none hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset"
        >
          {all ? 'Show fewer' : `Show ${String(rest)} more`}
        </button>
      )}
    </section>
  )
}
