import { ArrowRight, Tag } from 'lucide-react'
import { useDeferredValue, useId, useState } from 'react'
import { Combobox } from '@/components/combobox'
import { ConfirmDialog } from '@/components/confirm-dialog'
import { DetailsList } from '@/components/details-list'
import { Disclosure } from '@/components/disclosure'
import { KindTag } from '@/components/kind-tag'
import { Segmented } from '@/components/segmented'
import { PanelForm, PanelGroup, SidePanel } from '@/components/side-panel'
import { useUnsavedChanges } from '@/components/unsaved-changes'
import { Button } from '@/components/ui/button'
import { Field } from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Skeleton } from '@/components/ui/skeleton'
import { Textarea } from '@/components/ui/textarea'
import { useCatalogSummary } from '@/features/catalog/api'
import { useKeyList } from '@/features/keys/api'
import {
  useBasePrices,
  useCreateOverride,
  useDeleteOverride,
  useModelSearch,
  useUpdateOverride,
  type ModelOption,
  type Override,
  type PricingFields,
  type Scope,
} from '@/features/pricing/api'
import {
  changeText,
  fieldSections,
  plain,
  pricingJSON,
  rateFields,
  rateText,
  shownRate,
  typedRate,
  type FieldInfo,
} from '@/features/pricing/fields'
import { AppliesTo } from '@/features/pricing/scope-tag'
import { formatUSD } from '@/lib/format'
import { providerLabel } from '@/lib/provider-colors'
import { useSave } from '@/lib/use-save'
import { cn } from '@/lib/utils'

const SCOPES = [
  { value: 'virtualkey', label: 'Virtual key' },
  { value: 'provider', label: 'Provider' },
  { value: 'global', label: 'All requests' },
] as const

const MODES = [
  { value: 'form', label: 'Form' },
  { value: 'json', label: 'JSON' },
] as const

// Rates that most prices do not touch: they stand behind one line.
const isExtra = (key: string) => /_(batches|priority|flex|fast)|_above_/.test(key)

type Texts = Record<string, string> // field → what the box shows; '' stays at the base price

const toTexts = (p: PricingFields): Texts =>
  Object.fromEntries(
    Object.entries(rateFields(p)).flatMap(([key, rate]) =>
      rate === undefined ? [] : [[key, plain(shownRate(key, rate))]],
    ),
  )

function readJSON(text: string): PricingFields | undefined {
  try {
    const value = JSON.parse(text) as unknown
    if (!value || typeof value !== 'object' || Array.isArray(value)) return undefined
    return Object.values(value).every((n) => typeof n === 'number' && n >= 0)
      ? (value as PricingFields)
      : undefined
  } catch {
    return undefined
  }
}

// Base price, custom price and the difference, one row per rate of the model.
function PriceRows({
  label,
  fields,
  base,
  texts,
  problem,
  onChange,
}: {
  label: string
  fields: FieldInfo[]
  base: PricingFields
  texts: Texts
  problem: (key: string) => string | undefined
  onChange: (key: string, text: string) => void
}) {
  const id = useId()
  return (
    <table className="w-full table-fixed text-sm">
      <caption className="sr-only">{label}</caption>
      <thead>
        <tr className="h-8 text-left text-2xs font-semibold tracking-[0.06em] text-muted-foreground uppercase [&_th]:font-semibold">
          <th scope="col">Rate</th>
          <th scope="col" className="w-24 text-right">
            Base
          </th>
          <th scope="col" className="w-36 pl-4 text-right">
            Custom
          </th>
          <th scope="col" className="w-20 text-right">
            Change
          </th>
        </tr>
      </thead>
      <tbody className="divide-y border-t">
        {fields.map(({ key, label: name }) => {
          const text = texts[key] ?? ''
          const wrong = problem(key)
          return (
            <tr key={key} className="align-top [&>*]:py-1.5">
              <th scope="row" className="pr-2 text-left font-normal" title={key}>
                <span className="flex min-h-9 items-center">{name}</span>
              </th>
              <td className="text-right font-mono text-xs leading-9 text-muted-foreground">
                {base[key] === undefined ? '–' : rateText(key, base[key])}
              </td>
              <td className="pl-4">
                <Input
                  prefix="$"
                  inputMode="decimal"
                  aria-label={`Custom price, ${name}`}
                  aria-invalid={Boolean(wrong)}
                  aria-describedby={wrong ? `${id}-${key}` : undefined}
                  value={text}
                  placeholder={base[key] === undefined ? '0.00' : plain(shownRate(key, base[key]))}
                  onChange={(e) => {
                    onChange(key, e.target.value)
                  }}
                  className="text-right font-mono text-xs"
                />
                {wrong && (
                  <p id={`${id}-${key}`} className="pt-1 text-xs text-status-5xx-text">
                    {wrong}
                  </p>
                )}
              </td>
              <td
                className={cn(
                  'text-right font-mono text-xs leading-9',
                  !text && 'text-muted-foreground',
                )}
              >
                {changeText(base[key], typedRate(key, text))}
              </td>
            </tr>
          )
        })}
      </tbody>
    </table>
  )
}

