import type { AttentionItem } from '@/components/needs-attention'
import { useBudgets } from '@/features/budgets/api'
import { budgetIssues } from '@/features/budgets/attention'
import { useKeyList } from '@/features/keys/api'
import { keyIssues } from '@/features/keys/attention'
import { useAllCredentials } from '@/features/providers/api'
import { credentialIssues } from '@/features/providers/attention'
import { useTimezone } from '@/lib/timezone'

// What a person has to act on, from the lists the other pages already use: provider keys first,
// because they stop traffic for everyone. It is an extra, so a list that fails to load is left out.
export function useAttention(): AttentionItem[] {
  const { zone } = useTimezone()
  const budgets = useBudgets().data ?? []
  const keys = useKeyList().data
  const credentials = useAllCredentials().data ?? []

  return [
    ...credentialIssues(credentials, zone).map((i) => ({
      id: `credential-${i.id}`,
      title: i.title,
      detail: i.detail,
      action: 'Replace secret',
      to: `/models/api-keys/${encodeURIComponent(i.provider)}`,
    })),
    ...budgetIssues(budgets).map((i) => ({ ...i, id: `budget-${i.id}`, action: 'Review budget' })),
    ...(keys ? keyIssues(keys, zone) : []).map((i) => ({
      ...i,
      id: `key-${i.id}`,
      action: 'Review key',
      to: i.to ?? '/governance/virtual-keys',
    })),
  ]
}
