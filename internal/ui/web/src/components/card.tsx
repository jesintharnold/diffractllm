import type { ComponentProps, ReactNode } from 'react'
import { cn } from '@/lib/utils'

export function Card({ className, ...props }: ComponentProps<'section'>) {
  return (
    <section
      className={cn(
        'min-w-0 rounded-xl border bg-card text-card-foreground shadow-card',
        className,
      )}
      {...props}
    />
  )
}

// A card that holds one list from edge to edge, with or without a title line above it.
export function ListCard({ className, ...props }: ComponentProps<'section'>) {
  return <Card className={cn('list-card overflow-hidden', className)} {...props} />
}

// The first line of a card: its title, a quiet note, and its controls on the right.
export function CardHeader({
  title,
  note,
  children,
  className,
}: {
  title: string
  note?: ReactNode
  children?: ReactNode
  className?: string
}) {
  return (
    <header className={cn('flex min-h-[30px] flex-wrap items-center gap-x-3 gap-y-2', className)}>
      <h2 className="text-md font-semibold">{title}</h2>
      {note && <span className="text-xs text-muted-foreground">{note}</span>}
      {children && (
        <div className="ml-auto flex flex-wrap items-center justify-end gap-2">{children}</div>
      )}
    </header>
  )
}
