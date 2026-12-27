import { ChevronRight } from 'lucide-react'
import { Fragment, useState, type ReactNode } from 'react'
import { Link } from 'react-router'
import { InlineAlert } from '@/components/inline-alert'
import { Skeleton } from '@/components/ui/skeleton'
import { cn } from '@/lib/utils'

export interface Column<T> {
  key: string
  label: string
  width: string // a class such as w-[128px]; spare room is shared in proportion
  align?: 'right'
  priority?: 1 | 2 | 3 // 1 always, 2 from a tablet, 3 from a laptop; 1 when left out
  control?: boolean // holds a switch or a button, which must stay above the link of the row
  cell: (row: T) => ReactNode
  total?: ReactNode // the value in the last row, "Total"
}

// Follows the width of the card (a container query), not of the window.
const SHOWN = { 1: '', 2: 'hidden @min-[640px]:table-cell', 3: 'hidden @min-[1000px]:table-cell' }
const HEIGHT = { sm: 'h-11', md: 'h-12', lg: 'h-[58px]' }

// What a list needs to know about its request; a TanStack query fits as it is.
interface Failure {
  error: Error | null
  isFetching: boolean
  refetch: () => unknown
}

// Every list of the console. Loading, empty, failed and stale look the same everywhere. A row opens
// through a real link (or a button, for a panel) in its first cell, so Ctrl+click and the keyboard work.
export function DataTable<T>({
  label,
  columns,
  rows,
  rowKey,
  rowHref,
  onRow,
  expand,
  rowLabel,
  linkState,
  dim,
  height = 'sm',
  chevron,
  loading,
  loadingRows = 10,
  stale,
  failure,
  empty,
}: {
  label: string
  columns: Column<T>[]
  rows: T[]
  rowKey: (row: T) => string
  rowHref?: (row: T) => string
  onRow?: (row: T) => void // opens a panel instead of a page
  expand?: (row: T) => ReactNode
  rowLabel?: (row: T) => string // what the row opens, for a screen reader
  linkState?: unknown
  dim?: (row: T) => boolean // quiet text: something that is turned off
  height?: keyof typeof HEIGHT
  chevron?: boolean // an arrow at the end of each row
  loading?: boolean
  loadingRows?: number
  stale?: boolean
  failure?: Failure
  empty: ReactNode
}) {
  const cellClass = (c: Column<T>) =>
    cn(
      'px-2 first:pl-[18px] last:pr-[18px]',
      SHOWN[c.priority ?? 1],
      c.align === 'right' && 'text-right',
    )
  const [open, setOpen] = useState<ReadonlySet<string>>(new Set())
  const opens = rowHref ?? onRow ?? expand
  const cover =
    'outline-none after:absolute after:inset-0 focus-visible:after:ring-2 focus-visible:after:ring-ring focus-visible:after:ring-inset'
  const span = columns.length + (chevron ? 1 : 0)
  const totals = columns.some((c) => c.total !== undefined)

  const first = (row: T, content: ReactNode) => {
    if (rowHref) {
      return (
        <Link to={rowHref(row)} state={linkState} aria-label={rowLabel?.(row)} className={cover}>
          {content}
        </Link>
      )
    }
    if (expand) {
      const key = rowKey(row)
      return (
        <button
          type="button"
          aria-expanded={open.has(key)}
          className={cn('flex max-w-full items-center gap-3 text-left', cover)}
          onClick={() => {
            const next = new Set(open)
            if (!next.delete(key)) next.add(key)
            setOpen(next)
          }}
        >
          <ChevronRight
            className={cn(
              'size-4 shrink-0 text-muted-foreground transition-transform duration-200 motion-reduce:transition-none',
              open.has(key) && 'rotate-90',
            )}
            aria-hidden
          />
          <span className="truncate">{content}</span>
        </button>
      )
    }
    if (!onRow) return content
    return (
      <button
        type="button"
        aria-label={rowLabel?.(row)}
        className={cn('max-w-full truncate text-left', cover)}
        onClick={() => {
          onRow(row)
        }}
      >
        {content}
      </button>
    )
  }

  return (
    <div className="@container overflow-x-auto" aria-busy={loading === true || stale === true}>
      <table className="w-full table-fixed border-collapse text-sm">
        <caption className="sr-only">{label}</caption>
        <thead className="border-y bg-secondary in-[.list-card]:border-t-0">
          <tr>
            {columns.map((c) => (
              <th
                key={c.key}
                scope="col"
                className={cn(
                  'h-9 truncate text-left text-2xs font-semibold tracking-[0.06em] text-muted-foreground uppercase',
                  cellClass(c),
                  c.width,
                )}
              >
                {c.label}
              </th>
            ))}
            {chevron && <td className="w-10" />}
          </tr>
        </thead>
        <tbody className={cn('divide-y transition-opacity duration-200', stale && 'opacity-60')}>
          {loading ? (
            Array.from({ length: loadingRows }, (_, i) => (
              <tr key={i} className={HEIGHT[height]}>
                {columns.map((c) => (
                  <td key={c.key} className={cellClass(c)}>
                    <Skeleton className={cn('h-3 w-3/5', c.align === 'right' && 'ml-auto')} />
                  </td>
                ))}
                {chevron && <td />}
              </tr>
            ))
          ) : failure?.error && rows.length === 0 ? (
            <tr>
              <td colSpan={span} className="p-4">
                <InlineAlert
                  tone="bad"
                  title="This list did not load"
                  retrying={failure.isFetching}
                  onRetry={() => void failure.refetch()}
                >
                  {failure.error.message}
                </InlineAlert>
              </td>
            </tr>
          ) : rows.length === 0 ? (
            <tr>
              <td colSpan={span}>{empty}</td>
            </tr>
          ) : (
            rows.map((row) => (
              <Fragment key={rowKey(row)}>
                <tr
                  className={cn(
                    'relative',
                    expand && open.has(rowKey(row)) && 'border-b-0 bg-nav-selected font-medium',
                    HEIGHT[height],
                    opens && 'transition-colors hover:bg-nav-selected',
                    dim?.(row) && 'text-muted-foreground',
                  )}
                >
                  {columns.map((c, i) => (
                    <td
                      key={c.key}
                      className={cn('truncate', cellClass(c), c.control && 'relative z-1')}
                    >
                      {i === 0 ? first(row, c.cell(row)) : c.cell(row)}
                    </td>
                  ))}
                  {chevron && (
                    <td className="pr-[18px] text-right">
                      <ChevronRight className="ml-auto size-4 text-muted-foreground" aria-hidden />
                    </td>
                  )}
                </tr>
                {expand && open.has(rowKey(row)) && (
                  <tr>
                    {/* One cell as wide as the table: a colSpan would count the hidden columns too. */}
                    <td className="p-0">
                      <div className="w-[100cqw] bg-nav-selected">{expand(row)}</div>
                    </td>
                  </tr>
                )}
              </Fragment>
            ))
          )}
        </tbody>
        {totals && (loading === true || rows.length > 0) && (
          <tfoot className="border-t bg-secondary font-semibold">
            <tr className={HEIGHT[height]}>
              {columns.map((c) => (
                <td key={c.key} className={cellClass(c)}>
                  {loading && c.align ? <Skeleton className="ml-auto h-3 w-3/5" /> : c.total}
                </td>
              ))}
              {chevron && <td />}
            </tr>
          </tfoot>
        )}
      </table>
    </div>
  )
}
