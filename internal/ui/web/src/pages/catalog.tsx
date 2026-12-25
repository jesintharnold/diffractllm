import { Boxes, RefreshCw, Settings } from 'lucide-react'
import { useState } from 'react'
import { Link } from 'react-router'
import { toast } from 'sonner'
import { Card } from '@/components/card'
import { EmptyState } from '@/components/empty-state'
import { PageBody } from '@/components/layout/page-body'
import { PageHeader } from '@/components/layout/page-header'
import { LineTabs, TabPanel } from '@/components/line-tabs'
import { Button } from '@/components/ui/button'
import {
  pricingOf,
  useCatalogSettings,
  useCatalogSummary,
  useSyncCatalog,
} from '@/features/catalog/api'
import { CatalogStrip } from '@/features/catalog/catalog-strip'
import { ModelsTab } from '@/features/catalog/models-tab'
import { ProvidersTab } from '@/features/catalog/providers-tab'
import { CatalogSettingsPanel } from '@/features/catalog/settings-panel'
import { formatCount } from '@/lib/format'
import { useUrlState } from '@/lib/use-url-state'

const TABS = [
  { value: 'providers', label: 'Providers' },
  { value: 'models', label: 'Models' },
] as const

// 02 · Model catalog. The tab and the filters are in the address.
export default function CatalogPage() {
  const { get, set } = useUrlState()
  const tab = get('tab') === 'models' ? 'models' : 'providers'
  const [settingsOpen, setSettingsOpen] = useState(false)
  const summary = useCatalogSummary()
  const settings = useCatalogSettings()
  const { sync, syncing: waiting } = useSyncCatalog((outcome) => {
    if (outcome.ok) toast.success(`Catalog synced: ${formatCount(outcome.models)} models`)
    else toast.error(`Catalog sync failed: ${outcome.error}`)
  })
  const syncing = waiting || Boolean(summary.data?.syncing)
  const none = summary.data?.providers.length === 0

  const note =
    tab === 'providers'
      ? 'Usage in the last 24 hrs'
      : pricingOf(get('price')) !== 'unpriced'
        ? 'Prices per 1M tokens, USD'
        : settings.data &&
          (settings.data.missing_price === 'reject'
            ? 'Requests to these models are rejected'
            : 'Requests to these models are charged $0.00')

  return (
    <>
      <PageHeader
        title="Model catalog"
        actions={
          <>
            <Button
              variant="outline"
              onClick={() => {
                setSettingsOpen(true)
              }}
            >
              <Settings className="text-muted-foreground" />
              Catalog settings
            </Button>
            <Button variant="outline" pending={syncing} onClick={sync}>
              {!syncing && <RefreshCw className="text-muted-foreground" />}
              {syncing ? 'Syncing' : 'Sync now'}
            </Button>
          </>
        }
      />
      <PageBody>
        {!none && <CatalogStrip syncing={syncing} />}
        <LineTabs
          label="Catalog"
          value={tab}
          onChange={(next) => {
            // The filters belong to the models, so they go with that tab.
            set({
              tab: next === 'models' ? next : '',
              q: '',
              provider: '',
              type: '',
              price: '',
              page: '',
            })
          }}
          tabs={TABS}
          note={!none && note}
        >
          {none ? (
            <TabPanel value={tab}>
              <Card>
                <EmptyState
                  icon={Boxes}
                  title="No providers yet"
                  action={
                    <Button asChild>
                      <Link to="/models/api-keys">Add API key</Link>
                    </Button>
                  }
                >
                  Add an API key for OpenAI or Azure to see its models here.
                </EmptyState>
              </Card>
            </TabPanel>
          ) : (
            <>
              <TabPanel value="providers">
                <ProvidersTab />
              </TabPanel>
              <TabPanel value="models">
                <ModelsTab />
              </TabPanel>
            </>
          )}
        </LineTabs>
      </PageBody>
      <CatalogSettingsPanel open={settingsOpen} onOpenChange={setSettingsOpen} />
    </>
  )
}
