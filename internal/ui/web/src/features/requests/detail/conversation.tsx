import { ChevronDown, ChevronRight } from 'lucide-react'
import { useRef, useState, type ReactNode } from 'react'
import { Link } from 'react-router'
import { Card, CardHeader } from '@/components/card'
import { CopyButton } from '@/components/copy-button'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { useRequestPayload, type RequestDetail } from '@/features/requests/api'
import { conversationOf, isKept } from '@/features/requests/detail/content'
import { PayloadError } from '@/features/requests/detail/payload'
import { cn } from '@/lib/utils'

function Message({
  title,
  note,
  text,
  children,
}: {
  title: string
  note?: string
  text?: string
  children?: ReactNode
}) {
  const shown = useRef<HTMLParagraphElement>(null)
  return (
    <section aria-label={title} className="min-w-0 rounded-lg border bg-background px-4 py-2.5">
      <header className="flex min-h-8 items-center gap-2 text-sm">
        <h3 className="font-medium">{title}</h3>
        {note && <span className="text-muted-foreground">{note}</span>}
        {text && (
          <span className="ml-auto">
            <CopyButton label={`Copy ${title.toLowerCase()}`} of={() => shown.current} />
          </span>
        )}
      </header>
      {text ? (
        <p
          ref={shown}
          tabIndex={0}
          className="max-h-60 overflow-auto rounded-sm pb-1 text-sm wrap-anywhere whitespace-pre-wrap outline-none focus-visible:ring-2 focus-visible:ring-ring"
        >
          {text}
        </p>
      ) : (
        <div className="pb-1 text-sm text-muted-foreground">{children}</div>
      )}
    </section>
  )
}

const asked = (n: number) =>
  `The model asked for ${n === 1 ? '1 tool' : `${String(n)} tools`} instead of answering.`

export function ConversationCard({ detail: d }: { detail: RequestDetail }) {
  const kept = isKept(d)
  const payload = useRequestPayload(d.id, kept)
  const [system, setSystem] = useState(false)
  const text = payload.data && conversationOf(payload.data)
  // With previous_response_id only the first request of the turn has the user message.
  const first = d.tool_calls?.[0]?.called_in ?? d.id
  const older = useRequestPayload(first, text?.prompt === '' && first !== d.id)
  const prompt = older.data ? conversationOf(older.data).prompt : text?.prompt
  const calls = d.tool_calls?.filter((c) => c.called_in === d.id && c.executor !== 'provider') ?? []
  return (
    <Card className="flex flex-col gap-3 p-[18px]">
      <CardHeader title="Prompt and answer">
        {!kept && (
          <Button variant="ghost" size="sm" asChild>
            <Link to="/observability/settings">
              Open settings
              <ChevronRight />
            </Link>
          </Button>
        )}
        {text?.system && (
          <Button
            variant="ghost"
            size="sm"
            aria-expanded={system}
            onClick={() => {
              setSystem(!system)
            }}
          >
            {system ? 'Hide system prompt' : 'Show system prompt'}
            <ChevronDown className={cn(system && 'rotate-180')} />
          </Button>
        )}
      </CardHeader>
      {!kept ? (
        <p className="text-sm text-muted-foreground">
          {d.payload_state === 'dropped'
            ? 'The prompt and answer were not kept, because too many bodies waited to be written.'
            : 'The prompt and answer were not kept for this request. Change what the gateway keeps in the Observability settings.'}
        </p>
      ) : payload.isError ? (
        <PayloadError title="The prompt and answer did not load" payload={payload} />
      ) : (
        <>
          {system && text && <Message title="System prompt" text={text.system} />}
          <div className="grid gap-3 lg:grid-cols-2">
            <Message title="Prompt" note="Latest user message" text={prompt}>
              {text && !older.isLoading ? (
                'This request has no user message.'
              ) : (
                <Skeleton className="my-1 h-4 w-3/4" />
              )}
            </Message>
            <Message
              title="Answer"
              note={text && !text.answer ? 'No text' : 'Final text'}
              text={text?.answer}
            >
              {!text ? (
                <Skeleton className="my-1 h-4 w-3/4" />
              ) : calls.length > 0 ? (
                asked(calls.length)
              ) : (
                'No answer text was kept.'
              )}
            </Message>
          </div>
        </>
      )}
    </Card>
  )
}
