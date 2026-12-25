import { useEffect, useMemo, useRef, useState } from 'react'
import { Outlet, useLocation, useNavigation } from 'react-router'
import { NAV } from '@/app/nav'
import { AppSidebar, type GatewayState } from '@/components/layout/app-sidebar'
import { ShellContext } from '@/components/layout/shell-context'
import { TooltipProvider } from '@/components/ui/tooltip'
import { useGatewayInfo, useReadiness } from '@/features/system/api'
import { stored } from '@/lib/stored'
import { cn } from '@/lib/utils'

// Without a choice of the viewer, the sidebar is open where it leaves enough room for a table.
const sidebarOpen = stored('diffractllm.sidebar', (raw) =>
  typeof raw === 'boolean' ? raw : window.innerWidth >= 1280,
)

function useGatewayState(): GatewayState {
  const ready = useReadiness()
  const info = useGatewayInfo().data
  const state: Pick<GatewayState, 'label' | 'tone'> = ready.isPending
    ? { label: 'Checking', tone: 'neutral' }
    : ready.isError
      ? { label: 'Not reachable', tone: 'bad' }
      : ready.data.status === 'ready'
        ? { label: 'Ready', tone: 'good' }
        : { label: 'Not ready', tone: 'bad' }
  return {
    ...state,
    version: info?.version ?? '–',
    license: info?.license === 'commercial' ? 'Commercial' : 'Free',
  }
}

// The frame of every page: the sidebar beside a main area that is one screen tall and scrolls.
export function AppShell() {
  const open = sidebarOpen.use()
  const [drawer, setDrawer] = useState(false)
  const gateway = useGatewayState()
  const { pathname } = useLocation()
  const loading = useNavigation().state === 'loading'
  const main = useRef<HTMLElement>(null)
  const shell = useMemo(
    () => ({
      openDrawer: () => {
        setDrawer(true)
      },
    }),
    [],
  )

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key.toLowerCase() !== 'b' || !(e.ctrlKey || e.metaKey) || e.altKey || e.shiftKey) return
      e.preventDefault()
      sidebarOpen.set(!sidebarOpen.get())
    }
    window.addEventListener('keydown', onKey)
    return () => {
      window.removeEventListener('keydown', onKey)
    }
  }, [])

  // After a navigation the new page starts at its top, and a screen reader starts at its title.
  const shown = useRef(pathname)
  useEffect(() => {
    if (shown.current === pathname) return
    shown.current = pathname
    main.current?.scrollTo(0, 0)
    main.current?.querySelector('h1')?.focus({ preventScroll: true })
  }, [pathname])

  return (
    <TooltipProvider delayDuration={300} skipDelayDuration={300}>
      <ShellContext value={shell}>
        <a
          href="#main"
          onClick={(e) => {
            e.preventDefault()
            main.current?.focus()
          }}
          className="fixed top-2 left-2 z-50 -translate-y-16 rounded-lg bg-primary px-3 py-2 text-sm font-medium text-primary-foreground focus:translate-y-0"
        >
          Skip to content
        </a>
        <div className="flex h-svh overflow-hidden">
          <AppSidebar
            sections={NAV}
            gateway={gateway}
            open={open}
            onOpenChange={sidebarOpen.set}
            drawer={drawer}
            onDrawerChange={setDrawer}
          />
          <main
            id="main"
            ref={main}
            tabIndex={-1}
            aria-busy={loading}
            className="relative flex h-svh min-w-0 flex-1 flex-col overflow-y-auto outline-none"
          >
            <div
              aria-hidden
              className={cn(
                'fixed inset-x-0 top-0 z-50 h-0.5 bg-primary opacity-0 transition-opacity',
                loading && 'opacity-60 delay-150',
              )}
            />
            <Outlet />
          </main>
        </div>
      </ShellContext>
    </TooltipProvider>
  )
}
