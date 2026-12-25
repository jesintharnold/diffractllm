import { CircleAlert, TriangleAlert } from 'lucide-react'
import type { ReactNode } from 'react'
import { Skeleton } from '@/components/ui/skeleton'
import type { JobStats } from '@/features/system/api'
import { formatCount } from '@/lib/format'
import { ago } from '@/lib/relative-time'
import { formatInZone, useTimezone } from '@/lib/timezone'

const TONES = {
  plain: '',
  warn: 'text-status-4xx-text',
  bad: 'text-status-5xx-text',
}

function Fact({ tone = 'plain', children }: { tone?: keyof typeof TONES; children: ReactNode }) {
  const Icon = tone === 'bad' ? CircleAlert : tone === 'warn' ? TriangleAlert : null
  return (
    <span className={`flex items-center gap-1.5 text-xs ${TONES[tone]}`}>
      {Icon && <Icon className="size-3.5 shrink-0" aria-hidden />}
      <span className="min-w-0 wrap-anywhere">{children}</span>
    </span>
  )
}

// The last run of a background job: "6 s ago, 5 keys loaded", or since when it fails and why.
// `daily` says when it ran by the clock, for a job that runs once a day.
export function JobFact({
  job,
  did,
  daily,
  loading,
}: {
  job: JobStats | undefined
  did: (detail: Record<string, number>) => string
  daily?: boolean
  loading: boolean
}) {
  const { zone } = useTimezone()
  if (loading) return <Skeleton className="mt-1 h-2.5 w-28" />
  if (!job) return null
  const clock = (at: string) => {
    const day = (d: Date) => formatInZone(d, zone, 'MMM d')
    const when = new Date(at)
    return `${day(when) === day(new Date()) ? 'Today' : day(when)} ${formatInZone(when, zone, 'HH:mm')}`
  }
  if (job.last_error) {
    return (
      <Fact tone="bad">
        {job.last_success_at ? `Failing since ${clock(job.last_success_at)}` : 'Failing'},{' '}
        {job.last_error}
      </Fact>
    )
  }
  if (!job.last_run_at) return <Fact>Not run since the start</Fact>
  return (
    <Fact>
      {daily ? clock(job.last_run_at) : ago(job.last_run_at)}, {did(job.last_detail ?? {})}
    </Fact>
  )
}

// What a full buffer cost: "1 waiting, none dropped", or how many were lost.
export function DroppedFact({
  job,
  dropped,
  waiting,
  loading,
}: {
  job: JobStats | undefined
  dropped: (detail: Record<string, number>) => number
  waiting?: string // the detail that counts what waits
  loading: boolean
}) {
  if (loading) return <Skeleton className="mt-1 h-2.5 w-28" />
  if (!job?.last_detail) return null
  const lost = dropped(job.last_detail)
  if (lost > 0) return <Fact tone="warn">{formatCount(lost)} dropped since start</Fact>
  return (
    <Fact>
      {waiting
        ? `${formatCount(job.last_detail[waiting] ?? 0)} waiting, none dropped`
        : 'None dropped since start'}
    </Fact>
  )
}
