import { lazy } from 'react'

// Messages come after an action, so their code loads after the first paint.
export const Toaster = lazy(async () => ({
  default: (await import('@/components/ui/sonner')).Toaster,
}))
