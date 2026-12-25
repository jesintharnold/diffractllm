// Thin client for the gateway admin API: GET JSON, map the `{ "error": "…" }` body to ApiError.
export class ApiError extends Error {
  readonly status: number
  readonly body: unknown

  constructor(status: number, message: string, body?: unknown) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.body = body
  }
}

export type QueryParams = Record<string, string | number | undefined>

async function parse<T>(res: Response): Promise<T> {
  if (!res.ok) {
    const body = (await res.json().catch(() => null)) as { error?: string } | null
    throw new ApiError(res.status, body?.error ?? res.statusText, body)
  }
  if (res.status === 204) return undefined as T // DELETE: no body
  return (await res.json()) as T
}

export async function apiGet<T>(
  path: string,
  params?: QueryParams,
  signal?: AbortSignal,
): Promise<T> {
  const url = new URL(path, window.location.origin)
  for (const [key, value] of Object.entries(params ?? {})) {
    if (value !== undefined && value !== '') url.searchParams.set(key, String(value))
  }
  return parse<T>(await fetch(url, { signal, headers: { Accept: 'application/json' } }))
}

const WRITE_TIMEOUT_MS = 30_000

// POST / PUT / DELETE with an optional JSON body; same error mapping as apiGet. Status 0 means that no
// answer came, so nobody knows whether the write was made.
export async function apiSend<T>(
  method: 'POST' | 'PUT' | 'DELETE',
  path: string,
  body?: unknown,
): Promise<T> {
  const res = await fetch(new URL(path, window.location.origin), {
    method,
    signal: AbortSignal.timeout(WRITE_TIMEOUT_MS),
    headers: {
      Accept: 'application/json',
      ...(body === undefined ? {} : { 'Content-Type': 'application/json' }),
    },
    body: body === undefined ? undefined : JSON.stringify(body),
  }).catch(() => {
    throw new ApiError(0, 'the gateway did not answer')
  })
  return parse<T>(res)
}

// Something that is already gone counts as deleted.
export const apiDelete = (path: string): Promise<undefined> =>
  apiSend<undefined>('DELETE', path).catch((err: unknown) => {
    if (err instanceof ApiError && err.status === 404) return undefined
    throw err
  })
