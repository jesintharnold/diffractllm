import { createBrowserRouter, type RouteObject } from 'react-router'
import { AppShell } from '@/app/app-shell'
import { PageLoading } from '@/app/page-loading'
import { RouteError } from '@/app/route-error'
import NotFoundPage from '@/pages/not-found'

// A page is downloaded when it is first opened, so the first load carries only the shell.
const page = (
  path: string,
  load: () => Promise<{ default: () => React.ReactNode }>,
): RouteObject => ({
  path,
  lazy: async () => ({ Component: (await load()).default }),
})

// Routes per ADR-001 §7.
export const router = createBrowserRouter(
  [
    {
      element: <AppShell />,
      children: [
        {
          errorElement: <RouteError />,
          hydrateFallbackElement: <PageLoading />,
          children: [
            page('/', () => import('@/pages/overview')),
            page('models/catalog', () => import('@/pages/catalog')),
            page('models/pricing', () => import('@/pages/pricing')),
            page('models/api-keys', () => import('@/pages/providers')),
            page('models/api-keys/:provider', () => import('@/pages/provider')),
            page('governance/virtual-keys', () => import('@/pages/virtual-keys')),
            page('governance/virtual-keys/:id', () => import('@/pages/virtual-key')),
            page('governance/budgets', () => import('@/pages/budgets')),
            page('governance/budgets/:id', () => import('@/pages/budget')),
            page('governance/settings', () => import('@/pages/governance-settings')),
            page('observability/requests', () => import('@/pages/requests')),
            page('observability/requests/:id', () => import('@/pages/request')),
            page('observability/requests/:id/session', () => import('@/pages/session')),
            page('observability/settings', () => import('@/pages/observability-settings')),
            page('settings/gateway', () => import('@/pages/gateway-settings')),
            // The component library, in the dev server only: it is not part of the build.
            ...(import.meta.env.DEV
              ? [page('dev/components', () => import('@/pages/dev-components'))]
              : []),
            { path: '*', element: <NotFoundPage /> },
          ],
        },
      ],
    },
  ],
  { basename: import.meta.env.BASE_URL },
)
