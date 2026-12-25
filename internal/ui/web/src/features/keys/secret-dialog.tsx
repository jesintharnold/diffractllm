import { Check, Copy } from 'lucide-react'
import { useRef, useState } from 'react'
import { InlineAlert } from '@/components/inline-alert'
import {
  AlertDialog,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import { Button } from '@/components/ui/button'
import { copyFrom } from '@/lib/clipboard'
import { keepFocus } from '@/lib/focus'

// The full key, shown once after a key is created or replaced. It closes only by its button: Escape or
// a click outside would lose the key for good. Nothing here is stored.
export function SecretDialog({
  secret,
  title,
  onClose,
}: {
  secret: string | null
  title: string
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

  return (
    <AlertDialog open={secret !== null}>
      <AlertDialogContent
        onEscapeKeyDown={(e) => {
          e.preventDefault()
        }}
        onCloseAutoFocus={keepFocus}
        className="max-w-130"
      >
        <div className="flex flex-col gap-2">
          <AlertDialogTitle>{title}</AlertDialogTitle>
          <AlertDialogDescription>
            Copy the key now. This is the only time it is shown. If it is lost, replace it to get a
            new one.
          </AlertDialogDescription>
        </div>
        <div className="flex items-center gap-3 rounded-lg border bg-secondary py-2.5 pr-2.5 pl-3.5">
          <code
            ref={code}
            className="min-w-0 flex-1 font-mono text-xs break-all"
            data-testid="secret"
          >
            {secret}
          </code>
          <Button variant="outline" onClick={() => void copySecret()}>
            {copy === 'done' ? <Check /> : <Copy className="text-muted-foreground" />}
            {copy === 'done' ? 'Copied' : 'Copy'}
          </Button>
        </div>
        {copy === 'failed' && (
          <InlineAlert tone="bad" title="The browser blocked the copy">
            The key is selected: press Ctrl+C or ⌘C.
          </InlineAlert>
        )}
        <p className="text-xs text-muted-foreground">
          Send it with each request:{' '}
          <code className="font-mono text-foreground">
            Authorization: Bearer {secret ? `${secret.slice(0, 11)}…` : ''}
          </code>
        </p>
        <Button className="self-end" onClick={onClose}>
          I saved the key
        </Button>
      </AlertDialogContent>
    </AlertDialog>
  )
}
