import type { Credential } from '@/features/providers/api'
import { expiresIn, expiryDue } from '@/lib/expiry'
import { providerLabel } from '@/lib/provider-colors'
import { formatInZone } from '@/lib/timezone'

export const isLive = (c: Credential, now = new Date()) =>
  c.enabled && (!c.expires_at || new Date(c.expires_at) > now)

export const servesAll = (c: Credential) =>
  c.allowed_models.length === 0 || c.allowed_models.includes('*')

// Whether a credential can take requests for a model. A mapped Azure credential serves its mapping.
export function serves(c: Credential, model: string, now = new Date()): boolean {
  const mapped = Object.keys(c.aliases ?? {})
  return (
    isLive(c, now) &&
    !c.blocked_models?.includes(model) &&
    (servesAll(c) || c.allowed_models.includes(model)) &&
    (mapped.length === 0 || mapped.includes(model))
  )
}

export const secretWord = (c: Credential) =>
  c.settings?.azure?.auth_mode === 'azure_service_principal' ? 'secret' : 'API key'

export interface CredentialIssue {
  id: string
  provider: string
  title: string
  detail: string
}

// The credentials whose secret has expired or soon will. One that is turned off is someone's choice,
// so it is left out.
export function credentialIssues(all: Credential[], zone: string, now = new Date()) {
  return all.flatMap((c): CredentialIssue[] => {
    if (!c.enabled || !c.expires_at || !expiryDue(c.expires_at, zone, now)) return []
    const at = new Date(c.expires_at)
    const provider = providerLabel(c.provider)
    const day = formatInZone(at, zone, 'MMM d')
    const others = all.filter((o) => o.id !== c.id && o.provider === c.provider && isLive(o, now))
    const rest =
      others.length === 0
        ? `no credential serves ${provider}`
        : others.length === 1
          ? `only ${others[0]?.name ?? ''} serves ${provider}`
          : `${String(others.length)} other credentials serve ${provider}`
    const issue = { id: c.id, provider: c.provider }
    return at <= now
      ? [
          {
            ...issue,
            title: `${c.name} has expired`,
            detail: `Replace the ${secretWord(c)}. It stopped on ${day}: now ${rest}.`,
          },
        ]
      : [
          {
            ...issue,
            title: `${c.name} expires ${expiresIn(at, zone, now)}`,
            detail: `Replace the ${secretWord(c)} before ${day}. After that, ${rest}.`,
          },
        ]
  })
}
