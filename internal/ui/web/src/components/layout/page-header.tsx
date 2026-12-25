import { ArrowLeft, Menu } from 'lucide-react'
import type { ReactNode } from 'react'
import { Link } from 'react-router'
import { useShell } from '@/components/layout/shell-context'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'

// The header every screen shares: the title, an optional note, the actions on the right. It also names
// the browser tab. Below 1024 px it carries the button that opens the navigation drawer. The page
// fades out under it while it scrolls.
export function PageHeader({
  title,
  titleClassName,
  back,
  icon,
  badges,
  subtitle,
  note,
  actions,
  aside,
}: {
  title: string
  titleClassName?: string // e.g. font-mono, when the title is an id
  back?: { to: string; label: string }
  icon?: ReactNode // a provider's logo, before the title
  badges?: ReactNode // status chips, after the title
  subtitle?: ReactNode // one quiet line under the title
  note?: ReactNode // quiet text before the actions
  actions?: ReactNode
  aside?: ReactNode // at the right end of the back line, such as when something happened
}) {
  const { openDrawer } = useShell()
  return (
    <header className="sticky top-0 z-10 flex flex-wrap items-center gap-x-3 gap-y-2 bg-background px-4 pt-3 pb-1 after:pointer-events-none after:absolute after:inset-x-0 after:top-full after:h-3 after:bg-linear-to-b after:from-background after:to-transparent md:px-5 lg:pt-[18px]">
      <title>{`${title} · DiffractLLM`}</title>
      <Button
        variant="ghost"
        size="icon"
        className="-ml-2 size-11 lg:hidden"
        aria-label="Open navigation"
        onClick={openDrawer}
      >
        <Menu className="size-5" />
      </Button>
      {icon && (
        <span className="grid size-[34px] shrink-0 place-items-center rounded-lg border bg-card">
          {icon}
        </span>
      )}
      <div className="flex min-w-0 flex-1 items-center gap-2.5">
        <h1 tabIndex={-1} className={cn('min-w-0 truncate text-lg font-semibold', titleClassName)}>
          {title}
        </h1>
        {badges}
      </div>
      {note && <span className="hidden text-xs text-muted-foreground md:block">{note}</span>}
      {actions && <div className="flex w-full items-center gap-2.5 sm:w-auto">{actions}</div>}
      {subtitle && <p className="-mt-1.5 w-full text-xs text-muted-foreground">{subtitle}</p>}
      {back && (
        <div className="-mb-1 flex w-full items-center justify-between gap-3">
          <Link
            to={back.to}
            className="inline-flex h-6 items-center gap-2 rounded-sm text-xs text-muted-foreground outline-none hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring"
          >
            <ArrowLeft className="size-3.5" aria-hidden />
            {back.label}
          </Link>
          {aside && <span className="text-xs text-muted-foreground tabular-nums">{aside}</span>}
        </div>
      )}
    </header>
  )
}
