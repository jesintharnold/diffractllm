import type { KeyList } from '@/features/keys/api'
import { expiresIn, expiryDue, expiryStamp } from '@/lib/expiry'
import { formatInZone } from '@/lib/timezone'

export interface KeyIssue {
  id: string
  title: string
  detail: string
  to?: string // the key's page, when there is one to open
}

const short = (id: string) => (id.length > 12 ? `${id.slice(0, 6)}…${id.slice(-3)}` : id)

// What needs a person on the keys list: unreadable keys, and active keys expiring or expired.
// A disabled key is the owner's choice, so it is not flagged.
export function keyIssues(list: KeyList, zone: string, now = new Date()): KeyIssue[] {
  const issues: KeyIssue[] = []
  if (list.skipped > 0) {
    issues.push({
      id: 'skipped',
      title: `${String(list.skipped)} ${list.skipped === 1 ? 'key' : 'keys'} could not be loaded`,
      detail: `Their stored secret is unreadable, so they cannot authenticate a request. IDs: ${list.skipped_ids.map(short).join(', ')}.`,
    })
  }
  for (const k of list.virtual_keys) {
    if (!k.is_active || !k.expires_at) continue
    const at = new Date(k.expires_at)
    const to = `/governance/virtual-keys/${k.id}`
    if (at <= now) {
      issues.push({
        id: k.id,
        title: `${k.client_id} has expired`,
        detail: `It stopped working on ${expiryStamp(at, zone, now)}. Set a later date to use it again.`,
        to,
      })
    } else if (expiryDue(k.expires_at, zone, now)) {
      issues.push({
        id: k.id,
        title: `${k.client_id} expires ${expiresIn(at, zone, now)} at ${formatInZone(at, zone, 'HH:mm')}`,
        detail: 'Set a later date to keep it working.',
        to,
      })
    }
  }
  return issues
}
