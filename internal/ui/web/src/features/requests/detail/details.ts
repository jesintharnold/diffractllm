import type { RequestDetail } from '@/features/requests/api'
import { formatCount } from '@/lib/format'

// Money shows the digits that the lines add up to. Too small for those digits is not zero.
export const dollars = (usd: number, digits = 5) =>
  usd > 0 && usd < 10 ** -digits / 2
    ? `<$${(10 ** -digits).toFixed(digits)}`
    : `$${usd.toFixed(digits)}`

// Five digits, or more when the total needs them to show two that count. Nine is one nano-dollar.
export const digitsFor = (usd: number) =>
  usd > 0 ? Math.min(9, Math.max(5, 1 - Math.floor(Math.log10(usd)))) : 5

// "4,812 left", from the headers of the provider's answer.
export function rateLimits(d: RequestDetail): [string, string | undefined][] {
  const left = (name: string) => {
    const text = d.upstream.headers?.[`x-ratelimit-remaining-${name}`]
    if (!text) return undefined
    const n = Number(text)
    return `${Number.isFinite(n) ? formatCount(n) : text} left`
  }
  return [
    ['Rate limit, requests', left('requests')],
    ['Rate limit, tokens', left('tokens')],
  ]
}
