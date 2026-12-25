import { X } from 'lucide-react'
import { Dialog } from 'radix-ui'
import type { ReactNode } from 'react'
import { GuardedSheet } from '@/components/guarded-sheet'
import { InlineAlert } from '@/components/inline-alert'
import { Button } from '@/components/ui/button'
import { keepFocus } from '@/lib/focus'
import { cn } from '@/lib/utils'

const WIDTH = { sm: 'sm:w-[480px]', lg: 'sm:w-[600px]' }

// The panel that holds every form: over the page at the right, the full screen on a phone. Put one
// PanelForm in it; it is built anew each time the panel opens.
export function SidePanel({
  open,
  onOpenChange,
  icon,
  title,
  subtitle,
  width = 'lg',
  children,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  icon?: ReactNode
  title: string
  subtitle: string
  width?: keyof typeof WIDTH
  children: ReactNode
}) {
  return (
    <GuardedSheet open={open} onOpenChange={onOpenChange}>
      <Dialog.Portal>
        <Dialog.Overlay className="fixed inset-0 z-50 bg-scrim-soft data-closed:animate-out data-closed:duration-160 data-closed:fade-out-0 data-open:animate-in data-open:duration-220 data-open:fade-in-0" />
        <Dialog.Content
          onCloseAutoFocus={keepFocus}
          className={cn(
            'fixed inset-0 z-50 flex flex-col overflow-hidden bg-card text-card-foreground shadow-overlay ease-calm outline-none data-closed:animate-out data-closed:duration-160 data-closed:fade-out-0 data-closed:slide-out-to-right-12 data-open:animate-in data-open:duration-220 data-open:fade-in-0 data-open:slide-in-from-right-12 sm:inset-y-3 sm:right-3 sm:left-auto sm:max-w-[calc(100vw-1.5rem)] sm:rounded-2xl sm:border',
            WIDTH[width],
          )}
        >
          <header className="flex min-h-[75px] items-center gap-3 border-b px-5 py-4">
            {icon && (
              <span className="grid size-10 shrink-0 place-items-center rounded-lg border bg-secondary">
                {icon}
              </span>
            )}
            <div className="min-w-0 flex-1">
              <Dialog.Title className="truncate text-base font-semibold">{title}</Dialog.Title>
              <Dialog.Description className="truncate text-xs text-muted-foreground">
                {subtitle}
              </Dialog.Description>
            </div>
            <Dialog.Close asChild>
              <Button variant="ghost" size="icon" aria-label="Close">
                <X />
              </Button>
            </Dialog.Close>
          </header>
          {children}
        </Dialog.Content>
      </Dialog.Portal>
    </GuardedSheet>
  )
}

// The form of a panel: a body that scrolls and a footer that stays. Enter in a field submits it.
export function PanelForm({
  submit,
  onSubmit,
  pending,
  disabled,
  error,
  start,
  children,
}: {
  submit: string
  onSubmit: () => void
  pending: boolean
  disabled?: boolean
  error?: string // why the last save failed
  start?: ReactNode // an action at the left of the footer: "Delete"
  children: ReactNode
}) {
  return (
    <form
      noValidate
      className="flex min-h-0 flex-1 flex-col"
      onSubmit={(e) => {
        e.preventDefault()
        // A dialog opened from this form is a child in React, so its submit arrives here too.
        const form = e.currentTarget
        if (e.target !== form || disabled || pending) return
        onSubmit()
        // When the form found mistakes instead, the first wrong field takes the focus.
        setTimeout(() => form.querySelector<HTMLElement>('[aria-invalid=true]')?.focus())
      }}
    >
      <div className="flex min-h-0 flex-1 flex-col gap-5 overflow-y-auto p-5 [scrollbar-width:thin]">
        {children}
      </div>
      {error && (
        <div className="px-5 pb-4">
          <InlineAlert tone="bad" title="Not saved">
            {error}
          </InlineAlert>
        </div>
      )}
      <footer className="flex items-center gap-2.5 border-t bg-secondary px-5 py-3.5">
        {start}
        <span className="flex-1" />
        <Dialog.Close asChild>
          <Button variant="outline" disabled={pending}>
            Cancel
          </Button>
        </Dialog.Close>
        <Button type="submit" pending={pending} disabled={disabled}>
          {submit}
        </Button>
      </footer>
    </form>
  )
}

// A titled group of fields inside a panel.
export function PanelGroup({
  title,
  note,
  end,
  children,
}: {
  title: string
  note?: string
  end?: ReactNode
  children: ReactNode
}) {
  return (
    <section className="flex flex-col gap-2.5">
      <div className="flex min-h-5 items-center gap-2.5">
        <h3 className="text-sm font-semibold">{title}</h3>
        {note && <span className="text-xs text-muted-foreground">{note}</span>}
        {end && <div className="ml-auto">{end}</div>}
      </div>
      {children}
    </section>
  )
}
