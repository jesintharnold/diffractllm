import { act, renderHook } from '@testing-library/react'
import { expect, test, vi } from 'vitest'
import { ApiError } from '@/lib/api'
import { ago, duration } from '@/lib/relative-time'
import { useSave } from '@/lib/use-save'

test('a second submit while one runs sends nothing', async () => {
  const { result } = renderHook(() => useSave())
  let finish: () => void = () => undefined
  const write = vi.fn(() => new Promise<void>((resolve) => (finish = resolve)))
  const done = vi.fn()
  await act(async () => {
    const first = result.current.save(write, 'Saved', done)
    await result.current.save(write, 'Saved', done)
    finish()
    await first
  })
  expect(write).toHaveBeenCalledTimes(1)
  expect(done).toHaveBeenCalledTimes(1)
  expect(result.current.pending).toBe(false)
})

test('a failed write keeps its reason and can be sent again', async () => {
  const { result } = renderHook(() => useSave())
  const done = vi.fn()
  await act(() => result.current.save(() => Promise.reject(new Error('name is taken')), '', done))
  expect(result.current.error).toBe('name is taken')
  expect(done).not.toHaveBeenCalled()
  await act(() => result.current.save(() => Promise.resolve(), '', done))
  expect(result.current.error).toBeUndefined()
  expect(done).toHaveBeenCalledTimes(1)
})

test('a write without an answer is not called a failure', async () => {
  const { result } = renderHook(() => useSave())
  await act(() => result.current.save(() => Promise.reject(new ApiError(0, 'offline')), ''))
  expect(result.current.error).toContain('could not confirm')
})

test('a duration is rounded down to one unit', () => {
  expect([12, 3599, 3600, 172_799, 86_400 * 14].map(duration)).toEqual([
    '12 s',
    '59 min',
    '1 hr',
    '47 hrs',
    '14 days',
  ])
  const now = new Date('2026-01-01T00:00:10Z')
  expect(ago('2026-01-01T00:00:07Z', now)).toBe('Just now')
  expect(ago('2025-12-31T23:59:58Z', now)).toBe('12 s ago')
})
