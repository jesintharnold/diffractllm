import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render } from '@testing-library/react'
import type { ReactNode } from 'react'
import { MemoryRouter, Route, Routes } from 'react-router'
import { vi } from 'vitest'
import { TooltipProvider } from '@/components/ui/tooltip'
import { TimezoneContext } from '@/lib/timezone'

export const ZONE = 'Asia/Kolkata'

type Reply = (request: { body: unknown; url: URL }) => unknown

// Answers fetch from a table of "METHOD /path". A reply may be a promise, to hold a request open.
export function serve(routes: Record<string, Reply>) {
  const calls: string[] = []
  vi.stubGlobal('fetch', async (input: URL, init: RequestInit = {}) => {
    const name = `${init.method ?? 'GET'} ${input.pathname}`
    calls.push(name)
    const reply = routes[name]
    if (!reply) return Response.json({ error: `no route ${name}` }, { status: 404 })
    const body: unknown = typeof init.body === 'string' ? JSON.parse(init.body) : undefined
    const answer = await reply({ body, url: input })
    return answer instanceof Response ? answer : Response.json(answer)
  })
  return calls
}

// Renders with the providers every screen needs. `path` holds the route pattern, `at` the address.
export function renderApp(ui: ReactNode, path = '/', at = path) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  const view = render(
    <QueryClientProvider client={client}>
      <TimezoneContext value={{ zone: ZONE, setZone: () => undefined }}>
        <TooltipProvider>
          <MemoryRouter initialEntries={[at]}>
            <Routes>
              <Route path={path} element={ui} />
            </Routes>
          </MemoryRouter>
        </TooltipProvider>
      </TimezoneContext>
    </QueryClientProvider>,
  )
  return { client, ...view }
}
