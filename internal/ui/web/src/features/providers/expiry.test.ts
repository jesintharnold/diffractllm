import { expect, test } from 'vitest'
import { expiryDue, expiryText, issueOf } from '@/features/providers/attention'
import type { Credential } from '@/features/providers/api'
import { atTime, expiresIn, expiryField, expiryOn, expiryStamp } from '@/features/providers/expiry'

const INDIA = 'Asia/Kolkata' // UTC+05:30
const HAWAII = 'Pacific/Honolulu' // UTC-10:00

// 20:00 UTC on 6 October is already 7 October in India, and still the 6th in Hawaii.
const at = new Date('2026-10-06T20:00:00Z')
const now = new Date('2026-10-04T12:00:00Z')

test('dates and days follow the display zone', () => {
  expect(expiryText(at.toISOString(), INDIA, now)).toBe('Oct 7 · in 3 days')
  expect(expiryText(at.toISOString(), HAWAII, now)).toBe('Oct 6 · in 2 days')
  expect(expiryStamp(at, INDIA, new Date('2026-10-06T12:00:00Z'))).toBe('Oct 7, 01:30')
  expect(expiresIn(at, INDIA, new Date('2026-10-06T14:48:00Z'))).toBe('in 5 h 12 m')
  expect(expiresIn(at, INDIA, at)).toBe('expired')
})

test('a picked day and time are read in the display zone', () => {
  const day = new Date(2026, 9, 7)
  expect(atTime(day, '09:00', INDIA).toISOString()).toBe('2026-10-07T03:30:00.000Z')
  expect(atTime(day, '23:59', HAWAII).toISOString()).toBe('2026-10-08T09:59:59.000Z')
  expect(expiryField(atTime(day, '23:59', HAWAII), HAWAII, now)).toBe('Oct 7, 2026')
  // 09:00 has passed in India, so the pick moves to the end of that day.
  const late = new Date('2026-10-07T06:00:00Z')
  expect(expiryOn(day, '09:00', INDIA, late).toISOString()).toBe('2026-10-07T18:29:59.000Z')
})

test('the seven-day warning counts days in the display zone', () => {
  const edge = '2026-10-11T20:00:00Z' // the 12th in India, the 11th in Hawaii
  expect(expiryDue(edge, INDIA, now)).toBe(false)
  expect(expiryDue(edge, HAWAII, now)).toBe(true)
  const credential = { name: 'main', provider: 'openai', enabled: true, expires_at: edge }
  expect(issueOf(credential as Credential, INDIA, now)).toBeNull()
  expect(issueOf(credential as Credential, HAWAII, now)?.kind).toBe('expiring')
})
