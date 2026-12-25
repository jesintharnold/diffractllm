import { Plus } from 'lucide-react'
import { useState } from 'react'
import { PageBody } from '@/components/layout/page-body'
import { PageHeader } from '@/components/layout/page-header'
import { Button } from '@/components/ui/button'
import type { Override } from '@/features/pricing/api'
import { PricePanel } from '@/features/pricing/price-panel'
import { PricesTable } from '@/features/pricing/prices-table'

// 03 · Pricing: only the custom prices; the base prices are in the catalog.
export default function PricingPage() {
  const [open, setOpen] = useState(false)
  const [editing, setEditing] = useState<Override | null>(null)
  const show = (price: Override | null) => {
    setEditing(price)
    setOpen(true)
  }

  return (
    <>
      <PageHeader
        title="Pricing"
        actions={
          <Button
            onClick={() => {
              show(null)
            }}
          >
            <Plus />
            Add custom price
          </Button>
        }
      />
      <PageBody>
        <PricesTable onOpen={show} />
      </PageBody>
      <PricePanel open={open} editing={editing} onOpenChange={setOpen} />
    </>
  )
}
