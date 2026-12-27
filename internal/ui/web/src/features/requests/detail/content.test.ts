import { expect, test } from 'vitest'
import { conversationOf, pretty, toolIO } from '@/features/requests/detail/content'

test('Chat Completions: the latest question, the final text, and each call with its result', () => {
  const payload = {
    client_request: {
      messages: [
        { role: 'system', content: 'Be brief.' },
        { role: 'user', content: 'old' },
        { role: 'user', content: [{ type: 'text', text: 'new' }, { type: 'image_url' }] },
        {
          role: 'assistant',
          content: null,
          tool_calls: [{ id: 'a', function: { arguments: '{"x":1}' } }],
        },
        { role: 'tool', tool_call_id: 'a', content: 'done' },
      ],
    },
    client_response: { choices: [{ message: { role: 'assistant', content: 'Yes.' } }] },
  }
  expect(conversationOf(payload)).toEqual({
    system: 'Be brief.',
    prompt: 'new\n[image_url]',
    answer: 'Yes.',
  })
  expect(toolIO(payload).get('a')).toEqual({ input: '{"x":1}', output: 'done' })
})

test('Responses: a tool of the provider has both sides in one item, or no output', () => {
  const io = toolIO({
    client_request: { input: 'hi' },
    client_response: {
      output: [
        { type: 'mcp_call', id: 'm', arguments: '{}', output: 'found', error: null },
        { type: 'web_search_call', id: 'w', action: { query: 'q' } },
      ],
    },
  })
  expect(io.get('m')).toEqual({ input: '{}', output: 'found' })
  expect(io.get('w')).toEqual({ input: { query: 'q' } })
})

test('a body that is not JSON has nothing to read', () => {
  expect(conversationOf({ client_request: '{"messages": [' })).toEqual({
    system: '',
    prompt: '',
    answer: '',
  })
  expect(toolIO(undefined).size).toBe(0)
  expect(pretty('42')).toBe('42')
  expect(pretty('{"a":1}')).toBe('{\n  "a": 1\n}')
})
