import { ScrollText } from 'lucide-react'
import { useState } from 'react'
import { Link, useParams } from 'react-router'
import { Card, ListCard } from '@/components/card'
import { CopyButton } from '@/components/copy-button'
import { EmptyState } from '@/components/empty-state'
import { InlineAlert } from '@/components/inline-alert'
import { PageBody } from '@/components/layout/page-body'
import { PageHeader } from '@/components/layout/page-header'
import { Pager } from '@/components/pager'
import { StatusPill } from '@/components/status-pill'
import { Button } from '@/components/ui/button'
import {
  isNotFound,
  requestPath,
  SESSION_PAGE_SIZE,
  useRequestDetail,
  useSessionLog,
  type RequestDetail,
} from '@/features/requests/api'
import { SessionTable } from '@/features/requests/session-table'

function Rows({ request }: { request: RequestDetail }) {
  const [page, setPage] = useState(1)
  const log = useSessionLog(request, page)
  if (log.isError) {
    return (
      <InlineAlert
        tone="bad"
        title="The requests did not load"
        retrying={log.isFetching}
        onRetry={() => void log.refetch()}
      >
        {log.error.message}
      </InlineAlert>
    )
  }
  return (
    <ListCard>
      <SessionTable rows={log.data?.rows ?? []} loading={!log.data} stale={log.isPlaceholderData} />
      {log.data && (
        <Pager
          page={page}
          size={SESSION_PAGE_SIZE}
          total={log.data.total}
          noun={log.data.total === 1 ? 'request' : 'requests'}
          onPage={setPage}
        />
      )}
    </ListCard>
  )
}

// 08.3 · every request of one session, and whether it stayed on its credential. The address names one
// request of the session, because two virtual keys can send the same session id.
export default function SessionPage() {
  const { id = '' } = useParams()
  const request = useRequestDetail(id)
  const s = request.data?.session
  return (
    <>
      <PageHeader
        title={s?.id ?? 'Session'}
        titleClassName={s && 'font-mono text-md'}
        icon={<ScrollText className="size-4" />}
        back={{ to: requestPath(id), label: 'Request' }}
        badges={
          s && (
            <>
              <CopyButton label="Copy session ID" of={() => document.querySelector('h1')} />
              <StatusPill tone="neutral">Session</StatusPill>
            </>
          )
        }
      />
      <PageBody>
        {isNotFound(request.error) || (request.data && !s) ? (
          <Card>
            <EmptyState
              icon={ScrollText}
              title="No session to show"
              action={
                <Button variant="outline" asChild>
                  <Link to="/observability/requests">View requests</Link>
                </Button>
              }
            >
              The client sent no session ID with this request, or the request is no longer kept.
            </EmptyState>
          </Card>
        ) : request.data ? (
          <Rows request={request.data} />
        ) : request.isError ? (
          <InlineAlert
            tone="bad"
            title="The session did not load"
            retrying={request.isFetching}
            onRetry={() => void request.refetch()}
          >
            {request.error.message}
          </InlineAlert>
        ) : (
          <ListCard>
            <SessionTable rows={[]} loading stale={false} />
          </ListCard>
        )}
      </PageBody>
    </>
  )
}
