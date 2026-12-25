import { useSyncExternalStore } from 'react'

// One per-viewer choice in localStorage, shared by every component that reads it. Storage can be
// blocked: the choice then holds until the page is reloaded. `read` turns whatever is stored
// (null when nothing is) into a valid value.
export function stored<T>(key: string, read: (raw: unknown) => T) {
  const listeners = new Set<() => void>()
  let current: { value: T } | null = null

  const get = (): T => {
    if (!current) {
      let raw: unknown = null
      try {
        raw = JSON.parse(localStorage.getItem(key) ?? 'null')
      } catch {
        // blocked or unreadable: `read` gives the default
      }
      current = { value: read(raw) }
    }
    return current.value
  }

  const set = (value: T) => {
    current = { value }
    try {
      localStorage.setItem(key, JSON.stringify(value))
    } catch {
      // not kept after a reload
    }
    for (const listener of listeners) listener()
  }

  const subscribe = (listener: () => void) => {
    listeners.add(listener)
    return () => {
      listeners.delete(listener)
    }
  }

  return { get, set, use: () => useSyncExternalStore(subscribe, get) }
}
