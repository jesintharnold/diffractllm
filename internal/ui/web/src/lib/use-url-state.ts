import { useCallback } from 'react'
import { useSearchParams } from 'react-router'

// The filters, tab and page of a screen live in its address, so a reload, a shared link and the Back
// button keep them. An empty value leaves the address.
export function useUrlState() {
  const [params, setParams] = useSearchParams()
  const set = useCallback(
    (patch: Record<string, string>) => {
      setParams(
        (before) => {
          const next = new URLSearchParams(before)
          for (const [key, value] of Object.entries(patch)) {
            if (value) next.set(key, value)
            else next.delete(key)
          }
          return next
        },
        { replace: true, preventScrollReset: true },
      )
    },
    [setParams],
  )
  return { get: (key: string) => params.get(key) ?? '', set }
}

// A 1-based page number from the address; anything else is the first page.
export const pageOf = (text: string) => (/^[1-9]\d{0,6}$/.test(text) ? Number(text) : 1)
