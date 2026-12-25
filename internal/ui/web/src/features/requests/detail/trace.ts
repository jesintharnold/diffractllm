import type { RequestDetail } from '@/features/requests/api'

export type SpanKey =
  'auth' | 'read_body' | 'parse' | 'admission' | 'routing' | 'upstream' | 'first_token' | 'response'

export interface Span {
  key: SpanKey
  label: string
  side: 'gateway' | 'provider'
  start: number // ms from the start of the request
  end: number
  failed: boolean // the request ended here, by an error or because the client left
}

// The order in which the gateway marks the end of each stage.
const STAGES: Pick<Span, 'key' | 'label' | 'side'>[] = [
  { key: 'auth', label: 'Authenticate', side: 'gateway' },
  { key: 'read_body', label: 'Read body', side: 'gateway' },
  { key: 'parse', label: 'Parse', side: 'gateway' },
  { key: 'admission', label: 'Admission', side: 'gateway' },
  { key: 'routing', label: 'Routing', side: 'gateway' },
  { key: 'upstream', label: 'Upstream', side: 'provider' },
  { key: 'first_token', label: 'First token', side: 'provider' },
  { key: 'response', label: 'Response', side: 'provider' },
]
// Every request passes these before a later stage. Older gateways did not store a stage that took no
// measurable time, so a later mark is the proof that it ran.
const ALWAYS = new Set<SpanKey>(['auth', 'parse', 'admission', 'routing'])
const at = (key: SpanKey) => STAGES.findIndex((s) => s.key === key)

// What makes a request unreadable is found while it is parsed, even when that mark was already set.
const UNREADABLE = new Set(['invalid_request_body', 'missing_parameter', 'invalid_parameter'])

// The stages that ran, in order. A stage is marked when it ends, so the time after the last mark
// belongs to the reply, or to the stage that failed before it could be marked.
export function spansOf(d: RequestDetail): Span[] {
  const marks = new Map((d.pipeline ?? []).map((s) => [s.name, s]))
  const tail = marks.get('response')
  marks.delete('response')
  const last = STAGES.reduce((found, s, i) => (marks.has(s.key) ? i : found), -1)
  const failed = d.result !== 'ok'
  // Only a refused key leaves no mark at all; anything else without marks has no times to show.
  if (last < 0 && ![401, 403].includes(d.http_status)) return []
  const ended =
    failed && last < at('upstream')
      ? UNREADABLE.has(d.error?.code ?? '') && last <= at('parse')
        ? Math.max(last, at('read_body'))
        : last + 1
      : at('response')

  const spans: Span[] = []
  STAGES.forEach((stage, i) => {
    const mark = marks.get(stage.key)
    const ran = mark !== undefined || (i < last && ALWAYS.has(stage.key))
    if (i > ended || (!ran && i !== ended)) return
    const before = spans.at(-1)?.end ?? 0
    spans.push({
      ...stage,
      start: mark ? mark.start_us / 1000 : before,
      end:
        i === ended
          ? tail
            ? tail.end_us / 1000
            : d.latency_ms
          : mark
            ? mark.end_us / 1000
            : before,
      failed: failed && i === ended,
    })
  })
  return spans
}

export const lengthOf = (spans: Span[]) =>
  spans.length > 0 ? (spans.at(-1)?.end ?? 0) - (spans[0]?.start ?? 0) : 0

// "0.4 ms" · "305.1 ms" · "1.88 s". Zero is a time below the step of the gateway's clock, not no time.
export function took(ms: number): string {
  if (ms >= 1000) return `${(ms / 1000).toFixed(2)} s`
  if (ms === 0) return '<1 ms'
  if (ms < 0.05) return '<0.1 ms'
  return `${ms >= 100 ? String(Number(ms.toFixed(1))) : ms.toFixed(1)} ms`
}

// budget_exceeded → "Budget exceeded"
export const sentence = (code: string) => {
  const text = code.replaceAll('_', ' ')
  return text.charAt(0).toUpperCase() + text.slice(1)
}

// Why the request ended, in two or three words.
export const reasonOf = (d: RequestDetail) =>
  d.result === 'client_abort' ? 'The client left' : sentence(d.error?.code ?? d.result)
