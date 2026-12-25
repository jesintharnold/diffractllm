const REASONS: Record<number, string> = {
  200: 'Success',
  400: 'Bad request',
  401: 'Unauthorized',
  402: 'Payment required',
  403: 'Forbidden',
  404: 'Not found',
  408: 'Timed out',
  413: 'Too large',
  422: 'Not processable',
  429: 'Rate limited',
  499: 'Client left',
  500: 'Server error',
  502: 'Bad gateway',
  503: 'Unavailable',
  504: 'Timed out',
}

export type Tone = 'good' | 'warn' | 'bad' | 'neutral'

export const statusTone = (code: number): Tone =>
  code >= 500 ? 'bad' : code >= 400 ? 'warn' : code >= 200 && code < 300 ? 'good' : 'neutral'

// "Rate limited" for 429; a code without a name of its own gets its class.
export const statusReason = (code: number): string =>
  REASONS[code] ?? (code >= 500 ? 'Server error' : code >= 400 ? 'Client error' : 'Success')
