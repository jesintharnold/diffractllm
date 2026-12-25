import { ProviderLogo } from '@/components/provider-logo'
import { providerLabel } from '@/lib/provider-colors'

export function ProviderName({ provider }: { provider: string }) {
  return (
    <span className="flex min-w-0 items-center gap-2">
      <ProviderLogo provider={provider} className="size-[18px]" />
      <span className="truncate">{providerLabel(provider)}</span>
    </span>
  )
}
