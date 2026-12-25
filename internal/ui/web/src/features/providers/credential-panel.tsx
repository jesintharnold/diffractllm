import { useState } from 'react'
import { ConfirmDialog } from '@/components/confirm-dialog'
import { DetailsList } from '@/components/details-list'
import { Disclosure } from '@/components/disclosure'
import { ExpiryPicker } from '@/components/expiry-picker'
import { InlineAlert } from '@/components/inline-alert'
import { ProviderLogo } from '@/components/provider-logo'
import { Segmented } from '@/components/segmented'
import { PanelForm, PanelGroup, SidePanel } from '@/components/side-panel'
import { SwitchRow } from '@/components/switch-row'
import { useUnsavedChanges } from '@/components/unsaved-changes'
import { Button } from '@/components/ui/button'
import { Field } from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import {
  useAllCredentials,
  useCreateCredential,
  useCredentialUsage,
  useDeleteCredential,
  useUpdateCredential,
  type Credential,
} from '@/features/providers/api'
import { secretWord } from '@/features/providers/attention'
import {
  afterDelete,
  mistakes,
  toBody,
  toForm,
  type CredentialForm,
} from '@/features/providers/credential'
import { Deployments } from '@/features/providers/deployments'
import { ModelChips } from '@/features/providers/model-chips'
import { expiresIn, expiryDue } from '@/lib/expiry'
import { formatCount } from '@/lib/format'
import { providerLabel } from '@/lib/provider-colors'
import { useTimezone } from '@/lib/timezone'
import { useSave } from '@/lib/use-save'

const MODES = [
  { value: 'azure_api_key', label: 'API key' },
  { value: 'azure_service_principal', label: 'Entra ID' },
  { value: 'azure_default_credential', label: 'Default credential' },
] as const

const MODELS = [
  { value: 'all', label: 'All models' },
  { value: 'some', label: 'Only selected' },
] as const

// Asks before a credential is deleted, and says where its models go.
function DeleteCredential({
  credential: c,
  open,
  onOpenChange,
  onDone,
}: {
  credential: Credential
  open: boolean
  onOpenChange: (open: boolean) => void
  onDone: () => void
}) {
  const all = useAllCredentials().data ?? []
  const usage = useCredentialUsage(c.provider)
  const remove = useDeleteCredential()
  const update = useUpdateCredential()
  const { save, pending, error } = useSave()
  const requests = usage.data?.get(c.id)?.requests ?? 0
  const label = providerLabel(c.provider)
  return (
    <ConfirmDialog
      open={open}
      onOpenChange={onOpenChange}
      title={`Delete ${c.name}?`}
      text={`${usage.data ? `It served ${formatCount(requests)} ${requests === 1 ? 'request' : 'requests'} in the last 24 hrs. ` : ''}This can't be undone.`}
      confirm="Delete"
      pending={pending}
      error={error}
      onConfirm={() =>
        void save(
          () => remove.mutateAsync({ provider: c.provider, id: c.id }),
          `${c.name} deleted`,
          onDone,
        )
      }
      extra={
        c.enabled && (
          <Button
            variant="outline"
            disabled={pending}
            onClick={() =>
              void save(
                () =>
                  update.mutateAsync({ provider: c.provider, id: c.id, patch: { enabled: false } }),
                `${c.name} is off`,
                onDone,
              )
            }
          >
            Turn off instead
          </Button>
        )
      }
    >
      {c.enabled && (
        <div className="rounded-lg border bg-secondary px-3.5 py-3">
          <DetailsList
            items={afterDelete(c, all).map((g) => ({
              label: g.models,
              value:
                g.to.length > 0 ? (
                  `Move to ${g.to.join(', ')}`
                ) : (
                  <span className="text-status-4xx-text">No other {label} credential</span>
                ),
            }))}
          />
        </div>
      )}
    </ConfirmDialog>
  )
}

