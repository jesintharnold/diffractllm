import { stored } from '@/lib/stored'

// The columns a viewer hides, kept per list. The last visible column cannot be switched off.
export function columnChoice(storageKey: string, keys: readonly string[], hiddenAtFirst: string[]) {
  const hidden = stored<string[]>(storageKey, (raw) => {
    if (!Array.isArray(raw)) return hiddenAtFirst
    const known = raw.filter((k): k is string => typeof k === 'string' && keys.includes(k))
    return known.length < keys.length ? known : hiddenAtFirst
  })
  return {
    useHidden: hidden.use,
    toggle: (key: string) => {
      const now = hidden.get()
      if (now.includes(key)) hidden.set(now.filter((k) => k !== key))
      else if (now.length < keys.length - 1) hidden.set([...now, key])
    },
    reset: () => {
      hidden.set(hiddenAtFirst)
    },
  }
}

export type ColumnChoice = ReturnType<typeof columnChoice>
