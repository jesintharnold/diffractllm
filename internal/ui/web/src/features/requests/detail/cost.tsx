import { Card, CardHeader } from '@/components/card'
import type { CostLine, RequestDetail } from '@/features/requests/api'
import { digitsFor, dollars } from '@/features/requests/detail/details'
import { sentence } from '@/features/requests/detail/trace'
import { formatCount, formatPrice } from '@/lib/format'

const PER_MILLION = 1_000_000
const NAMES: Record<string, string> = {
  input: 'Input',
  input_cache_read: 'Cached input',
  input_cache_creation: 'Cache write',
  output: 'Output',
}

// "1,162 at $0.30", or "3 at $0.04 per image" for what is not counted in tokens.
const rate = (l: CostLine) =>
  l.unit === 'token'
    ? `${formatCount(l.quantity)} at ${formatPrice(l.unit_cost_usd * PER_MILLION)}`
    : `${formatCount(l.quantity)} at ${formatPrice(l.unit_cost_usd)} per ${l.unit.replaceAll('_', ' ')}`

export function CostCard({ detail }: { detail: RequestDetail }) {
  const lines = detail.cost.lines ?? []
  const digits = digitsFor(detail.cost.total_usd)
  return (
    <Card className="flex flex-col gap-3 p-[18px]">
      <CardHeader title="Cost">
        {lines.some((l) => l.unit === 'token') && (
          <span className="text-xs text-muted-foreground">Rates per 1M tokens</span>
        )}
      </CardHeader>
      {lines.length === 0 && (
        <p className="text-sm text-muted-foreground">Nothing was billed for this request.</p>
      )}
      <dl className="flex flex-col gap-3 text-sm">
        {lines.map((l) => (
          <div
            key={`${l.item}-${l.unit}`}
            className="grid grid-cols-[minmax(0,1fr)_auto_76px] items-baseline gap-x-4"
          >
            <dt className="text-muted-foreground">{NAMES[l.item] ?? sentence(l.item)}</dt>
            <dd className="text-right font-mono text-xs text-muted-foreground">{rate(l)}</dd>
            <dd className="text-right font-mono text-xs">{dollars(l.cost_usd, digits)}</dd>
          </div>
        ))}
        <div className="flex justify-between border-t pt-3 font-semibold">
          <dt>Total</dt>
          <dd className="font-mono text-xs">{dollars(detail.cost.total_usd, digits)}</dd>
        </div>
      </dl>
    </Card>
  )
}
