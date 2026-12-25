import { expect, test } from 'vitest'
import { mistake, toDraft, toValues, type SettingField } from '@/features/settings/fields'

const size: SettingField = {
  key: 'size',
  label: 'Buffer size',
  detail: '',
  kind: 'number',
  unit: 'requests',
  min: 100,
  max: 1_000_000,
}

test('a save sends numbers as numbers, and also what the page does not show', () => {
  const draft = toDraft({ size: 5000, hidden: true })
  expect(draft.size).toBe('5,000')
  expect(toValues({ ...draft, size: '12,000' }, [size])).toEqual({ size: 12_000, hidden: true })
})

test('a number outside its range, or no number, is a mistake', () => {
  expect(mistake(size, '100')).toBeUndefined()
  for (const wrong of ['99', '1,000,001', '', '1.5', '-200', 'many']) {
    expect(mistake(size, wrong)).toBe('Between 100 and 1,000,000')
  }
})
