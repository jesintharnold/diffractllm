import { CircleAlert, Info, TriangleAlert } from 'lucide-react'
import type { ReactNode } from 'react'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'

const TONES = {
  info: { icon: Info, border: 'border-info/50', text: 'text-info' },
  warn: { icon: TriangleAlert, border: 'border-warning/60', text: 'text-warning' },
  bad: { icon: CircleAlert, border: 'border-destructive/60', text: 'text-destructive' },
}

// One message in the page: what happened, what it means, and the way out.
export function InlineAlert({
  tone,
  title,
  children,
  onRetry,
  retrying,
  action,
  className,
}: {
  tone: keyof typeof TONES
  title: string
  children?: ReactNode
  onRetry?: () => void
  retrying?: boolean
  action?: ReactNode
  className?: string
}) {
  const { icon: Icon, border, text } = TONES[tone]
  return (
    <div
      role={tone === 'bad' ? 'alert' : 'status'}
      className={cn(
        'flex flex-wrap items-center gap-x-2.5 gap-y-1.5 rounded-xl border bg-card px-4 py-2.5 text-sm shadow-card',
        border,
        className,
      )}
    >
      <Icon className={cn('size-4 shrink-0', text)} aria-hidden />
      <span className="font-semibold">{title}</span>
      {children && (
        <span className="min-w-0 text-xs wrap-anywhere text-muted-foreground">{children}</span>
      )}
      {(onRetry ?? action) && (
        <span className="ml-auto">
          {onRetry ? (
            <Button size="sm" variant="outline" pending={retrying} onClick={onRetry}>
              Retry
            </Button>
          ) : (
            action
          )}
        </span>
      )}
    </div>
  )
}
