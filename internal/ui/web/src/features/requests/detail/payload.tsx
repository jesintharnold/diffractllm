import { Eye, EyeOff } from 'lucide-react'
import { useRef, useState } from 'react'
import { Card, CardHeader } from '@/components/card'
import { CopyButton } from '@/components/copy-button'
import { InlineAlert } from '@/components/inline-alert'
import { Segmented } from '@/components/segmented'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { isNotFound, useRequestPayload, type RequestDetail } from '@/features/requests/api'
import { isKept, pretty, size } from '@/features/requests/detail/content'

const SIDES = [
  { value: 'client_request', label: 'Request' },
  { value: 'client_response', label: 'Response' },
] as const

export function PayloadError({
  title,
  payload,
}: {
  title: string
  payload: ReturnType<typeof useRequestPayload>
}) {
  return isNotFound(payload.error) ? (
    <p className="text-sm text-muted-foreground">
      The bodies were deleted when their time to keep them ended.
    </p>
  ) : (
    <InlineAlert
      tone="bad"
      title={title}
      retrying={payload.isFetching}
      onRetry={() => void payload.refetch()}
    >
      {payload.error?.message}
    </InlineAlert>
  )
}

function Bodies({ detail }: { detail: RequestDetail }) {
  const payload = useRequestPayload(detail.id, true)
  const [side, setSide] = useState<(typeof SIDES)[number]['value']>('client_request')
  const code = useRef<HTMLPreElement>(null)

  if (payload.isPending) return <Skeleton className="h-40 w-full" />
  if (payload.isError) return <PayloadError title="The payload did not load" payload={payload} />
  // A body is JSON when the gateway could parse it, and the raw text when it could not.
  const body = payload.data[side]
  const text = body === undefined || body === null ? undefined : pretty(body)
  return (
    <>
      <div className="flex flex-wrap items-center gap-2">
        <Segmented label="Body" value={side} options={SIDES} onChange={setSide} />
        {text !== undefined && (
          <>
            <CopyButton label="Copy body" of={() => code.current} />
            <span className="ml-auto text-xs text-muted-foreground">
              {size(text)}
              {detail.payload_state === 'truncated' && ', long texts are shortened'}
            </span>
          </>
        )}
      </div>
      {text === undefined ? (
        <p className="text-sm text-muted-foreground">This body was not kept.</p>
      ) : (
        <pre
          ref={code}
          tabIndex={0}
          className="max-h-[420px] overflow-auto rounded-lg border bg-secondary p-3.5 font-mono text-xs leading-[18px] wrap-anywhere whitespace-pre-wrap outline-none focus-visible:ring-2 focus-visible:ring-ring"
        >
          {text}
        </pre>
      )}
    </>
  )
}

// The whole bodies, as they were sent.
export function PayloadCard({ detail }: { detail: RequestDetail }) {
  const [open, setOpen] = useState(false)
  const kept = isKept(detail)
  return (
    <Card className="flex flex-col gap-3.5 p-[18px]">
      <div className="flex flex-wrap items-center gap-x-4 gap-y-3">
        <div className="min-w-0 flex-[1_1_240px]">
          <CardHeader title="Payload" className="min-h-6" />
          <p className="text-xs text-muted-foreground">
            {kept
              ? 'Request and response bodies. They can contain customer data.'
              : 'No bodies were kept for this request.'}
          </p>
        </div>
        {kept && (
          <Button
            variant="outline"
            aria-expanded={open}
            onClick={() => {
              setOpen(!open)
            }}
          >
            {open ? <EyeOff /> : <Eye />}
            {open ? 'Hide payload' : 'Show payload'}
          </Button>
        )}
      </div>
      {open && <Bodies detail={detail} />}
    </Card>
  )
}
