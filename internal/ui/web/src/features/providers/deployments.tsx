import { ChevronRight, Plus, Trash2 } from 'lucide-react'
import { useState } from 'react'
import { Segmented } from '@/components/segmented'
import { Button } from '@/components/ui/button'
import { Field } from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { NEW_DEPLOYMENT, needsVersion, type Deployment } from '@/features/providers/credential'
import { cn } from '@/lib/utils'

const APIS = [
  { value: 'openai', label: 'OpenAI' },
  { value: 'anthropic', label: 'Anthropic' },
] as const
const STYLES = [
  { value: 'v1', label: 'v1' },
  { value: 'deployment', label: 'Deployment' },
] as const

const GRID =
  'grid grid-cols-[24px_1fr_1fr_28px] items-center gap-2 px-2.5 sm:grid-cols-[24px_1fr_1fr_92px_28px]'

// Azure names its deployments, so each model that clients ask for is joined to one. A row opens to
// choose the API and the URL style.
export function Deployments({
  rows,
  onChange,
  error,
}: {
  rows: Deployment[]
  onChange: (rows: Deployment[]) => void
  error?: string
}) {
  const [openRow, setOpenRow] = useState(-1)
  const set = (i: number, patch: Partial<Deployment>) => {
    onChange(rows.map((r, j) => (j === i ? { ...r, ...patch } : r)))
  }
  return (
    <div className="flex flex-col gap-1.5">
      <div className={cn('overflow-hidden rounded-lg border', error && 'border-status-5xx')}>
        {rows.length > 0 && (
          <div
            aria-hidden
            className={cn(
              GRID,
              'h-8 bg-secondary text-2xs font-semibold tracking-[0.06em] text-muted-foreground uppercase',
            )}
          >
            <span />
            <span>Model</span>
            <span>Deployment</span>
            <span className="hidden sm:block">API</span>
          </div>
        )}
        {rows.map((d, i) => {
          const open = openRow === i || (needsVersion(d) && !d.version)
          const name = d.model || `row ${String(i + 1)}`
          return (
            <div key={i} className="border-t">
              <div className={cn(GRID, 'py-2')}>
                <button
                  type="button"
                  aria-label={`API of ${name}`}
                  aria-expanded={open}
                  onClick={() => {
                    setOpenRow(open ? -1 : i)
                  }}
                  className="grid size-6 place-items-center rounded-sm text-muted-foreground outline-none hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring"
                >
                  <ChevronRight
                    className={cn(
                      'size-3.5 transition-transform duration-200',
                      open && 'rotate-90',
                    )}
                  />
                </button>
                <Input
                  value={d.model}
                  placeholder="gpt-4o"
                  aria-label={`Model, row ${String(i + 1)}`}
                  aria-invalid={Boolean(error) && !d.model.trim()}
                  onChange={(e) => {
                    set(i, { model: e.target.value })
                  }}
                />
                <Input
                  value={d.deploymentID}
                  placeholder="my-gpt-4o"
                  aria-label={`Deployment, row ${String(i + 1)}`}
                  aria-invalid={Boolean(error) && !d.deploymentID.trim()}
                  onChange={(e) => {
                    set(i, { deploymentID: e.target.value })
                  }}
                />
                <span className="hidden truncate text-xs text-muted-foreground sm:block">
                  {d.protocol === 'anthropic' ? 'Anthropic' : 'OpenAI'}
                </span>
                <button
                  type="button"
                  aria-label={`Remove ${name}`}
                  onClick={() => {
                    onChange(rows.filter((_, j) => j !== i))
                    setOpenRow(-1)
                  }}
                  className="grid size-7 place-items-center rounded-sm text-muted-foreground outline-none hover:text-status-5xx-text focus-visible:ring-2 focus-visible:ring-ring"
                >
                  <Trash2 className="size-3.5" />
                </button>
              </div>
              {open && (
                <div className="grid gap-3 border-t bg-secondary p-3 sm:grid-cols-3">
                  <Field label="API">
                    <Segmented
                      fill
                      label="API"
                      value={d.protocol}
                      options={APIS}
                      onChange={(protocol) => {
                        set(i, { protocol })
                      }}
                    />
                  </Field>
                  {d.protocol === 'openai' && (
                    <Field label="URL style">
                      <Segmented
                        fill
                        label="URL style"
                        value={d.route}
                        options={STYLES}
                        onChange={(route) => {
                          set(i, { route })
                          setOpenRow(i)
                        }}
                      />
                    </Field>
                  )}
                  {needsVersion(d) && (
                    <Field
                      label="API version"
                      error={error && !d.version.trim() ? 'Enter a version' : undefined}
                    >
                      <Input
                        value={d.version}
                        placeholder="2024-10-21"
                        onFocus={() => {
                          setOpenRow(i)
                        }}
                        onChange={(e) => {
                          set(i, { version: e.target.value })
                        }}
                      />
                    </Field>
                  )}
                </div>
              )}
            </div>
          )
        })}
        <Button
          type="button"
          variant="ghost"
          className={cn('w-full justify-start rounded-none', rows.length > 0 && 'border-t')}
          onClick={() => {
            onChange([...rows, NEW_DEPLOYMENT])
          }}
        >
          <Plus />
          Add deployment
        </Button>
      </div>
      {error && <p className="text-xs text-status-5xx-text">{error}</p>}
    </div>
  )
}
