import { PanelLeftClose, PanelLeftOpen, X, type LucideIcon } from 'lucide-react'
import { useEffect, useRef, type ReactNode } from 'react'
import { Link, useLocation } from 'react-router'
import { BrandMark } from '@/components/brand-mark'
import { ThemeSwitch } from '@/components/layout/theme-switch'
import { Button } from '@/components/ui/button'
import { Sheet, SheetClose, SheetContent, SheetTitle } from '@/components/ui/sheet'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import { cn } from '@/lib/utils'

export interface NavItem {
  title: string
  name?: string // the full name, where the title needs its section: "Governance settings"
  to: string
  icon: LucideIcon
  disabled?: boolean
}

export interface NavSection {
  title?: string
  items: NavItem[]
}

export interface GatewayState {
  label: string // "Ready"
  tone: 'good' | 'bad' | 'neutral'
  version: string
  license: string
}

const TONE = {
  good: { text: 'text-success', dot: 'bg-success' },
  bad: { text: 'text-destructive', dot: 'bg-destructive' },
  neutral: { text: 'text-muted-foreground', dot: 'bg-muted-foreground' },
}

// Everything in the sidebar that moves when it opens or closes uses this one time and curve.
const MOVE = 'duration-200 ease-calm'

// "/" matches only itself; any other item also owns its detail pages (/governance/budgets/:id).
const isActive = (pathname: string, to: string) =>
  to === '/' ? pathname === '/' : pathname === to || pathname.startsWith(`${to}/`)

// A tooltip only while the sidebar shows icons: open, the label is already there.
function Hint({ when, text, children }: { when: boolean; text: string; children: ReactNode }) {
  return (
    <Tooltip open={when ? undefined : false}>
      <TooltipTrigger asChild>{children}</TooltipTrigger>
      <TooltipContent side="right" sideOffset={8}>
        {text}
      </TooltipContent>
    </Tooltip>
  )
}

// The icon keeps the same distance from the left edge in both states, so only the label fades.
function NavRow({ item, active, open }: { item: NavItem; active: boolean; open: boolean }) {
  const Icon = item.icon
  const ref = useRef<HTMLAnchorElement>(null)
  const name = item.name ?? item.title

  // On a short screen the selected row can be below the fold.
  useEffect(() => {
    if (active) ref.current?.scrollIntoView({ block: 'nearest' })
  }, [active])

  const className = cn(
    'flex h-10 w-full items-center gap-3 overflow-hidden rounded-lg border border-transparent pl-[9px] text-base whitespace-nowrap outline-none focus-visible:ring-2 focus-visible:ring-ring',
    active
      ? 'border-border bg-nav-selected font-semibold'
      : item.disabled
        ? 'cursor-default opacity-40'
        : 'transition-colors hover:bg-nav-selected',
  )
  const content = (
    <>
      <Icon
        className={cn('size-5 shrink-0', active ? 'text-foreground' : 'text-muted-foreground')}
        strokeWidth={1.75}
        aria-hidden
      />
      <span className={cn('transition-opacity', MOVE, !open && 'opacity-0')}>{item.title}</span>
    </>
  )

  return (
    <li>
      <Hint when={!open} text={item.disabled ? `${name}, coming soon` : name}>
        {item.disabled ? (
          <span role="link" aria-disabled aria-label={`${name}, coming soon`} className={className}>
            {content}
          </span>
        ) : (
          <Link
            ref={ref}
            to={item.to}
            aria-label={name}
            aria-current={active ? 'page' : undefined}
            className={className}
          >
            {content}
          </Link>
        )}
      </Hint>
    </li>
  )
}

function Brand({ open }: { open: boolean }) {
  return (
    <Link
      to="/"
      aria-label="DiffractLLM, overview"
      className="flex h-8 items-center gap-2.5 overflow-hidden rounded-lg text-lg whitespace-nowrap outline-none focus-visible:ring-2 focus-visible:ring-ring"
    >
      <BrandMark className="h-[18px] w-6 shrink-0" />
      <span className={cn('transition-opacity', MOVE, !open && 'opacity-0')}>
        Diffract<span className="font-semibold">LLM</span>
      </span>
    </Link>
  )
}

function Nav({ sections, open }: { sections: NavSection[]; open: boolean }) {
  const { pathname } = useLocation()
  return (
    <nav
      aria-label="Main"
      className="min-h-0 flex-1 overflow-x-hidden overflow-y-auto px-2.5 pb-2 [scrollbar-width:none]"
    >
      {sections.map((section, i) => (
        <section key={section.title ?? i} aria-label={section.title}>
          {section.title && (
            <div
              aria-hidden
              className={cn(
                'relative flex items-end overflow-hidden transition-[height]',
                MOVE,
                open ? 'h-9 pb-1.5' : 'h-[17px]',
              )}
            >
              <span
                className={cn(
                  'pl-1.5 text-xs font-semibold tracking-[0.08em] whitespace-nowrap text-muted-foreground uppercase transition-opacity',
                  MOVE,
                  !open && 'opacity-0',
                )}
              >
                {section.title}
              </span>
              <span
                className={cn(
                  'absolute top-1/2 right-1.5 left-1.5 h-px bg-border transition-opacity',
                  MOVE,
                  open && 'opacity-0',
                )}
              />
            </div>
          )}
          <ul className="flex flex-col gap-0.5 py-px">
            {section.items.map((item) => (
              <NavRow key={item.to} item={item} active={isActive(pathname, item.to)} open={open} />
            ))}
          </ul>
        </section>
      ))}
    </nav>
  )
}

