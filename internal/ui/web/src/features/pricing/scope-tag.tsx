import { Tag } from '@/components/tag'
import type { Override } from '@/features/pricing/api'
import { providerLabel } from '@/lib/provider-colors'

const SCOPE = { virtualkey: 'Virtual key', provider: 'Provider', global: 'All requests' }

// Who a custom price is for: "VIRTUAL KEY acme-prod". A deleted key shows its id.
export function AppliesTo({ price, keyName }: { price: Override; keyName?: string }) {
  const name =
    price.scope_type === 'provider'
      ? providerLabel(price.scope_provider ?? '')
      : price.scope_type === 'virtualkey'
        ? (keyName ?? price.scope_virtual_key_id)
        : undefined
  return (
    <span className="inline-flex max-w-full items-center gap-2 align-middle">
      <Tag>{SCOPE[price.scope_type]}</Tag>
      {name && <span className="truncate">{name}</span>}
    </span>
  )
}
