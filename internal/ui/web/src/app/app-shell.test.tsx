import { fireEvent, screen, within } from '@testing-library/react'
import { afterEach, expect, test, vi } from 'vitest'
import { AppShell } from '@/app/app-shell'
import { renderApp, serve } from '@/test/app'

const navigation = vi.hoisted(() => ({ state: 'idle' }))
vi.mock('react-router', async (load) => ({
  ...(await load<typeof import('react-router')>()),
  useNavigation: () => navigation,
}))

afterEach(() => {
  vi.unstubAllGlobals()
  localStorage.clear()
})

test('the sidebar closes to named icons, keeps focus, answers Ctrl+B and remembers the choice', async () => {
  serve({
    'GET /ready': () => ({ status: 'ready', checks: {} }),
    'GET /v1/info': () => ({ version: '1.2.3', license: 'free' }),
  })
  // The shell decides open or closed on the first render: start from a known choice.
  localStorage.setItem('diffractllm.sidebar', 'true')
  renderApp(<AppShell />, '*', '/governance/budgets/b1')

  const main = within(screen.getByRole('navigation', { name: 'Main' }))
  expect(main.getByRole('link', { current: 'page' }).textContent).toBe('Budgets')
  expect(main.getByRole('link', { name: 'Alerts, coming soon' }).getAttribute('href')).toBeNull()
  expect(await screen.findByText('v1.2.3')).toBeTruthy()

  const toggle = screen.getByRole('button', { name: 'Close sidebar' })
  toggle.focus()
  fireEvent.click(toggle)
  expect(document.activeElement).toBe(screen.getByRole('button', { name: 'Open sidebar' }))
  expect(main.getByRole('link', { name: 'Governance settings' })).toBeTruthy()
  expect(localStorage.getItem('diffractllm.sidebar')).toBe('false')

  fireEvent.keyDown(window, { key: 'b', ctrlKey: true })
  expect(screen.getByRole('button', { name: 'Close sidebar' })).toBeTruthy()
})
