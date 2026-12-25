import type {
  Alias,
  AzureAuthMode,
  AzureSettings,
  Credential,
  CredentialUpdate,
} from '@/features/providers/api'
import { DEFAULT_ENDPOINT, isSupported } from '@/features/providers/api'
import { isLive, serves, servesAll } from '@/features/providers/attention'

// One row of the deployment table: the model a client asks for, and what Azure calls it.
export interface Deployment {
  model: string
  deploymentID: string
  protocol: 'openai' | 'anthropic'
  route: 'v1' | 'deployment'
  version: string
}

export const NEW_DEPLOYMENT: Deployment = {
  model: '',
  deploymentID: '',
  protocol: 'openai',
  route: 'v1',
  version: '',
}

// Everything the credential form holds. A stored secret starts empty, and empty keeps it.
export interface CredentialForm {
  name: string
  endpoint: string
  mode: AzureAuthMode
  apiKey: string
  tenant: string
  clientId: string
  secret: string
  scopes: string
  deployments: Deployment[]
  allModels: boolean
  allowed: string[]
  blocked: string[]
  expires: string | null
  enabled: boolean
}

export function toForm(provider: string, c: Credential | null): CredentialForm {
  const azure = c?.settings?.azure
  const allModels = !c || servesAll(c)
  return {
    name: c?.name ?? '',
    endpoint: c?.endpoint ?? (isSupported(provider) ? DEFAULT_ENDPOINT[provider] : ''),
    mode: azure?.auth_mode ?? 'azure_api_key',
    apiKey: '',
    tenant: azure?.tenant_id ?? '',
    clientId: azure?.client_id ?? '',
    secret: '',
    scopes: (azure?.scopes ?? []).join(' '),
    deployments: Object.entries(c?.aliases ?? {}).map(([model, a]) => ({
      model,
      deploymentID: a.deploymentID,
      protocol: a.endpoint_protocol ?? 'openai',
      route: a.route_style ?? 'v1',
      version: a.api_version ?? '',
    })),
    allModels,
    allowed: allModels ? [] : c.allowed_models,
    blocked: c?.blocked_models ?? [],
    expires: c?.expires_at ?? null,
    enabled: c?.enabled ?? true,
  }
}

export const needsVersion = (d: Deployment) => d.protocol === 'openai' && d.route === 'deployment'

export type Mistakes = Partial<Record<keyof CredentialForm, string>>

// What is still wrong, by field. `stored` is the credential being edited: its secrets may stay empty.
export function mistakes(f: CredentialForm, azure: boolean, stored: Credential | null): Mistakes {
  const out: Mistakes = {}
  const before = stored?.settings?.azure
  if (!f.name.trim()) out.name = 'Enter a name'
  if (!/^https?:\/\/\S+$/.test(f.endpoint.trim())) out.endpoint = 'Enter a full URL, https://…'
  if ((!azure || f.mode === 'azure_api_key') && !f.apiKey.trim() && !stored?.api_key) {
    out.apiKey = 'Enter the API key'
  }
  if (azure && f.mode === 'azure_service_principal') {
    if (!f.tenant.trim()) out.tenant = 'Enter the tenant ID'
    if (!f.clientId.trim()) out.clientId = 'Enter the client ID'
    if (!f.secret.trim() && !(before?.auth_mode === f.mode && before.client_secret)) {
      out.secret = 'Enter the client secret'
    }
  }
  if (!f.allModels && f.allowed.length === 0) out.allowed = 'Add at least one model'
  const names = f.deployments.map((d) => d.model.trim())
  if (f.deployments.some((d) => !d.model.trim() || !d.deploymentID.trim())) {
    out.deployments = 'Each row needs a model and a deployment'
  } else if (new Set(names).size !== names.length) {
    out.deployments = 'A model is in the table twice'
  } else if (f.deployments.some((d) => needsVersion(d) && !d.version.trim())) {
    out.deployments = 'The Deployment URL style needs an API version'
  }
  return out
}

const toAliases = (rows: Deployment[]): Record<string, Alias> =>
  Object.fromEntries(
    rows.map((d) => [
      d.model.trim(),
      {
        deploymentID: d.deploymentID.trim(),
        endpoint_protocol: d.protocol,
        ...(d.protocol === 'openai' && { route_style: d.route }),
        ...(needsVersion(d) && { api_version: d.version.trim() }),
      },
    ]),
  )

function toAzure(f: CredentialForm): AzureSettings {
  if (f.mode === 'azure_api_key') return { auth_mode: f.mode }
  const scopes = f.scopes.split(/[\s,]+/).filter(Boolean)
  const principal = f.mode === 'azure_service_principal'
  return {
    auth_mode: f.mode,
    ...(principal && { tenant_id: f.tenant.trim() }),
    ...(principal && f.secret && { client_secret: f.secret }),
    ...(f.clientId.trim() && { client_id: f.clientId.trim() }),
    ...(scopes.length > 0 && { scopes }),
  }
}

// The body of a create and of a change. A secret that was left empty is not sent, so it stays.
export function toBody(f: CredentialForm, azure: boolean) {
  return {
    name: f.name.trim(),
    enabled: f.enabled,
    endpoint: f.endpoint.trim(),
    allowed_models: f.allModels ? ['*'] : f.allowed,
    blocked_models: f.blocked,
    aliases: toAliases(f.deployments),
    ...(azure && { settings: { azure: toAzure(f) } }),
    ...((!azure || f.mode === 'azure_api_key') && f.apiKey && { api_key: f.apiKey }),
    ...(f.expires && { expires_at: f.expires }),
  } satisfies CredentialUpdate
}

// Where the models of a credential go when it is gone: "gpt-4o → Move to azure-westeu".
export function afterDelete(c: Credential, all: Credential[]) {
  const others = all.filter((o) => o.id !== c.id && o.provider === c.provider && isLive(o))
  const mapped = Object.keys(c.aliases ?? {})
  const models = servesAll(c) ? mapped : c.allowed_models
  if (models.length === 0) {
    return [{ models: 'All models', to: others.map((o) => o.name) }]
  }
  const groups = new Map<string, { models: string[]; to: string[] }>()
  for (const model of models) {
    const to = others.filter((o) => serves(o, model)).map((o) => o.name)
    const group = groups.get(to.join()) ?? { models: [], to }
    group.models.push(model)
    groups.set(to.join(), group)
  }
  return [...groups.values()].map((g) => ({ models: g.models.join(', '), to: g.to }))
}
