import { useMutation, useQueryClient, type QueryKey } from '@tanstack/react-query'

// A write that refreshes what it changed. With `wait` it stays pending until the first key has been
// read again, so a control that shows the pending value never falls back to the old one.
export function useWrite<V, R>(
  send: (v: V) => Promise<R>,
  refresh: [QueryKey, ...QueryKey[]],
  { wait = false } = {},
) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: send,
    onSuccess: async () => {
      const [first] = refresh.map((queryKey) => queryClient.invalidateQueries({ queryKey }))
      if (wait) await first
    },
  })
}
