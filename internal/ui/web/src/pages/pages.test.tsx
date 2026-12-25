import { fireEvent, act, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, expect, test, vi } from 'vitest'
import type { VirtualKey } from '@/features/keys/api'
import { ProviderSettingsPanel } from '@/features/providers/settings-panel'
import GovernanceSettingsPage from '@/pages/governance-settings'
import ObservabilitySettingsPage from '@/pages/observability-settings'
import OverviewPage from '@/pages/overview'
import SessionPage from '@/pages/session'
import VirtualKeyPage from '@/pages/virtual-key'
import VirtualKeysPage from '@/pages/virtual-keys'
import { renderApp, serve } from '@/test/app'

afterEach(() => {
  vi.unstubAllGlobals()
})

const key = (patch: Partial<VirtualKey> = {}): VirtualKey => ({
  id: 'k1',
  display_prefix: 'dk-abc',
  client_id: 'acme',
  budget_id: 'b1',
  mode: 'weighted',
  load_balancer: 'round_robin',
  provider_configs: [
    { provider: 'openai', allowed_models: ['*'], weight: 0.5 },
    { provider: 'azure', allowed_models: ['*'], weight: 0.5 },
  ],
  is_active: true,
  created_at: '2026-01-01T20:00:00Z',
  updated_at: '2026-01-01T20:00:00Z',
  ...patch,
})

test('settings: a refetch updates untouched fields and keeps typed ones', async () => {
  const settings = {
    vkey_sync_interval_seconds: 10,
    budget_sync_interval_seconds: 10,
    budget_flush_interval_seconds: 10,
    usage_flush_interval_seconds: 5,
    usage_buffer_size: 2000,
  }
  const view = () => ({
    settings: { ...settings },
    defaults: { ...settings },
    restart_required: [],
  })
  let stored: unknown
  serve({
    'GET /v1/admin/settings/governance': view,
    'PUT /v1/admin/settings/governance': ({ body }) => {
      stored = body
      Object.assign(settings, body)
      return view()
    },
  })
  const { client } = renderApp(<GovernanceSettingsPage />)
  const buffer = await screen.findByLabelText<HTMLInputElement>(/Buffer size/)
  await userEvent.clear(buffer)
  await userEvent.type(buffer, '5000')

  settings.usage_flush_interval_seconds = 30 // someone else saves
  await act(() => client.invalidateQueries())
  await screen.findByDisplayValue('30')
  expect(buffer.value).toBe('5000')

  const save = screen.getByRole<HTMLButtonElement>('button', { name: 'Save settings' })
  await userEvent.click(save)
  await waitFor(() => {
    expect(stored).toMatchObject({ usage_buffer_size: 5000, usage_flush_interval_seconds: 30 })
  })
  await waitFor(() => {
    expect(save.disabled).toBe(true)
  })
})

test('observability settings: numbers and choices survive a refetch', async () => {
  const settings = {
    request_log_enabled: true,
    events_retention_days: 90,
    payload_retention_days: 7,
    payload_mode: 'errors_only',
    payload_max_kb: 256,
    flush_interval_seconds: 5,
    buffer_capacity: 5000,
    log_level: 'info',
  }
  serve({
    'GET /v1/admin/settings/observability': () => ({
      settings: { ...settings },
      defaults: { ...settings },
      restart_required: [],
    }),
  })
  const { client } = renderApp(<ObservabilitySettingsPage />)
  const events = await screen.findByLabelText<HTMLInputElement>(/Keep requests for/)
  await userEvent.clear(events)
  await userEvent.type(events, '60')
  await userEvent.click(screen.getByRole('radio', { name: 'Warn' }))

  settings.payload_max_kb = 512
  await act(() => client.invalidateQueries())
  await screen.findByDisplayValue('512')
  expect(events.value).toBe('60')
  expect(screen.getByRole('radio', { name: 'Warn' }).getAttribute('aria-checked')).toBe('true')
})

