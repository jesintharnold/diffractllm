import { useDeferredValue, useState } from 'react'
import { ChipsPicker } from '@/components/combobox'
import { useProviderModels } from '@/features/providers/api'
import { providerLabel } from '@/lib/provider-colors'

// Collects models of one provider. The catalog may lack a private or a fine-tuned model, so any name
// can be added.
export function ModelChips({
  provider,
  value,
  onChange,
}: {
  provider: string
  value: string[]
  onChange: (next: string[]) => void
}) {
  const [query, setQuery] = useState('')
  const found = useProviderModels(provider, useDeferredValue(query.trim()), true)
  return (
    <ChipsPicker
      value={value}
      onChange={onChange}
      query={query}
      onQuery={setQuery}
      searching={found.isFetching}
      options={(found.data ?? []).map((m) => ({ value: m, label: m }))}
      placeholder={`Search ${providerLabel(provider)} models`}
    />
  )
}
