import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { useState } from 'react'
import { beforeEach, expect, test, vi } from 'vitest'
import { GuardedSheet } from '@/components/guarded-sheet'
import { SheetContent, SheetTitle } from '@/components/ui/sheet'
import { useUnsavedChanges } from '@/components/unsaved-changes'

const onOpenChange = vi.fn()

function Form() {
  const [name, setName] = useState('')
  useUnsavedChanges([name])
  return (
    <input
      aria-label="Name"
      value={name}
      onChange={(e) => {
        setName(e.target.value)
      }}
    />
  )
}

beforeEach(() => {
  onOpenChange.mockClear()
  render(
    <GuardedSheet open onOpenChange={onOpenChange}>
      <SheetContent aria-describedby={undefined}>
        <SheetTitle>New budget</SheetTitle>
        <Form />
      </SheetContent>
    </GuardedSheet>,
  )
})

test('an untouched form closes at once', async () => {
  await userEvent.keyboard('{Escape}')
  expect(onOpenChange).toHaveBeenCalledWith(false)
})

test('a changed form asks first, and keeps what was typed', async () => {
  await userEvent.type(screen.getByLabelText('Name'), 'team-a')
  await userEvent.keyboard('{Escape}')
  expect(onOpenChange).not.toHaveBeenCalled()

  await userEvent.click(screen.getByRole('button', { name: 'Keep editing' }))
  await waitFor(() => {
    expect(screen.queryByRole('alertdialog')).toBeNull()
  })
  expect(screen.getByLabelText<HTMLInputElement>('Name').value).toBe('team-a')

  await userEvent.keyboard('{Escape}')
  await userEvent.click(screen.getByRole('button', { name: 'Discard' }))
  expect(onOpenChange).toHaveBeenCalledWith(false)
})

test('typing a value and removing it again is not a change', async () => {
  await userEvent.type(screen.getByLabelText('Name'), 'a{Backspace}')
  await userEvent.keyboard('{Escape}')
  expect(onOpenChange).toHaveBeenCalledWith(false)
})