test('virtual key: another save on the page keeps the routing edits, and dates use the zone', async () => {
  let stored = key()
  serve({
    'GET /v1/admin/virtual-keys/k1': () => stored,
    'GET /v1/admin/budgets/b1': () => ({
      id: 'b1',
      name: 'team',
      budget_limit: 1e9,
      budget_duration: '1D',
      last_budget_refresh_at: '2026-01-01T00:00:00Z',
    }),
    'GET /v1/admin/metrics/virtual-keys/usage': () => ({
      rows: [{ virtual_key_id: 'k1', requests: 14_200_000, last_used_at: '2026-01-01T00:00:00Z' }],
    }),
    'GET /v1/admin/providers': () => [],
  })
  const { client } = renderApp(<VirtualKeyPage />, '/keys/:id', '/keys/k1')
  expect(await screen.findByText('14.2M')).toBeTruthy()
  expect(screen.getByText('Jan 2, 2026')).toBeTruthy() // 20:00 UTC on the 1st

  const [weight] = await screen.findAllByDisplayValue('50')
  if (!weight) throw new Error('no weight field')
  await userEvent.clear(weight)
  await userEvent.type(weight, '70')
  expect(screen.getByRole('status').textContent).toContain('add up to 120%')

  stored = key({ expires_at: '2027-01-01T00:00:00Z', updated_at: '2026-02-01T00:00:00Z' })
  await act(() => client.invalidateQueries())
  await waitFor(() => {
    expect(screen.queryByText('Never')).toBeNull()
  })
  expect(screen.getByDisplayValue('70')).toBeTruthy()
})

test('virtual keys: the switch shows the new state until it is read back, and returns on failure', async () => {
  let active = true
  let answer: () => unknown = () => null
  let readBack: Promise<void> = Promise.resolve()
  serve({
    'GET /v1/admin/virtual-keys': async () => {
      await readBack
      return { virtual_keys: [key({ is_active: active })], count: 1, skipped: 0, skipped_ids: [] }
    },
    'PUT /v1/admin/virtual-keys/k1/status': () => answer(),
    'GET /v1/admin/budgets': () => [],
    'GET /v1/admin/metrics/virtual-keys/usage': () => ({ rows: [] }),
  })
  renderApp(<VirtualKeysPage />)
  const toggle = await screen.findByRole('switch')
  const shown = () => toggle.getAttribute('aria-checked')

  let release: () => void = () => undefined
  answer = () => {
    active = false
    readBack = new Promise((resolve) => {
      release = resolve
    })
    return key({ is_active: false })
  }
  await userEvent.click(toggle)
  await new Promise((resolve) => setTimeout(resolve, 50)) // saved, but the list is still loading
  expect(shown()).toBe('false')
  release()
  await waitFor(() => {
    expect(toggle.getAttribute('aria-busy')).toBe('false')
  })
  expect(shown()).toBe('false')

  answer = () => Response.json({ error: 'budget is taken' }, { status: 400 })
  await userEvent.click(toggle)
  await waitFor(() => {
    expect(toggle.getAttribute('aria-busy')).toBe('false')
  })
  expect(shown()).toBe('false')
})

test('overview: the chart is loaded once, and its failure reaches the banner', async () => {
  const calls = serve({
    'GET /v1/admin/metrics/stats': () => ({
      requests: 5,
      errors: 0,
      client_errors: 0,
      server_errors: 0,
      cancelled: 0,
      error_rate: 0,
      p95_latency_ms: 10,
      p99_latency_ms: 10,
      total_tokens: 10,
      spend_usd: 0,
    }),
    'GET /v1/admin/metrics/requests': () => ({ total: 0, rows: [] }),
    'GET /v1/admin/metrics/requests/summary': () =>
      Response.json({ error: 'query timed out' }, { status: 504 }),
  })
  renderApp(<OverviewPage />)
  expect((await screen.findByRole('alert')).textContent).toContain('query timed out')
  expect(calls.filter((c) => c.endsWith('/requests/summary'))).toHaveLength(1)
})

