import { expect, test } from 'vitest'
import {
  fromConfigs,
  newDraft,
  rebalance,
  routingProblem,
  toConfigs,
} from '@/features/keys/routing-utils'

const three = rebalance(['openai', 'azure', 'groq'].map(newDraft))

test('shares are percentages on the page and fractions on the server', () => {
  const configs = [
    { provider: 'openai', allowed_models: ['*'], blocked_models: [], weight: 0.125 },
    { provider: 'azure', allowed_models: ['gpt-4o'], blocked_models: [], weight: 0.875 },
  ]
  expect(fromConfigs(configs).map((d) => d.weight)).toEqual(['12.5', '87.5'])
  expect(toConfigs(fromConfigs(configs))).toEqual(configs)
})

test('equal shares always add up to 100', () => {
  expect(three.map((d) => d.weight)).toEqual(['33', '33', '34'])
  expect(routingProblem(three)).toBeNull()
})

test('a routing that the server would refuse says why', () => {
  expect(routingProblem([])).toBe('Add at least one provider')
  expect(routingProblem(three.map((d) => ({ ...d, weight: '50' })))).toContain('add up to 150%')
  expect(routingProblem(three.map((d) => ({ ...d, weight: '' })))).toContain('enter a share')
  expect(routingProblem([{ ...newDraft('openai'), allModels: false }])).toContain('at least one')
})
