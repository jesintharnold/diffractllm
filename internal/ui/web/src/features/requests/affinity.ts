import type { Affinity } from '@/features/metrics/api'

// What affinity did, as one word for a table and as a sentence for a card.
const WORDS: Record<Affinity, { word: string; text: string }> = {
  none: { word: 'None', text: 'No session ID' },
  new: { word: 'New', text: 'First of the session' },
  hit: { word: 'Kept', text: 'Kept for session' },
  rebound: { word: 'Moved', text: 'Moved for session' },
  pinned: { word: 'Pinned', text: 'Chosen by the client' },
  skipped: { word: 'Off', text: 'Turned off by the client' },
}

const REASONS: Record<string, string> = {
  ineligible: 'The credential before it could not take this request',
  upstream_failure: 'The credential before it failed',
  store_full: 'The gateway keeps too many sessions to remember this one',
}

export const affinityWord = (a: Affinity) => WORDS[a].word
export const affinityText = (a: Affinity) => WORDS[a].text
export const affinityReason = (reason = '') => REASONS[reason]
