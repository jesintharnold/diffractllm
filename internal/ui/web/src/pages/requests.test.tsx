import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, expect, test, vi } from 'vitest'
import RequestPage from '@/pages/request'
import RequestsPage from '@/pages/requests'
import { renderApp, serve } from '@/test/app'

afterEach(() => {
  vi.unstubAllGlobals()
})

test('requests: the address filters the list, and a page that is gone becomes the last one', async () => {
  const asked: URLSearchParams[] = []
  serve({
    'GET /v1/admin/metrics/requests': ({ url }) => {
      asked.push(url.searchParams)
      return { total: 20, rows: [] }
    },
    'GET /v1/admin/metrics/requests/filters': () => ({
      providers: ['openai'],
      models: [],
      clients: [],
    }),
  })
  renderApp(<RequestsPage />, '/', '/?provider=openai&page=9')
  expect(await screen.findByText('No requests match')).toBeTruthy()
  await waitFor(() => {
    expect(asked.at(-1)?.get('offset')).toBe('15')
  })
  expect(asked.every((p) => p.get('provider') === 'openai')).toBe(true)

  await userEvent.click(screen.getByRole('button', { name: 'Clear filters' }))
  await waitFor(() => {
    expect(asked.at(-1)?.has('provider')).toBe(false)
  })
})

test('request: a rejected one names the step that refused it, and its bodies open on demand', async () => {
  const stage = (name: string, start_us: number, end_us: number) => ({
    name,
    start_us,
    end_us,
    duration_us: end_us - start_us,
  })
  const calls = serve({
    'GET /v1/admin/metrics/requests/e1': () => ({
      id: 'e1',
      started_at: '2026-01-01T00:00:00Z',
      endpoint: '/chat/completions',
      result: 'rejected',
      http_status: 402,
      latency_ms: 1.4,
      error: { code: 'budget_exceeded', message: 'budget team has reached its limit' },
      model: { requested: 'gpt-4o', stream: false },
      tokens: {},
      context: { client_id: 'acme' },
      upstream: {},
      pipeline: [
        stage('auth', 0, 400),
        stage('read_body', 400, 600),
        stage('parse', 600, 1100),
        stage('response', 1100, 1400),
      ],
      cost: { total_usd: 0 },
      payload_state: 'ready',
    }),
    'GET /v1/admin/metrics/requests/e1/payload': () => ({ client_request: { model: 'gpt-4o' } }),
  })
  renderApp(<RequestPage />, '/requests/:id', '/requests/e1')
  expect((await screen.findByRole('alert')).textContent).toContain('has reached its limit')
  expect(screen.getAllByText('Not reached').length).toBeGreaterThan(0)

  await userEvent.click(screen.getByRole('radio', { name: 'Detailed' }))
  expect(screen.getByRole('button', { name: /Admission/ }).getAttribute('aria-pressed')).toBe(
    'true',
  )
  expect(screen.queryByRole('button', { name: /Upstream/ })).toBeNull()

  expect(calls.some((c) => c.endsWith('/payload'))).toBe(false)
  await userEvent.click(screen.getByRole('button', { name: 'Show payload' }))
  expect(await screen.findByText(/"model": "gpt-4o"/)).toBeTruthy()
})

test('request: the prompt, the answer, and a tool call that opens to its input and output', async () => {
  const detail = {
    id: 'e2',
    started_at: '2026-01-01T00:00:00Z',
    request_kind: 'chat',
    endpoint: '/chat/completions',
    result: 'ok',
    http_status: 200,
    latency_ms: 900,
    model: { model: 'gpt-4o', stream: true },
    tokens: { input: 10, output: 5, billed: 15 },
    context: {},
    upstream: {},
    cost: { total_usd: 0 },
    payload_state: 'ready',
    tool_calls: [
      {
        api: 'responses',
        type: 'function',
        executor: 'client',
        name: 'get_order',
        call_id: 'a',
        status: 'completed',
        called_in: 'e1',
        result_in: 'e2',
        duration_us: 182_000,
      },
      {
        api: 'responses',
        type: 'function',
        executor: 'client',
        name: 'refund',
        call_id: 'b',
        status: 'completed',
        called_in: 'e2',
      },
    ],
  }
  const calls = serve({
    'GET /v1/admin/metrics/requests/e2': () => detail,
    'GET /v1/admin/metrics/requests/e1/payload': () => ({
      client_response: {
        output: [{ type: 'function_call', call_id: 'a', arguments: '{"order_id":42}' }],
      },
    }),
    'GET /v1/admin/metrics/requests/e2/payload': () => ({
      client_request: {
        instructions: 'Be kind.',
        input: [
          { role: 'user', content: [{ type: 'input_text', text: 'Is it late?' }] },
          { type: 'function_call_output', call_id: 'a', output: 'three days late' },
        ],
      },
      client_response: {
        output: [{ type: 'function_call', call_id: 'b', arguments: '{"order":42}' }],
      },
    }),
  })
  renderApp(<RequestPage />, '/requests/:id', '/requests/e2')
  expect(await screen.findByText('Is it late?')).toBeTruthy()
  expect(screen.getByText('The model asked for 1 tool instead of answering.')).toBeTruthy()
  expect(screen.getByText('2 by the app')).toBeTruthy()
  expect(screen.getByText('2 calls, 1 waiting')).toBeTruthy()
  expect(screen.getByText('Returned')).toBeTruthy()
  expect(screen.queryByText('Completed')).toBeNull()
  expect(screen.queryByText('Be kind.')).toBeNull()
  await userEvent.click(screen.getByRole('button', { name: 'Show system prompt' }))
  expect(screen.getByText('Be kind.')).toBeTruthy()

  expect(calls.some((c) => c.endsWith('/e1/payload'))).toBe(false)
  const row = screen.getByRole('button', { name: /^get_order/ })
  await userEvent.click(row)
  expect(row.getAttribute('aria-expanded')).toBe('true')
  expect(await screen.findByText(/"order_id": 42/)).toBeTruthy()
  expect(screen.getByText('three days late')).toBeTruthy()
  await userEvent.click(row)
  await userEvent.click(screen.getByRole('button', { name: /^refund/ }))
  expect(screen.queryByText('three days late')).toBeNull()
  expect(screen.getByText(/No result yet/)).toBeTruthy()
})

test('the prompt comes from the first request of the turn when this one only continues it', async () => {
  serve({
    'GET /v1/admin/metrics/requests/e2': () => ({
      id: 'e2',
      started_at: '2026-01-01T00:00:00Z',
      request_kind: 'responses',
      endpoint: '/responses',
      result: 'ok',
      http_status: 200,
      latency_ms: 900,
      model: { model: 'gpt-4o', stream: true },
      tokens: { input: 10, output: 5, billed: 15 },
      context: {},
      upstream: {},
      cost: { total_usd: 0 },
      payload_state: 'ready',
      tool_calls: [
        {
          type: 'function',
          executor: 'client',
          name: 'f',
          call_id: 'a',
          called_in: 'e1',
          result_in: 'e2',
        },
      ],
    }),
    'GET /v1/admin/metrics/requests/e1/payload': () => ({
      client_request: { input: 'Where is my order?' },
    }),
    'GET /v1/admin/metrics/requests/e2/payload': () => ({
      client_request: { input: [{ type: 'function_call_output', call_id: 'a', output: 'late' }] },
    }),
  })
  renderApp(<RequestPage />, '/requests/:id', '/requests/e2')
  expect(await screen.findByText('Where is my order?')).toBeTruthy()
})
