import { act, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, expect, test, vi } from 'vitest'
import type { VirtualKey } from '@/features/keys/api'
import GovernanceSettingsPage from '@/pages/governance-settings'
import ObservabilitySettingsPage from '@/pages/observability-settings'
import OverviewPage from '@/pages/overview'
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
    payload_mode: 'errors',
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
  const events = await screen.findByLabelText<HTMLInputElement>(/Events retention/)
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
      request_count: 14_200_000,
    }),
    'GET /v1/admin/metrics/virtual-keys/usage': () => ({ rows: [] }),
    'GET /v1/admin/providers': () => [],
  })
  const { client } = renderApp(<VirtualKeyPage />, '/keys/:id', '/keys/k1')
  expect(await screen.findByText('14.2M')).toBeTruthy()
  expect(screen.getByText('Jan 2, 2026')).toBeTruthy() // 20:00 UTC on the 1st

  const [weight] = await screen.findAllByDisplayValue('0.50')
  if (!weight) throw new Error('no weight field')
  await userEvent.clear(weight)
  await userEvent.type(weight, '0.70')
  expect(screen.getByRole('button', { name: 'Save routing' })).toBeTruthy()

  stored = key({ expires_at: '2027-01-01T00:00:00Z', updated_at: '2026-02-01T00:00:00Z' })
  await act(() => client.invalidateQueries())
  await waitFor(() => {
    expect(screen.queryByText('No expiry')).toBeNull()
  })
  expect(screen.getByDisplayValue('0.70')).toBeTruthy()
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
    expect(toggle.hasAttribute('disabled')).toBe(false)
  })
  expect(shown()).toBe('false')

  answer = () => Response.json({ error: 'budget is taken' }, { status: 400 })
  await userEvent.click(toggle)
  await waitFor(() => {
    expect(toggle.hasAttribute('disabled')).toBe(false)
  })
  expect(shown()).toBe('false')
})

test('overview: the chart is loaded once, and its failure reaches the banner', async () => {
  const calls = serve({
    'GET /v1/admin/metrics/stats': () => ({
      requests: 5,
      errors: 0,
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
