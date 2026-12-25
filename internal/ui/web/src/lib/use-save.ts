import { useCallback, useRef, useState } from 'react'
import { toast } from 'sonner'
import { ApiError } from '@/lib/api'

const reason = (err: unknown) => {
  if (err instanceof ApiError && err.status === 0) {
    return 'We could not confirm this: the gateway did not answer. Check the list before you try again.'
  }
  return err instanceof Error ? err.message : String(err)
}

// What the toast says after a write: "Settings saved", and what that means.
export interface Success {
  title: string
  detail?: string
}

// Runs one write of a form, a dialog or a switch. A second submit while one runs does nothing, and a
// write is never repeated by itself. With `failed` the reason goes to a toast: a switch has no room.
export function useSave(failed?: string) {
  const running = useRef(false)
  const [pending, setPending] = useState(false)
  const [error, setError] = useState<string>()

  const save = useCallback(
    async <T>(
      write: () => Promise<T>,
      success: string | ((result: T) => Success),
      onSaved?: (result: T) => void,
    ) => {
      if (running.current) return
      running.current = true
      setPending(true)
      setError(undefined)
      try {
        const result = await write()
        const said = typeof success === 'string' ? { title: success } : success(result)
        if (said.title) toast.success(said.title, { description: said.detail })
        onSaved?.(result)
      } catch (err) {
        if (failed) toast.error(failed, { description: reason(err) })
        else setError(reason(err))
      } finally {
        running.current = false
        setPending(false)
      }
    },
    [failed],
  )
  return { save, pending, error }
}
