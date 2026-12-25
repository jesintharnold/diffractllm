import {
  Bell,
  Boxes,
  KeyRound,
  LayoutDashboard,
  MonitorCog,
  Plug,
  ScrollText,
  ServerCog,
  ShieldCheck,
  Tag,
  Wallet,
} from 'lucide-react'
import type { NavSection } from '@/components/layout/app-sidebar'

// The pages in the sidebar (ADR-001 §7). A disabled item is shown but has no route.
export const NAV: NavSection[] = [
  { items: [{ title: 'Overview', to: '/', icon: LayoutDashboard }] },
  {
    title: 'Models',
    items: [
      { title: 'Catalog', to: '/models/catalog', icon: Boxes },
      { title: 'Pricing', to: '/models/pricing', icon: Tag },
      { title: 'API keys', to: '/models/api-keys', icon: Plug },
    ],
  },
  {
    title: 'Governance',
    items: [
      { title: 'Virtual keys', to: '/governance/virtual-keys', icon: KeyRound },
      { title: 'Budgets', to: '/governance/budgets', icon: Wallet },
      {
        title: 'Settings',
        name: 'Governance settings',
        to: '/governance/settings',
        icon: ShieldCheck,
      },
    ],
  },
  {
    title: 'Observability',
    items: [
      { title: 'Requests', to: '/observability/requests', icon: ScrollText },
      { title: 'Alerts', to: '/observability/alerts', icon: Bell, disabled: true },
      {
        title: 'Settings',
        name: 'Observability settings',
        to: '/observability/settings',
        icon: MonitorCog,
      },
    ],
  },
  { title: 'Settings', items: [{ title: 'Gateway', to: '/settings/gateway', icon: ServerCog }] },
]
