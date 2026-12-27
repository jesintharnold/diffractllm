import type { ReactNode } from 'react'
import { statusReason, statusTone, type Tone } from '@/lib/http-status'
import { cn } from '@/lib/utils'

const TONES: Record<Tone, string> = {
  good: 'bg-status-2xx-tint text-status-2xx-text',
  warn: 'bg-status-4xx-tint text-status-4xx-text',
  bad: 'bg-status-5xx-tint text-status-5xx-text',
  neutral: 'bg-tint-neutral text-muted-foreground',
}

// A state in a word or a number. The text carries the meaning; the colour only repeats it.
export function StatusPill({
  tone,
  children,
  className,
}: {
  tone: Tone
  children: ReactNode
  className?: string
}) {
  return (
    <span
      className={cn(
        'inline-flex h-[22px] items-center rounded-sm px-2 text-xs font-semibold whitespace-nowrap',
        TONES[tone],
        className,
      )}
    >
      {children}
    </span>
  )
}

const TEXT_TONES: Record<Tone, string> = {
  good: 'text-status-2xx-text',
  warn: 'text-status-4xx-text',
  bad: 'text-status-5xx-text',
  neutral: 'text-muted-foreground',
}

export function StatusText({
  tone,
  children,
  className,
}: {
  tone: Tone
  children: ReactNode
  className?: string
}) {
  return <span className={cn(TEXT_TONES[tone], className)}>{children}</span>
}

// "200", or "429 Rate limited": a code that is not a success also says what it means.
export function HttpStatus({ code }: { code: number }) {
  const tone = statusTone(code)
  return (
    <span className="inline-flex min-w-0 items-center gap-2">
      <StatusPill tone={tone} className="font-mono">
        {code}
      </StatusPill>
      {tone !== 'good' && (
        <StatusText tone={tone} className="hidden truncate text-xs @min-[1000px]:inline">
          {statusReason(code)}
        </StatusText>
      )}
    </span>
  )
}
