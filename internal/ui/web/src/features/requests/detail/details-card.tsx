import type { ReactNode } from 'react'
import { Link } from 'react-router'
import { Card, CardHeader } from '@/components/card'
import { DetailsList } from '@/components/details-list'
import type { RequestDetail } from '@/features/requests/api'
import type { ContextNames } from '@/features/requests/detail/context-names'
import { rateLimits } from '@/features/requests/detail/details'
import { sentence, took } from '@/features/requests/detail/trace'

const mono = (text: string | undefined) =>
  text ? (
    <span className="font-mono text-xs" title={text}>
      {text}
    </span>
  ) : undefined

// Who asked, for what, and how the provider answered. A fact the request does not have shows a dash,
// so two requests read the same way; a group with nothing in it is left out.
export function DetailsCard({ detail: d, names }: { detail: RequestDetail; names: ContextNames }) {
  const { key } = names
  const groups: { title: string; items: [string, ReactNode][] }[] = [
    {
      title: 'Caller',
      items: [
        [
          'Key',
          key?.to ? (
            <Link to={key.to} className="hover:underline">
              {mono(key.label)}
            </Link>
          ) : (
            mono(key?.label)
          ),
        ],
        ['Client request ID', mono(d.request_id)],
      ],
    },
    {
      title: 'Request',
      items: [
        ['Endpoint', mono(d.endpoint)],
        ['Requested model', d.model.requested],
        ['Provider model', d.model.upstream],
        ['Routing mode', d.context.routing_mode && sentence(d.context.routing_mode)],
        ['Finish reason', mono(d.model.finish_reason)],
      ],
    },
    {
      title: 'Provider response',
      items: [
        ['Request ID', mono(d.upstream.request_id)],
        ['First byte', d.ttfb_ms ? took(d.ttfb_ms) : undefined],
        ...rateLimits(d),
      ],
    },
  ]
  return (
    <Card className="flex flex-col gap-3.5 p-[18px]">
      <CardHeader title="Details" />
      {groups
        .filter((g) => g.items.some(([, value]) => Boolean(value)))
        .map((g) => (
          <section key={g.title} className="flex flex-col gap-3 not-last:border-b not-last:pb-3.5">
            <h3 className="text-xs font-semibold">{g.title}</h3>
            <DetailsList items={g.items.map(([label, v]) => ({ label, value: v ?? '–' }))} />
          </section>
        ))}
    </Card>
  )
}
