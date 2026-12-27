import type { RequestDetail, RequestPayload, ToolCall } from '@/features/requests/api'

interface Item {
  id?: string
  role?: string
  type?: string
  content?: unknown
  refusal?: string
  tool_calls?: {
    id?: string
    function?: { arguments?: string }
    custom?: { input?: string }
  }[]
  tool_call_id?: string
  call_id?: string
  [field: string]: unknown
}

interface Body {
  messages?: Item[]
  input?: string | Item[]
  instructions?: string
  choices?: { message?: Item }[]
  output?: Item[]
}

// A body that was not JSON, or that was cut, is a plain string: it has no parts to read.
const read = (body: unknown): Body => (typeof body === 'object' && body !== null ? body : {})

function itemsOf(payload: RequestPayload) {
  const sent = read(payload.client_request)
  const got = read(payload.client_response)
  const input =
    typeof sent.input === 'string' ? [{ role: 'user', content: sent.input }] : sent.input
  return {
    instructions: sent.instructions,
    request: [...(sent.messages ?? []), ...(input ?? [])],
    answer: [
      ...(got.choices?.slice(0, 1).map((c) => c.message ?? {}) ?? []),
      ...(got.output ?? []),
    ],
  }
}

function textOf(content: unknown): string {
  if (typeof content === 'string') return content
  if (!Array.isArray(content)) return ''
  return (content as { type?: string; text?: string; refusal?: string }[])
    .map((part) => part.text ?? part.refusal ?? `[${part.type ?? 'part'}]`)
    .join('\n')
}

const joined = (texts: (string | undefined)[]) => texts.filter(Boolean).join('\n\n')

export function conversationOf(payload: RequestPayload) {
  const { instructions, request, answer } = itemsOf(payload)
  return {
    system: joined([
      instructions,
      ...request
        .filter((m) => m.role === 'system' || m.role === 'developer')
        .map((m) => textOf(m.content)),
    ]),
    prompt: textOf(request.findLast((m) => m.role === 'user')?.content),
    answer: joined(answer.map((m) => m.refusal ?? textOf(m.content))),
  }
}

export interface ToolIO {
  input?: unknown
  output?: unknown
}

export function toolIO(payload: RequestPayload | undefined): Map<string, ToolIO> {
  const found = new Map<string, ToolIO>()
  if (!payload) return found
  const add = (id: string | undefined, io: ToolIO) => {
    if (id) found.set(id, { ...found.get(id), ...io })
  }
  const { request, answer } = itemsOf(payload)
  for (const m of [...request, ...answer]) {
    for (const c of m.tool_calls ?? [])
      add(c.id, { input: c.function?.arguments ?? c.custom?.input })
    if (m.tool_call_id) add(m.tool_call_id, { output: textOf(m.content) })
    else if (m.type?.endsWith('_output')) add(m.call_id, { output: m.output })
    else if (m.type?.endsWith('_call')) {
      const output = m.output ?? m.outputs ?? m.results ?? m.result ?? m.error ?? undefined
      add(m.call_id ?? m.id, {
        input:
          m.arguments ?? m.input ?? m.action ?? m.code ?? m.queries ?? m.operation ?? undefined,
        ...(output === undefined ? {} : { output }),
      })
    }
  }
  return found
}

export function pretty(value: unknown): string {
  if (typeof value !== 'string') return JSON.stringify(value, null, 2)
  try {
    const parsed: unknown = JSON.parse(value)
    return typeof parsed === 'object' ? JSON.stringify(parsed, null, 2) : value
  } catch {
    return value
  }
}

export const size = (text: string) => {
  const bytes = new TextEncoder().encode(text).length
  return bytes < 1024 ? `${String(bytes)} B` : `${(bytes / 1024).toFixed(1)} KB`
}

export const isKept = (d: RequestDetail) =>
  d.payload_state === 'ready' || d.payload_state === 'truncated'

export const byProvider = (c: ToolCall) => c.executor === 'provider'

// An app's call has its result in a later request; until then it waits. Partial input is never run.
export const isWaiting = (c: ToolCall) =>
  !byProvider(c) && c.status !== 'incomplete' && c.result_in === undefined

export function toolCallCounts(calls: ToolCall[]) {
  const provider = calls.filter(byProvider).length
  const app = calls.length - provider
  return [
    app > 0 && `${String(app)} by the app`,
    provider > 0 && `${String(provider)} by the provider`,
  ]
    .filter(Boolean)
    .join(', ')
}