function Form({
  provider,
  editing,
  onDone,
}: {
  provider: string
  editing: Credential | null
  onDone: () => void
}) {
  const create = useCreateCredential()
  const update = useUpdateCredential()
  const { save, pending, error } = useSave()
  const { zone } = useTimezone()
  const azure = provider === 'azure'

  const [form, setForm] = useState(() => toForm(provider, editing))
  const [tried, setTried] = useState(false) // mistakes show after the first try to save
  const [asking, setAsking] = useState(false)
  const changed = useUnsavedChanges(form)
  const set = (patch: Partial<CredentialForm>) => {
    setForm({ ...form, ...patch })
  }
  const found = mistakes(form, azure, editing)
  const wrong = tried ? found : {}

  const submit = () => {
    setTried(true)
    if (Object.keys(found).length > 0) return
    const body = toBody(form, azure)
    void save(
      () =>
        editing
          ? update.mutateAsync({
              provider,
              id: editing.id,
              patch: {
                ...body,
                ...(!form.expires && editing.expires_at && { clear_expiry: true }),
              },
            })
          : create.mutateAsync({ provider, ...body }),
      editing ? `${body.name} saved` : `${body.name} added`,
      onDone,
    )
  }

  const usesKey = !azure || form.mode === 'azure_api_key'
  const principal = azure && form.mode === 'azure_service_principal'
  const saved = usesKey
    ? Boolean(editing?.api_key)
    : editing?.settings?.azure?.auth_mode === form.mode &&
      Boolean(editing.settings.azure.client_secret)
  const at = editing?.enabled && editing.expires_at ? new Date(editing.expires_at) : null
  const word = editing ? secretWord(editing) : ''

  const text = (
    key: 'name' | 'endpoint' | 'tenant' | 'clientId' | 'scopes',
    label: string,
    placeholder?: string,
    hint?: string,
  ) => (
    <Field label={label} error={wrong[key]} hint={hint}>
      <Input
        value={form[key]}
        placeholder={placeholder}
        autoComplete="off"
        spellCheck={false}
        onChange={(e) => {
          set({ [key]: e.target.value })
        }}
      />
    </Field>
  )
  const secret = (key: 'apiKey' | 'secret', label: string) => (
    <Field
      label={label}
      error={wrong[key]}
      hint={saved ? 'Saved. Type a new one to replace it.' : 'Stored encrypted, never shown again'}
    >
      <Input
        type="password"
        autoComplete="new-password"
        value={form[key]}
        placeholder={saved ? '••••••••••••' : undefined}
        onChange={(e) => {
          set({ [key]: e.target.value })
        }}
      />
    </Field>
  )
  const expires = (label: string) => (
    <Field label={label}>
      <ExpiryPicker
        value={form.expires ? new Date(form.expires) : null}
        onChange={(next) => {
          set({ expires: next?.toISOString() ?? null })
        }}
      />
    </Field>
  )

  return (
    <PanelForm
      submit={editing ? 'Save' : 'Add credential'}
      pending={pending}
      disabled={editing !== null && !changed}
      error={error}
      onSubmit={submit}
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
      {at && expiryDue(editing?.expires_at, zone) && (
        <InlineAlert
          tone="warn"
          title={
            at <= new Date()
              ? `This ${word} has expired.`
              : `This ${word} expires ${expiresIn(at, zone)}.`
          }
        >
          Replace it and set the new date.
        </InlineAlert>
      )}
      {text('name', 'Name', `${provider}-prod`)}
      {azure && (
        <Field
          label="Sign-in"
          hint={
            form.mode === 'azure_default_credential'
              ? 'Uses the managed identity of the machine, its environment, or the Azure CLI'
              : undefined
          }
        >
          <Segmented
            fill
            label="Sign-in"
            value={form.mode}
            options={MODES}
            onChange={(mode) => {
              set({ mode })
            }}
          />
        </Field>
      )}
      {principal && (
        <div className="grid gap-3 sm:grid-cols-2">
          {text('tenant', 'Tenant ID')}
          {text('clientId', 'Client ID')}
        </div>
      )}
      <div className="grid gap-3 sm:grid-cols-2">
        {usesKey
          ? secret('apiKey', 'API key')
          : principal
            ? secret('secret', 'Client secret')
            : text('clientId', 'Client ID', 'Only for a user-assigned identity')}
        {expires(principal ? 'Secret expires' : 'Expires')}
      </div>
      {text(
        'endpoint',
        'Endpoint',
        azure ? 'https://my-resource.openai.azure.com' : 'https://api.openai.com',
        azure ? undefined : 'Only the host. The gateway adds /v1 itself.',
      )}
      {azure && (
        <PanelGroup title="Deployments" note="What Azure calls each model">
          <Deployments
            rows={form.deployments}
            error={wrong.deployments}
            onChange={(deployments) => {
              set({ deployments })
            }}
          />
        </PanelGroup>
      )}
      <Field label="Models this credential can serve">
        <Segmented
          fill
          label="Models this credential can serve"
          value={form.allModels ? 'all' : 'some'}
          options={MODELS}
          onChange={(next) => {
            set({ allModels: next === 'all' })
          }}
        />
      </Field>
      {!form.allModels && (
        <Field label="Selected models" error={wrong.allowed}>
          <ModelChips
            provider={provider}
            value={form.allowed}
            onChange={(allowed) => {
              set({ allowed })
            }}
          />
        </Field>
      )}
      <Disclosure
        title="More options"
        note={azure && !usesKey ? 'Scope, blocked models' : 'Blocked models'}
        startOpen={form.blocked.length > 0 || form.scopes !== ''}
      >
        {azure &&
          !usesKey &&
          text(
            'scopes',
            'Scope',
            'https://cognitiveservices.azure.com/.default',
            'Leave empty for the usual one',
          )}
        <Field label="Blocked models">
          <ModelChips
            provider={provider}
            value={form.blocked}
            onChange={(blocked) => {
              set({ blocked })
            }}
          />
        </Field>
      </Disclosure>
      {editing && (
        <>
          <SwitchRow
            title="On"
            detail="Turn off to stop using it without deleting it."
            checked={form.enabled}
            onChange={(enabled) => {
              set({ enabled })
            }}
          />
          <DeleteCredential
            credential={editing}
            open={asking}
            onOpenChange={setAsking}
            onDone={onDone}
          />
        </>
      )}
    </PanelForm>
  )
}

// Add or edit one credential; the fields follow the provider.
export function CredentialPanel({
  provider,
  editing,
  open,
  onOpenChange,
}: {
  provider: string
  editing: Credential | null
  open: boolean
  onOpenChange: (open: boolean) => void
}) {
  return (
    <SidePanel
      open={open}
      onOpenChange={onOpenChange}
      icon={<ProviderLogo provider={provider} />}
      title={editing ? 'Edit credential' : 'Add credential'}
      subtitle={editing ? `${providerLabel(provider)}, ${editing.name}` : providerLabel(provider)}
    >
      <Form
        provider={provider}
        editing={editing}
        onDone={() => {
          onOpenChange(false)
        }}
      />
    </SidePanel>
  )
}
