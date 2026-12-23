import { Check, CircleCheck, Copy, TriangleAlert } from 'lucide-react'
import { useRef, useState } from 'react'
import { floatingSheet, floatingSheetOverlay } from '@/components/floating-sheet'
import { Button } from '@/components/ui/button'
import { Sheet, SheetContent, SheetDescription, SheetTitle } from '@/components/ui/sheet'
import { Group } from '@/features/providers/form'
import { copyFrom } from '@/lib/clipboard'

// The full secret, shown once after a key is created or rotated (design 05.3b). The page keeps it
// in state only while this is open; nothing here is stored. It closes only by its button: Escape or a
// click outside would lose the secret for good.
export function SecretSheet({
  secret,
  title,
  subtitle,
  onClose,
}: {
  secret: string | null
  title: string
  subtitle: string
  onClose: () => void
}) {
  const code = useRef<HTMLElement>(null)
  const [copy, setCopy] = useState<'done' | 'failed' | null>(null)
  const copySecret = async () => {
    if (!code.current) return
    const done = await copyFrom(code.current)
    setCopy(done ? 'done' : 'failed')
    if (done) {
      setTimeout(() => {
        setCopy(null)
      }, 2000)
    }
  }
  const keepOpen = (e: Event) => {
    e.preventDefault()
  }

  return (
    <Sheet open={secret !== null}>
      <SheetContent
        showCloseButton={false}
        onEscapeKeyDown={keepOpen}
        onInteractOutside={keepOpen}
        overlayClassName={floatingSheetOverlay}
        className={floatingSheet}
      >
        <header className="flex items-center gap-3 border-b px-5 py-4">
          <span className="flex size-10 shrink-0 items-center justify-center rounded-[10px] border bg-muted">
            <CircleCheck className="size-[22px] text-success" />
          </span>
          <div className="flex min-w-0 flex-1 flex-col gap-0.5">
            <SheetTitle className="text-base font-semibold">{title}</SheetTitle>
            <SheetDescription className="truncate text-xs">{subtitle}</SheetDescription>
          </div>
        </header>

        <div className="flex min-h-0 flex-1 flex-col gap-6 px-5 py-5">
          <Group label="Secret">
            <div className="flex items-center gap-3 rounded-lg border bg-muted py-3 pr-3 pl-3.5">
              <code
                ref={code}
                className="min-w-0 flex-1 font-mono text-xs break-all"
                data-testid="secret"
              >
                {secret}
              </code>
              <Button variant="outline" size="sm" onClick={() => void copySecret()}>
                {copy === 'done' ? <Check /> : <Copy className="text-muted-foreground" />}
                {copy === 'done' ? 'Copied' : 'Copy'}
              </Button>
            </div>
            {copy === 'failed' && (
              <p role="alert" className="text-[11px] text-destructive">
                The browser blocked the copy. The key is selected: press Ctrl+C or ⌘C.
              </p>
            )}
            <div className="flex gap-2.5 rounded-lg border border-warning/50 bg-muted px-3 py-2.5">
              <TriangleAlert className="mt-0.5 size-3.5 shrink-0 text-warning" />
              <p className="text-[11px] leading-relaxed text-muted-foreground">
                This is the only time the full key is shown. If it is lost, rotate the secret to get
                a new one.
              </p>
            </div>
          </Group>
          <Group label="Use it">
            <code className="rounded-lg border bg-muted px-3.5 py-3 font-mono text-[11px] break-all text-muted-foreground">
              Authorization: Bearer {secret ? `${secret.slice(0, 11)}…` : ''}
            </code>
            <p className="text-[11px] text-muted-foreground">
              Send it as a bearer token on every request to the gateway.
            </p>
          </Group>
        </div>

        <footer className="flex items-center justify-end gap-2.5 border-t bg-muted px-5 py-3.5">
          <Button onClick={onClose} className="min-w-20">
            I saved the key
          </Button>
        </footer>
      </SheetContent>
    </Sheet>
  )
}
