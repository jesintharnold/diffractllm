import { stored } from '@/lib/stored'

export const THEMES = [
  { value: 'dark', label: 'Dark' },
  { value: 'light', label: 'Light' },
  { value: 'classic', label: 'Classic' },
  { value: 'system', label: 'Match system' },
] as const

export type Theme = (typeof THEMES)[number]['value']

const choice = stored<Theme>(
  'diffractllm.theme',
  (raw) => THEMES.find((t) => t.value === raw)?.value ?? 'dark',
)

export const useTheme = choice.use

// public/theme.js owns data-theme: it also follows the system setting. This only tells it the choice.
export function setTheme(next: Theme) {
  choice.set(next)
  window.dispatchEvent(new CustomEvent('diffractllm:theme', { detail: next }))
}
