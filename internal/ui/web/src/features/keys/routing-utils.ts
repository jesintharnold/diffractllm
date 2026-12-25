import type { KeyMode, ProviderConfig } from '@/features/keys/api'
import { providerLabel } from '@/lib/provider-colors'

// One provider of a key, as the form edits it. The weight is a percentage, as text while typing.
export interface RouteDraft {
  provider: string
  allModels: boolean
  allowed: string[]
  blocked: string[]
  weight: string
}

export const newDraft = (provider: string): RouteDraft => ({
  provider,
  allModels: true,
  allowed: [],
  blocked: [],
  weight: '100',
})

// 0.7 → "70", 0.125 → "12.5": nothing the server sent is cut off.
const weightText = (w: number) => String(Number((w * 100).toPrecision(6)))

export const fromConfigs = (configs: ProviderConfig[]): RouteDraft[] =>
  configs.map((c) => ({
    provider: c.provider,
    allModels: c.allowed_models.includes('*'),
    allowed: c.allowed_models.includes('*') ? [] : c.allowed_models,
    blocked: c.blocked_models ?? [],
    weight: weightText(c.weight ?? 1),
  }))

// One provider is direct (fixed at 100%); more than one is weighted.
export const modeOf = (drafts: RouteDraft[]): KeyMode => (drafts.length > 1 ? 'weighted' : 'direct')

export const toConfigs = (drafts: RouteDraft[]): ProviderConfig[] =>
  drafts.map((d) => ({
    provider: d.provider,
    allowed_models: d.allModels ? ['*'] : d.allowed,
    blocked_models: d.blocked,
    weight: drafts.length > 1 ? Number((Number(d.weight) / 100).toPrecision(6)) : 1,
  }))

export const weightTotal = (drafts: RouteDraft[]) =>
  drafts.reduce((s, d) => s + Number(d.weight), 0)

// Equal shares that add up to exactly 100: 50/50, 33/33/34.
export function rebalance(drafts: RouteDraft[]): RouteDraft[] {
  const n = drafts.length
  if (n === 1) return drafts.map((d) => ({ ...d, weight: '100' }))
  const share = Math.floor(100 / n)
  return drafts.map((d, i) => ({
    ...d,
    weight: String(i === n - 1 ? 100 - share * (n - 1) : share),
  }))
}

// Why this routing cannot be saved yet, or null. The server checks the same rules.
export function routingProblem(drafts: RouteDraft[]): string | null {
  if (drafts.length === 0) return 'Add at least one provider'
  for (const d of drafts) {
    const name = providerLabel(d.provider)
    if (!d.allModels && d.allowed.length === 0) {
      return `${name}: add at least one model, or allow all`
    }
    if (d.blocked.includes('*')) return `${name}: not every model can be blocked`
  }
  if (drafts.length > 1) {
    for (const d of drafts) {
      const w = Number(d.weight)
      if (d.weight.trim() === '' || !Number.isFinite(w) || w < 0 || w > 100) {
        return `${providerLabel(d.provider)}: enter a share from 0 to 100%`
      }
    }
    const total = weightTotal(drafts)
    if (Math.abs(total - 100) > 1e-4) {
      return `The shares add up to ${String(Number(total.toFixed(2)))}%. They must add up to 100%.`
    }
  }
  return null
}
