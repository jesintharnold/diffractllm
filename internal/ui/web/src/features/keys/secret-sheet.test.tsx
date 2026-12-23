import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, expect, test, vi } from 'vitest'
import { SecretSheet } from '@/features/keys/secret-sheet'

const onClose = vi.fn()
const show = () =>
  render(<SecretSheet secret="dk-secret" title="Key created" subtitle="acme" onClose={onClose} />)

afterEach(() => {
  vi.restoreAllMocks()
  onClose.mockClear()
})

test('closes only by its button', async () => {
  const user = userEvent.setup({ pointerEventsCheck: 0 })
  show()
  await user.keyboard('{Escape}')
  await user.click(document.body)
  expect(onClose).not.toHaveBeenCalled()
  expect(screen.getByTestId('secret').textContent).toBe('dk-secret')

  await user.click(screen.getByRole('button', { name: 'I saved the key' }))
  expect(onClose).toHaveBeenCalledOnce()
})

test('copies the key', async () => {
  const user = userEvent.setup()
  show()
  await user.click(screen.getByRole('button', { name: 'Copy' }))
  expect(await navigator.clipboard.readText()).toBe('dk-secret')
  expect(screen.getByRole('button', { name: 'Copied' })).toBeTruthy()
})

test('without the Clipboard API it falls back, and says so when that fails too', async () => {
  const user = userEvent.setup()
  vi.spyOn(navigator, 'clipboard', 'get').mockReturnValue(undefined as unknown as Clipboard)
  const execCommand = vi.fn(() => false)
  Object.assign(document, { execCommand })
  show()
  await user.click(screen.getByRole('button', { name: 'Copy' }))
  expect(execCommand).toHaveBeenCalledWith('copy')
  expect((await screen.findByRole('alert')).textContent).toContain('press Ctrl+C')
  expect(getSelection()?.toString()).toBe('dk-secret')
})