test('overview: a picked bar narrows the numbers, and nothing narrows the recent requests', async () => {
  const hour = (h: number) => new Date(Math.floor(Date.now() / 3.6e6 - h) * 3.6e6).toISOString()
  const asked: string[] = []
  const tiles = {
    requests: 40,
    errors: 4,
    client_errors: 3,
    server_errors: 1,
    cancelled: 0,
    error_rate: 0.1,
    p95_latency_ms: 10,
    p99_latency_ms: 10,
    total_tokens: 10,
    spend_usd: 1,
  }
  serve({
    'GET /v1/admin/metrics/stats': ({ url }) => {
      asked.push(`stats ${url.searchParams.get('from') ?? ''}`)
      return tiles
    },
    'GET /v1/admin/metrics/requests': ({ url }) => {
      const from = Date.parse(url.searchParams.get('from') ?? '')
      const span = Date.parse(url.searchParams.get('to') ?? '') - from
      asked.push(`list ${String(span / 3.6e6)}h ${url.searchParams.get('status') ?? ''}`)
      return { total: 0, rows: [] }
    },
    'GET /v1/admin/metrics/requests/summary': () => ({
      from: hour(3),
      to: hour(0),
      bucket_seconds: 3600,
      points: [3, 2, 1].map((h) => ({
        t: hour(h),
        errors: h,
        cancelled: 1,
        statuses: [
          { status: 200, count: 10 },
          { status: 429, count: h - 1 },
          { status: 502, count: 1 },
        ],
        providers: [{ provider: 'openai', success: 10, errors: 1, cancelled: 1 }],
        models: ['a', 'b', 'c', 'd', 'e'].map((model, i) => ({
          model,
          success: 2,
          errors: i === 0 ? 1 : 0,
          cancelled: i === 0 ? 1 : 0,
        })),
      })),
    }),
  })
  renderApp(<OverviewPage />)

  await screen.findByRole('group', { name: /per hour/ })
  const chart = () => screen.getByRole('group', { name: /per hour/ })
  fireEvent.keyDown(chart(), { key: 'Home' })
  fireEvent.keyDown(chart(), { key: 'ArrowRight' })
  expect(chart().textContent).toContain(
    '200 Success 10, 429 Rate limited 1, 502 Bad gateway 1, Cancelled 1, Total 13',
  )
  fireEvent.keyDown(chart(), { key: 'Enter' })

  expect(await screen.findByText('Compared with the hour before')).toBeTruthy()
  await waitFor(() => {
    expect(asked).toContain(`stats ${hour(2)}`)
  })
  fireEvent.click(screen.getByRole('button', { name: /Clear selection/ }))
  expect(screen.getByText('Compared with the previous 24 hrs')).toBeTruthy()

  // Four models have a line of their own; the rest and what never reached a model still count.
  fireEvent.click(screen.getByRole('radio', { name: 'Lines' }))
  await userEvent.click(screen.getByRole('button', { name: 'Lines: By status' }))
  await userEvent.click(await screen.findByRole('menuitemradio', { name: 'By model' }))
  fireEvent.keyDown(chart(), { key: 'Home' })
  expect(chart().textContent).toContain(
    'a 4, b 2, c 2, d 2, Other models 2, Not routed 2, Total 14',
  )

  await userEvent.click(screen.getByRole('button', { name: 'Status: All requests' }))
  await userEvent.click(await screen.findByRole('menuitemradio', { name: '4xx Client error' }))
  fireEvent.keyDown(chart(), { key: 'Home' })
  expect(chart().textContent).toContain('429 Rate limited 2, Failed 2 of 14')
  expect(new Set(asked.filter((a) => a.startsWith('list')))).toEqual(new Set(['list 1h ']))
})