function PriceForm({ editing, onDone }: { editing: Override | null; onDone: () => void }) {
  const summary = useCatalogSummary()
  const keys = useKeyList().data?.virtual_keys
  const create = useCreateOverride()
  const update = useUpdateOverride()
  const remove = useDeleteOverride()
  const { save, pending, error } = useSave()
  const deletion = useSave()

  const [name, setName] = useState(editing?.name ?? '')
  const [scope, setScope] = useState<Scope>(editing?.scope_type ?? 'virtualkey')
  const [provider, setProvider] = useState(editing?.scope_provider ?? '')
  const [vk, setVk] = useState(editing?.scope_virtual_key_id ?? '')
  const [model, setModel] = useState<ModelOption | null>(editing)
  const [texts, setTexts] = useState<Texts>(toTexts(editing?.pricing ?? {}))
  const [percent, setPercent] = useState('')
  const [json, setJson] = useState<string | null>(null) // null: the form is shown
  const [query, setQuery] = useState('')
  const [asking, setAsking] = useState(false)

  const found = useModelSearch(
    useDeferredValue(query.trim()),
    scope === 'provider' ? provider : '',
    !editing,
  )
  const [lookup] = useBasePrices(model ? [model] : [])
  const bases = (lookup?.data ?? [])
    .filter((m) => scope !== 'provider' || m.provider === provider)
    .map((m) => rateFields(m.pricing))
  const base = bases[0] ?? {}

  const typed: PricingFields = Object.fromEntries(
    Object.entries(texts).map(([key, text]) => [key, typedRate(key, text)]),
  )
  const fields = fieldSections([base], { ...typed, ...editing?.pricing }).flatMap((s) => s.fields)
  const main = fields.filter((f) => !isExtra(f.key))
  const extra = fields.filter((f) => isExtra(f.key))
  const atBase = extra.filter((f) => !texts[f.key]).length

  // The server keeps a price that is left out of a change, so a stored one cannot be emptied here.
  const problem = (key: string) => {
    if (!texts[key]) {
      return editing?.pricing[key] === undefined
        ? undefined
        : 'Enter a price. The base price is allowed.'
    }
    return typed[key] === undefined ? 'Enter 0 or more' : undefined
  }

  const fromJSON = json === null ? undefined : readJSON(json)
  const pricing = json === null ? typed : fromJSON
  const wrong = json === null ? fields.some((f) => problem(f.key)) : !fromJSON
  const empty = !Object.values(pricing ?? {}).some((v) => v !== undefined)
  const target = scope === 'provider' ? provider : scope === 'virtualkey' ? vk : 'all'
  const changed = useUnsavedChanges([name, scope, provider, vk, model, texts, json && fromJSON])

  const pick = (next: ModelOption | null) => {
    setModel(next)
    setTexts({})
    setPercent('')
    setJson(null)
  }

  // Sets each of the visible rates to its base price plus or minus the percentage.
  const changeAll = (text: string) => {
    setPercent(text)
    const by = /^[+\-−]?\d+(\.\d+)?$/.test(text.trim()) ? Number(text.replace('−', '-')) : NaN
    if (!(by >= -100)) return
    setTexts({
      ...texts,
      ...toTexts(
        Object.fromEntries(
          main.flatMap(({ key }) =>
            base[key] === undefined
              ? []
              : [[key, Number((base[key] * (1 + by / 100)).toPrecision(12))]],
          ),
        ),
      ),
    })
  }

  const submit = () =>
    save(
      () =>
        editing
          ? update.mutateAsync({ id: editing.id, pricing: pricing ?? {} })
          : create.mutateAsync({
              name: name.trim(),
              model_name: model?.model_name ?? '',
              model_type: model?.model_type ?? '',
              pricing: pricing ?? {},
              scope_type: scope,
              ...(scope === 'provider' && { scope_provider: provider }),
              ...(scope === 'virtualkey' && { scope_virtual_key_id: vk }),
            }),
      editing ? 'Custom price saved' : 'Custom price added',
      onDone,
    )

  const input = base.input_cost_per_token
  const output = base.output_cost_per_token
  const cost = (p: PricingFields) =>
    formatUSD(
      1000 * (p.input_cost_per_token ?? input ?? 0) +
        500 * (p.output_cost_per_token ?? output ?? 0),
    ).value

  const keyName = keys?.find((k) => k.id === vk)?.client_id
  const payer =
    scope === 'virtualkey'
      ? `${keyName ?? 'this key'} pays`
      : scope === 'provider'
        ? `${providerLabel(provider)} requests pay`
        : 'every request pays'

  return (
    <PanelForm
      submit={editing ? 'Save' : 'Add price'}
      pending={pending}
      disabled={!changed || wrong || empty || !name.trim() || !model || !target}
      error={error}
      onSubmit={() => void submit()}
      start={
        editing && (
          <Button
            variant="danger"
            disabled={pending}
            onClick={() => {
              setAsking(true)
            }}
          >
            Delete
          </Button>
        )
      }
    >
      {editing ? (
        <div className="flex flex-col gap-3">
          <DetailsList
            items={[
              { label: 'Applies to', value: <AppliesTo price={editing} keyName={keyName} /> },
              {
                label: 'Model',
                value: (
                  <span className="inline-flex max-w-full items-center gap-2">
                    <span className="truncate">{editing.model_name}</span>
                    <KindTag kind={editing.model_type} />
                  </span>
                ),
              },
            ]}
          />
          <p className="text-xs text-muted-foreground">
            To change the key or the model, delete this price and add a new one.
          </p>
        </div>
      ) : (
        <>
          <Field label="Name">
            <Input
              value={name}
              placeholder="Acme gpt-4o discount"
              onChange={(e) => {
                setName(e.target.value)
              }}
            />
          </Field>
          <Field label="Applies to">
            <Segmented
              fill
              label="Applies to"
              value={scope}
              options={SCOPES}
              onChange={(next) => {
                // Another provider may not have the model, so the choice starts again.
                setScope(next)
                pick(null)
              }}
            />
          </Field>
          <div className={cn('grid gap-3', scope !== 'global' && 'sm:grid-cols-2')}>
            {scope === 'virtualkey' && (
              <Field label="Virtual key">
                <Select value={vk} onValueChange={setVk}>
                  <SelectTrigger>
                    <SelectValue placeholder="Choose a key" />
                  </SelectTrigger>
                  <SelectContent position="popper" className="max-h-72">
                    {(keys ?? []).map((k) => (
                      <SelectItem key={k.id} value={k.id}>
                        {k.client_id}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </Field>
            )}
            {scope === 'provider' && (
              <Field label="Provider">
                <Select
                  value={provider}
                  onValueChange={(p) => {
                    setProvider(p)
                    pick(null)
                  }}
                >
                  <SelectTrigger>
                    <SelectValue placeholder="Choose a provider" />
                  </SelectTrigger>
                  <SelectContent position="popper">
                    {(summary.data?.providers ?? []).map((p) => (
                      <SelectItem key={p} value={p}>
                        {providerLabel(p)}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </Field>
            )}
            <Field label="Model">
              <Combobox
                value={model ? `${model.model_name}/${model.model_type}` : ''}
                label={model?.model_name}
                disabled={scope === 'provider' && !provider}
                placeholder={
                  scope === 'provider' && !provider ? 'Choose a provider first' : 'Search models'
                }
                query={query}
                onQuery={setQuery}
                searching={found.isFetching}
                options={(found.data ?? []).map((m) => ({
                  value: `${m.model_name}/${m.model_type}`,
                  label: m.model_name,
                  note: m.model_type.replaceAll('_', ' '),
                }))}
                onChange={(next) => {
                  pick(found.data?.find((m) => `${m.model_name}/${m.model_type}` === next) ?? null)
                }}
              />
            </Field>
          </div>
        </>
      )}

      {model && (
        <PanelGroup
          title="Prices"
          note={json === null ? 'USD per 1M tokens' : 'USD per token, as the API takes them'}
          end={
            <Segmented
              label="Edit prices as"
              value={json === null ? 'form' : 'json'}
              options={MODES}
              onChange={(next) => {
                if (next === 'json') setJson(pricingJSON(typed))
                else {
                  if (fromJSON) setTexts(toTexts(fromJSON))
                  setJson(null)
                }
              }}
            />
          }
        >
          {json !== null ? (
            <Field
              label="Custom prices"
              error={fromJSON ? undefined : 'This is not a list of prices'}
            >
              <Textarea
                spellCheck={false}
                value={json}
                onChange={(e) => {
                  setJson(e.target.value)
                }}
                className="font-mono text-xs"
              />
            </Field>
          ) : lookup?.isPending ? (
            <div className="flex flex-col gap-2">
              <Skeleton className="h-9" />
              <Skeleton className="h-9" />
            </div>
          ) : (
            <>
              <div className="flex items-center gap-2.5 rounded-lg border bg-secondary px-3.5 py-2">
                <label htmlFor="price-change" className="text-sm font-medium">
                  Change all by
                </label>
                <Input
                  id="price-change"
                  unit="%"
                  inputMode="text"
                  value={percent}
                  placeholder="0"
                  onChange={(e) => {
                    changeAll(e.target.value)
                  }}
                  className="w-24 font-mono text-xs"
                />
                <span className="text-xs text-muted-foreground">Use + for a markup</span>
              </div>
              <PriceRows
                label="Prices"
                fields={main}
                base={base}
                texts={texts}
                problem={problem}
                onChange={(key, text) => {
                  setTexts({ ...texts, [key]: text })
                }}
              />
              {extra.length > 0 && (
                <Disclosure
                  title={
                    extra.every((f) => /_(batches|priority)$/.test(f.key))
                      ? 'Batch and priority'
                      : 'Batch, priority and long prompts'
                  }
                  note={`${String(atBase)} at base price`}
                  startOpen={atBase < extra.length}
                >
                  <PriceRows
                    label="More prices"
                    fields={extra}
                    base={base}
                    texts={texts}
                    problem={problem}
                    onChange={(key, text) => {
                      setTexts({ ...texts, [key]: text })
                    }}
                  />
                </Disclosure>
              )}
            </>
          )}
          {pricing && input !== undefined && output !== undefined && (
            <p className="flex flex-wrap items-center gap-x-2 text-xs text-muted-foreground">
              Example: 1,000 tokens in, 500 out
              <span className="ml-auto inline-flex items-center gap-2 font-mono">
                {cost({})}
                <ArrowRight className="size-3" aria-label="becomes" />
                <span className="font-semibold text-foreground">{cost(pricing)}</span>
              </span>
            </p>
          )}
        </PanelGroup>
      )}

      {editing && (
        <ConfirmDialog
          open={asking}
          onOpenChange={setAsking}
          title={`Delete “${editing.name}”?`}
          text={`From the next request, ${payer} the base price for ${editing.model_name}. Past requests keep their cost.`}
          confirm="Delete price"
          pending={deletion.pending}
          error={deletion.error}
          onConfirm={() =>
            void deletion.save(() => remove.mutateAsync(editing.id), 'Custom price deleted', onDone)
          }
        >
          <div className="rounded-lg border bg-secondary px-3.5 py-3">
            <DetailsList
              items={fields.flatMap(({ key, label }) => {
                const now = editing.pricing[key]
                return now === undefined
                  ? []
                  : [
                      {
                        label,
                        value: (
                          <span className="inline-flex items-center gap-2 font-mono text-xs">
                            <span className="text-muted-foreground">{rateText(key, now)}</span>
                            <ArrowRight
                              className="size-3 text-muted-foreground"
                              aria-label="becomes"
                            />
                            {base[key] === undefined ? 'Not charged' : rateText(key, base[key])}
                          </span>
                        ),
                      },
                    ]
              })}
            />
          </div>
        </ConfirmDialog>
      )}
    </PanelForm>
  )
}

// Add or edit one custom price.
export function PricePanel({
  open,
  editing,
  onOpenChange,
}: {
  open: boolean
  editing: Override | null
  onOpenChange: (open: boolean) => void
}) {
  return (
    <SidePanel
      open={open}
      onOpenChange={onOpenChange}
      icon={<Tag className="size-4" />}
      title={editing ? 'Edit custom price' : 'Add custom price'}
      subtitle={editing?.name ?? 'Anything you leave empty stays at the base price'}
    >
      <PriceForm
        editing={editing}
        onDone={() => {
          onOpenChange(false)
        }}
      />
    </SidePanel>
  )
}
