import { expect, test } from 'vitest'
import type { RequestDetail } from '@/features/requests/api'
import { reasonOf, spansOf, took } from '@/features/requests/detail/trace'

// Stages as the gateway stores them, from [name, microseconds].
const request = (patch: Partial<RequestDetail>, ...marks: [string, number][]): RequestDetail => {
  let at = 0
  return {
    id: 'e1',
    started_at: '2026-01-01T00:00:00Z',
    endpoint: '/chat/completions',
    result: 'ok',
    http_status: 200,
    latency_ms: 10,
    model: { stream: false },
    tokens: {},
    context: {},
    upstream: {},
    cost: { total_usd: 0 },
    payload_state: 'none',
    pipeline: marks.map(([name, us]) => ({
      name,
      start_us: at,
      end_us: (at += us),
      duration_us: us,
    })),
    ...patch,
  }
}
const failedAt = (d: RequestDetail) => spansOf(d).find((s) => s.failed)?.key

test('a request that worked shows every stage, and none failed', () => {
  const d = request({}, ['auth', 400], ['parse', 600], ['upstream', 7000], ['response', 2000])
  expect(spansOf(d).map((s) => [s.key, s.start, s.end])).toEqual([
    ['auth', 0, 0.4],
    ['parse', 0.4, 1],
    ['admission', 1, 1],
    ['routing', 1, 1],
    ['upstream', 1, 8],
    ['response', 8, 10],
  ])
  expect(failedAt(d)).toBeUndefined()
})

test('a stage that an older gateway did not store still ran', () => {
  const quick = request({}, ['upstream', 7000], ['response', 500])
  expect(spansOf(quick).map((s) => [s.key, s.end - s.start])).toEqual([
    ['auth', 0],
    ['parse', 0],
    ['admission', 0],
    ['routing', 0],
    ['upstream', 7],
    ['response', 0.5],
  ])
})

test('the stage after the last mark is the one that failed', () => {
  const before: [string, number][] = [
    ['auth', 400],
    ['read_body', 200],
    ['parse', 500],
  ]
  const over = request(
    { result: 'rejected', http_status: 402, error: { code: 'budget_exceeded' } },
    ...before,
    ['response', 300],
  )
  expect(failedAt(over)).toBe('admission')
  expect(spansOf(over).at(-1)?.end).toBeCloseTo(1.4)
  expect(reasonOf(over)).toBe('Budget exceeded')

  const unreadable = request(
    { result: 'rejected', http_status: 400, error: { code: 'missing_parameter' } },
    ...before,
  )
  expect(failedAt(unreadable)).toBe('parse')

  const down = request(
    { result: 'upstream_error', http_status: 502 },
    ...before,
    ['admission', 100],
    ['routing', 100],
  )
  expect(failedAt(down)).toBe('upstream')
})

test('without marks only a refused key has a path', () => {
  expect(failedAt(request({ result: 'rejected', http_status: 401 }))).toBe('auth')
  expect(spansOf(request({ result: 'gateway_error', http_status: 500 }))).toEqual([])
  expect(spansOf(request({ pipeline: undefined }))).toEqual([])
})

test('a time keeps the digits that matter', () => {
  expect([0, 0.02, 0.4, 1, 305.1, 310, 1880].map(took)).toEqual([
    '<1 ms',
    '<0.1 ms',
    '0.4 ms',
    '1.0 ms',
    '305.1 ms',
    '310 ms',
    '1.88 s',
  ])
})
