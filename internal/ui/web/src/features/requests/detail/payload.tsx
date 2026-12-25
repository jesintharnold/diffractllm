import { Eye, EyeOff } from 'lucide-react'
import { useRef, useState } from 'react'
import { Card, CardHeader } from '@/components/card'
import { CopyButton } from '@/components/copy-button'
import { InlineAlert } from '@/components/inline-alert'
import { Segmented } from '@/components/segmented'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { isNotFound, useRequestPayload, type RequestDetail } from '@/features/requests/api'

const SIDES = [
  { value: 'client_request', label: 'Request' },
  { value: 'client_response', label: 'Response' },
] as const

const size = (bytes: number) =>
  bytes < 1024 ? `${String(bytes)} B` : `${(bytes / 1024).toFixed(1)} KB`

function Bodies({ detail }: { detail: RequestDetail }) {
  const payload = useRequestPayload(detail.id, true)
  const [side, setSide] = useState<(typeof SIDES)[number]['value']>('client_request')
  const code = useRef<HTMLPreElement>(null)

  if (payload.isPending) return <Skeleton className="h-40 w-full" />
  if (payload.isError) {
    return isNotFound(payload.error) ? (
      <p className="text-sm text-muted-foreground">
        The bodies were deleted when their time to keep them ended.
      </p>
    ) : (
      <InlineAlert
        tone="bad"
        title="The payload did not load"
        retrying={payload.isFetching}
        onRetry={() => void payload.refetch()}
      >
        {payload.error.message}
      </InlineAlert>
    )
  }
  // A body is JSON when the gateway could parse it, and the raw text when it could not.
  const body = payload.data[side]
  const text =
    body === undefined || body === null
      ? undefined
      : typeof body === 'string'
        ? body
        : JSON.stringify(body, null, 2)
  return (
    <>
      <div className="flex flex-wrap items-center gap-2">
        <Segmented label="Body" value={side} options={SIDES} onChange={setSide} />
        {text !== undefined && (
          <>
            <CopyButton label="Copy body" of={() => code.current} />
            <span className="ml-auto text-xs text-muted-foreground">
              {size(new TextEncoder().encode(text).length)}
              {detail.payload_state === 'truncated' && ', cut at the largest size to keep'}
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

// The bodies load only when the admin asks for them: they can be large and hold customer data.
export function PayloadCard({ detail }: { detail: RequestDetail }) {
  const [open, setOpen] = useState(false)
  const kept = detail.payload_state !== 'none'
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
