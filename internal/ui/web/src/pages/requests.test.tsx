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

test('request: a rejected one names the step that refused it, and bodies load only when asked', async () => {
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
