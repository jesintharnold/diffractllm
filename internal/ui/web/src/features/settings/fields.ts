import { formatCount } from '@/lib/format'

// One setting: its key in the settings of the server, what it says on the page and what it accepts.
export type SettingField = {
  key: string
  label: string
  name?: string // the full name, where the card around it is not there to help: "Budget flush interval"
  detail: string
} & (
  | { kind: 'number'; unit: string; short?: string; min: number; max: number }
  | { kind: 'switch' }
  | { kind: 'choice'; options: readonly { value: string; label: string }[] }
)

export type Values = Record<string, string | number | boolean>
export type Draft = Record<string, string | boolean> // a number is the text of its box

const grouped = (n: number) => n.toLocaleString('en-US')
const numberOf = (text: string) =>
  /^[\d,]+$/.test(text.trim()) ? Number(text.replaceAll(',', '')) : NaN

export const toDraft = (values: Values): Draft =>
  Object.fromEntries(
    Object.entries(values).map(([k, v]) => [k, typeof v === 'number' ? grouped(v) : v]),
  )

// Every setting goes back, also one that the page does not show: a save replaces them all.
export const toValues = (draft: Draft, fields: SettingField[]): Values => ({
  ...draft,
  ...Object.fromEntries(
    fields.filter((f) => f.kind === 'number').map((f) => [f.key, numberOf(String(draft[f.key]))]),
  ),
})

export function mistake(field: SettingField, value: string | boolean | undefined) {
  if (field.kind !== 'number') return undefined
  const n = numberOf(String(value))
  return n >= field.min && n <= field.max
    ? undefined
    : `Between ${grouped(field.min)} and ${grouped(field.max)}`
}

// "30 s" · "90 days" · "On" · "Errors only"
export function valueText(field: SettingField, value: string | number | boolean | undefined) {
  if (field.kind === 'switch') return value ? 'On' : 'Off'
  if (field.kind === 'choice') {
    return field.options.find((o) => o.value === value)?.label ?? String(value)
  }
  return `${formatCount(Number(value))} ${field.short ?? field.unit}`
}
