import type { ReactNode } from 'react'
import { InlineAlert } from '@/components/inline-alert'
import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import { Button } from '@/components/ui/button'
import { keepFocus } from '@/lib/focus'

// Asks before something that cannot be taken back. It stays open while the action runs, and shows why
// it failed; the caller closes it when the action is done.
export function ConfirmDialog({
  open,
  onOpenChange,
  title,
  text,
  children,
  confirm,
  cancel = 'Cancel',
  tone = 'bad',
  onConfirm,
  pending,
  error,
  extra,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  title: string
  text: ReactNode
  children?: ReactNode // what changes, below the text
  confirm: string
  cancel?: string
  tone?: 'bad' | 'neutral'
  onConfirm: () => void
  pending?: boolean
  error?: string
  extra?: ReactNode // a milder way out, at the left: "Turn off instead"
}) {
  return (
    <AlertDialog
      open={open}
      onOpenChange={(next) => {
        if (!pending) onOpenChange(next)
      }}
    >
      <AlertDialogContent onCloseAutoFocus={keepFocus}>
        <div className="flex flex-col gap-3">
          <AlertDialogTitle>{title}</AlertDialogTitle>
          <AlertDialogDescription>{text}</AlertDialogDescription>
        </div>
        {children}
        {error && <InlineAlert tone="bad" title={error} />}
        <div className="flex flex-wrap items-center justify-end gap-2.5">
          {extra && <div className="mr-auto">{extra}</div>}
          <AlertDialogCancel disabled={pending}>{cancel}</AlertDialogCancel>
          <Button
            variant={tone === 'bad' ? 'destructive' : 'default'}
            pending={pending}
            onClick={onConfirm}
          >
            {confirm}
          </Button>
        </div>
      </AlertDialogContent>
    </AlertDialog>
  )
}
