import type { LucideIcon } from 'lucide-react'
import type { ReactNode } from 'react'

// A list or a page with nothing in it: why it is empty, and one thing to do about it.
export function EmptyState({
  icon: Icon,
  title,
  children,
  action,
}: {
  icon?: LucideIcon
  title: string
  children?: ReactNode
  action?: ReactNode
}) {
  return (
    <div className="flex flex-col items-center min-h-75 justify-center gap-2 px-6 py-12 text-center whitespace-normal">
      {Icon && (
        <Icon className="mb-1 size-6 text-muted-foreground" strokeWidth={1.75} aria-hidden />
      )}
      <p className="text-md font-semibold">{title}</p>
      {children && <div className="max-w-lg text-sm text-muted-foreground">{children}</div>}
      {action && <div className="mt-2">{action}</div>}
    </div>
  )
}
