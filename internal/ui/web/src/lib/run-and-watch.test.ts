import { expect, test, vi } from 'vitest'
import { runAndWatch } from '@/lib/run-and-watch'

test('one failed read does not end the watch', async () => {
  const read = vi
    .fn<() => Promise<string>>()
    .mockResolvedValueOnce('before')
    .mockRejectedValueOnce(new Error('connection lost'))
    .mockResolvedValue('after')
  const settled = await runAndWatch({
    trigger: () => Promise.resolve(),
    read,
    probe: (lastRunAt) => ({ running: false, lastRunAt }),
    everyMs: 1,
    giveUpMs: 1000,
  })
  expect(settled).toBe('after')
})
