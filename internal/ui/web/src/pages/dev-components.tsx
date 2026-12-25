import { Boxes } from 'lucide-react'
import { useState, type ReactNode } from 'react'
import { Card, CardHeader } from '@/components/card'
import { TimeChart, TimeChartSkeleton, type ChartType } from '@/components/charts/time-chart'
import { EmptyState } from '@/components/empty-state'
import { InlineAlert } from '@/components/inline-alert'
import { KindTag } from '@/components/kind-tag'
import { KpiStrip } from '@/components/kpi-strip'
import { PageBody } from '@/components/layout/page-body'
import { PageHeader } from '@/components/layout/page-header'
import { NeedsAttention } from '@/components/needs-attention'
import { OptionMenu } from '@/components/option-menu'
import { ProviderName } from '@/components/provider-name'
import { Segmented } from '@/components/segmented'
import { HttpStatus, StatusPill } from '@/components/status-pill'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { Switch } from '@/components/ui/switch'
import { formatCount } from '@/lib/format'

const START = Date.UTC(2026, 0, 5, 6)
const HOUR = 3_600_000
const points = Array.from({ length: 24 }, (_, i) => ({
  t: new Date(START + i * HOUR).toISOString(),
  values: {
    good: Math.round(400 + 260 * Math.sin(i / 3)),
    bad: i % 7 === 3 ? 90 : i % 3,
  },
}))
const series = [
  { key: 'good', label: 'Success', color: 'var(--status-2xx)' },
  { key: 'bad', label: 'Errors', color: 'var(--status-5xx)' },
]

const TYPES = [
  { value: 'bar', label: 'Bars' },
  { value: 'line', label: 'Lines' },
] as const

function Section({ title, children }: { title: string; children: ReactNode }) {
  return (
    <Card className="flex flex-col gap-4 p-5">
      <CardHeader title={title} />
      <div className="flex flex-wrap items-center gap-3">{children}</div>
    </Card>
  )
}

// Every shared component with sample data, for review in all three themes. Dev server only.
export default function DevComponentsPage() {
  const [type, setType] = useState<ChartType>('bar')
  return (
    <>
      <PageHeader title="Component library" />
      <PageBody>
        <Section title="Buttons">
          <Button>Primary</Button>
          <Button variant="outline">Secondary</Button>
          <Button variant="ghost">Ghost</Button>
          <Button variant="destructive">Delete key</Button>
          <Button pending>Saving</Button>
          <Button disabled>Disabled</Button>
        </Section>
        <Section title="Inputs">
          <Input aria-label="Sample" placeholder="Budget name" className="w-56" />
          <Input aria-label="Invalid sample" aria-invalid defaultValue="-5" className="w-56" />
          <Checkbox aria-label="Checkbox" defaultChecked />
          <Switch aria-label="Switch" defaultChecked />
          <Segmented label="Show as" value={type} options={TYPES} onChange={setType} />
          <OptionMenu label="Show as" value={type} options={TYPES} onChange={setType} />
        </Section>
        <Section title="Labels">
          {[200, 400, 429, 502].map((code) => (
            <HttpStatus key={code} code={code} />
          ))}
          <StatusPill tone="neutral">Cancelled</StatusPill>
          <KindTag kind="chat" />
          <ProviderName provider="openai" />
        </Section>
        <InlineAlert tone="info" title="Prices were updated">
          Two models have new prices.
        </InlineAlert>
        <InlineAlert tone="bad" title="Budgets did not load" onRetry={() => undefined}>
          The gateway did not answer.
        </InlineAlert>
        <NeedsAttention
          items={[
            {
              id: '1',
              title: 'sample-budget is at 92% of its monthly limit',
              detail: '$92 of $100, resets in 4 days',
              action: 'Review budget',
              to: '/governance/budgets',
            },
          ]}
        />
        <KpiStrip
          label="Sample metrics"
          items={[
            { label: 'Requests', value: '12,481', detail: '520 per hour' },
            {
              label: 'Error rate',
              value: '1.8%',
              change: { up: false, text: '0.3 pp', tone: 'good' },
              detail: '225 failed',
            },
            {
              label: 'p95 latency',
              value: '842 ms',
              change: { up: true, text: '164 ms', tone: 'bad' },
              detail: 'p99 2.31 s',
            },
          ]}
        />
        <KpiStrip
          label="Loading metrics"
          loading
          items={[{ label: 'Requests' }, { label: 'Spend' }]}
        />
        <Card className="p-5">
          <TimeChart
            label="Sample requests per hour"
            points={points}
            series={series}
            type={type}
            bucketSeconds={3600}
            range={{ from: new Date(START), to: new Date(START + 24 * HOUR) }}
            live={false}
            zone="UTC"
            format={formatCount}
            whole
            empty="No requests"
          />
        </Card>
        <Card className="p-5">
          <TimeChartSkeleton />
        </Card>
        <Card>
          <EmptyState icon={Boxes} title="No budgets yet" action={<Button>Create budget</Button>}>
            A budget limits what a virtual key can spend.
          </EmptyState>
        </Card>
      </PageBody>
    </>
  )
}
