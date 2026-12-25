import { useMutation, useQueryClient, type QueryKey } from '@tanstack/react-query'

// A write that refreshes what it changed. It stays pending until the first key has been read again, so
// a control never falls back to the old value. A delete does not wait: its own page is gone.
export function useWrite<V, R>(
  send: (v: V) => Promise<R>,
  refresh: readonly [QueryKey, ...QueryKey[]],
  { wait = true } = {},
) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: send,
    // Also after a failure: a write without an answer may have been made.
    onSettled: async () => {
      const [first] = refresh.map((queryKey) => queryClient.invalidateQueries({ queryKey }))
      if (wait) await first
    },
  })
}