function Footer({ gateway, open }: { gateway: GatewayState; open: boolean }) {
  const tone = TONE[gateway.tone]
  const dot = <span className={cn('size-1.5 shrink-0 rounded-full', tone.dot)} aria-hidden />

  if (!open) {
    return (
      <div className="flex flex-col items-center gap-1 pb-3">
        <ThemeSwitch side="right" />
        <Hint when text={`${gateway.label} · v${gateway.version} · ${gateway.license}`}>
          <span
            tabIndex={0}
            role="status"
            aria-label={`Gateway: ${gateway.label}`}
            className="grid size-7 place-items-center rounded-lg outline-none focus-visible:ring-2 focus-visible:ring-ring"
          >
            {dot}
          </span>
        </Hint>
      </div>
    )
  }
  return (
    <div className="flex items-end gap-2 overflow-hidden px-4 pt-3 pb-4 whitespace-nowrap">
      <div className="flex min-w-0 flex-1 flex-col gap-1.5">
        <span
          role="status"
          className={cn('flex items-center gap-1.5 text-md font-medium', tone.text)}
        >
          {dot}
          {gateway.label}
        </span>
        <span className="flex items-center gap-2 text-sm text-muted-foreground">
          <span className="font-mono">v{gateway.version}</span>
          <span className="rounded-sm border border-tint-neutral-edge bg-tint-neutral px-1.5 text-xs font-semibold text-foreground">
            {gateway.license}
          </span>
        </span>
      </div>
      <ThemeSwitch />
    </div>
  )
}

interface Props {
  sections: NavSection[]
  gateway: GatewayState
  open: boolean
  onOpenChange: (open: boolean) => void
  drawer: boolean
  onDrawerChange: (open: boolean) => void
}

// The console's navigation. From 1024 px it is a column: open (labels) or closed (icons with a
// tooltip). Below that it is a drawer that the page header opens.
export function AppSidebar({
  sections,
  gateway,
  open,
  onOpenChange,
  drawer,
  onDrawerChange,
}: Props) {
  const { pathname } = useLocation()
  const close = useRef(onDrawerChange)
  const navigated = useRef(false)
  useEffect(() => {
    close.current = onDrawerChange
  })
  useEffect(() => {
    if (drawer) navigated.current = false
  }, [drawer])
  useEffect(() => {
    navigated.current = true
    close.current(false)
  }, [pathname])

  const label = open ? 'Close sidebar' : 'Open sidebar'
  const ToggleIcon = open ? PanelLeftClose : PanelLeftOpen

  return (
    <>
      <aside
        data-state={open ? 'open' : 'closed'}
        className={cn(
          'relative hidden h-svh shrink-0 flex-col overflow-hidden border-r border-sidebar-border bg-sidebar text-sm transition-[width] lg:flex',
          MOVE,
          open ? 'w-[220px]' : 'w-[60px]',
        )}
      >
        <div
          className={cn(
            'shrink-0 px-[18px] pt-3.5 transition-[height]',
            MOVE,
            open ? 'h-[60px]' : 'h-24',
          )}
        >
          <Brand open={open} />
          {/* One button in both states, so keyboard focus stays on it. */}
          <Hint when text={`${label} (Ctrl+B)`}>
            <Button
              variant="ghost"
              size="icon-sm"
              aria-label={label}
              aria-expanded={open}
              aria-keyshortcuts="Control+B Meta+B"
              onClick={() => {
                onOpenChange(!open)
              }}
              className={cn(
                'absolute text-muted-foreground not-hover:aria-expanded:bg-transparent',
                open ? 'top-4 right-2.5' : 'top-[52px] left-4',
              )}
            >
              <ToggleIcon className="size-5" strokeWidth={1.75} />
            </Button>
          </Hint>
        </div>
        <Nav sections={sections} open={open} />
        <Footer gateway={gateway} open={open} />
      </aside>

      <Sheet open={drawer} onOpenChange={onDrawerChange}>
        <SheetContent
          side="left"
          showCloseButton={false}
          aria-describedby={undefined}
          onCloseAutoFocus={(e) => {
            // The button that opened the drawer left with its page: focus goes to the new title.
            if (!navigated.current) return
            e.preventDefault()
            document.querySelector<HTMLElement>('main h1')?.focus()
          }}
          overlayClassName="bg-scrim"
          className="w-[272px] max-w-[85vw] gap-0 bg-sidebar shadow-overlay lg:hidden"
        >
          <SheetTitle className="sr-only">Navigation</SheetTitle>
          <div className="flex h-[60px] shrink-0 items-center justify-between pr-2.5 pl-[18px]">
            <Brand open />
            <SheetClose asChild>
              <Button variant="ghost" size="icon" aria-label="Close navigation">
                <X />
              </Button>
            </SheetClose>
          </div>
          <Nav sections={sections} open />
          <Footer gateway={gateway} open />
        </SheetContent>
      </Sheet>
    </>
  )
}
