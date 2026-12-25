import { ChevronRight } from 'lucide-react'
import { Link } from 'react-router'
import { Card, CardHeader } from '@/components/card'
import { DetailsList } from '@/components/details-list'
import { affinityReason, affinityText } from '@/features/requests/affinity'
import { sessionPath, type RequestDetail, type RequestSession } from '@/features/requests/api'

// The session of a request: its id, what affinity did for it, and the way to its other requests.
export function SessionCard({
  detail: d,
  session: s,
}: {
  detail: RequestDetail
  session: RequestSession
}) {
  const reason = affinityReason(s.reason)
  return (
    <Card className="flex flex-col gap-3.5 p-[18px]">
      <CardHeader title="Session">
        <Link
          to={sessionPath(d.id)}
          className="flex items-center gap-1 rounded-sm text-sm font-medium outline-none hover:underline focus-visible:ring-2 focus-visible:ring-ring"
        >
          View session
          <ChevronRight className="size-3.5" aria-hidden />
        </Link>
      </CardHeader>
      <DetailsList
        items={[
          {
            label: 'ID',
            value: (
              <span className="font-mono text-xs" title={s.id}>
                {s.id}
              </span>
            ),
          },
          { label: 'Affinity', value: affinityText(s.affinity) },
          ...(reason ? [{ label: 'Reason', value: reason }] : []),
          {
            label: 'Read from',
            value: <span className="font-mono text-xs">{s.source ?? '–'}</span>,
          },
        ]}
      />
    </Card>
  )
}