test('overview: the recent requests are asked again every 10 seconds, the numbers are not', async () => {
  vi.useFakeTimers({ shouldAdvanceTime: true })
  try {
    const calls = serve({
      'GET /v1/admin/metrics/requests': () => ({ total: 0, rows: [] }),
      'GET /v1/admin/metrics/requests/summary': () =>
        Response.json({ error: 'x' }, { status: 504 }),
    })
    renderApp(<OverviewPage />)
    expect(await screen.findByText('No requests in the last hour.')).toBeTruthy()
    const count = (path: string) => calls.filter((c) => c.endsWith(path)).length
    const before = [count('/metrics/requests'), count('/requests/summary')]
    await act(() => vi.advanceTimersByTimeAsync(20_000))
    expect(count('/metrics/requests')).toBe((before[0] ?? 0) + 2)
    expect(count('/requests/summary')).toBe(before[1])
  } finally {
    vi.useRealTimers()
  }
})

test('session: its requests, a move and its reason, and a request without a session', async () => {
  const row = (id: string, affinity: string, credential: string) => ({
    id,
    started_at: '2026-01-01T08:00:00Z',
    request_kind: 'chat_completion',
    provider: 'openai',
    model: 'gpt-4o',
    latency_ms: 900,
    input_tokens: 100,
    output_tokens: 20,
    cached_input_tokens: 60,
    cost_usd: 0.002,
    http_status: 200,
    result: 'ok',
    client_id: 'acme',
    credential,
    affinity,
    affinity_reason: affinity === 'rebound' ? 'upstream_failure' : undefined,
  })
  let asked: URLSearchParams | undefined
  serve({
    'GET /v1/admin/metrics/requests/client-id': () => ({
      id: 'r2',
      started_at: '2026-01-01T08:00:00Z',
      session: { id: 's-1', affinity: 'rebound' },
    }),
    'GET /v1/admin/metrics/requests': ({ url }) => {
      asked = url.searchParams
      return { total: 2, rows: [row('r2', 'rebound', 'prod-2'), row('r1', 'new', 'prod-3')] }
    },
    'GET /v1/admin/metrics/requests/r9': () => ({ id: 'r9' }),
  })
  const shown = renderApp(<SessionPage />, '/requests/:id/session', '/requests/client-id/session')
  expect(await screen.findByRole('heading', { name: 's-1' })).toBeTruthy()
  expect((await screen.findByText('Moved')).title).toBe('The credential before it failed')
  expect(asked?.get('session')).toBe('r2')
  expect(asked?.get('from')).toBe('2025-11-17T08:00:00.000Z') // 45 days before the request
  expect(asked?.get('to')).toBe('2026-02-15T08:00:00.000Z') // and 45 days after it
  expect(screen.getByText('2 requests')).toBeTruthy()
  shown.unmount()

  renderApp(<SessionPage />, '/requests/:id/session', '/requests/r9/session')
  expect(await screen.findByText('No session to show')).toBeTruthy()
})

test('provider settings: 0 retries is kept, and clearing it saves the defaults', async () => {
  const stored: unknown[] = []
  serve({
    'GET /v1/admin/providers/openai/settings': () => ({
      network_config: { max_retries: 0 },
      overrides: { max_retries: 0 },
      proxy_config: null,
    }),
    'PUT /v1/admin/providers/openai/settings': ({ body }) => {
      stored.push(body)
      return {}
    },
  })
  renderApp(<ProviderSettingsPanel provider="openai" open onOpenChange={() => undefined} />)
  await userEvent.click(await screen.findByRole('tab', { name: 'Retries' }))
  const retries = await screen.findByRole<HTMLInputElement>('textbox', { name: /^Retries/ })
  expect(retries.value).toBe('0')
  await userEvent.clear(retries)
  await userEvent.click(screen.getByRole('button', { name: 'Save' }))
  await waitFor(() => {
    expect(stored).toEqual([{ network_config: {}, confirm_unsafe: false }])
  })
})
