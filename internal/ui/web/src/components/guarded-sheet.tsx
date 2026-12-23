import { useCallback, useRef, useState, type ReactNode } from 'react'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import { Sheet } from '@/components/ui/sheet'
import { ReportUnsaved } from '@/components/unsaved-changes'

// A Sheet that asks before Escape, Cancel or a click outside throws away what was typed. The form
// inside calls useUnsavedChanges; a parent that closes after a save sets `open` and is not asked.
export function GuardedSheet({
  open,
  onOpenChange,
  children,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  children: ReactNode
}) {
  const unsaved = useRef(false)
  const [asking, setAsking] = useState(false)
  const report = useCallback((value: boolean) => {
    unsaved.current = value
  }, [])

  return (
    <ReportUnsaved value={report}>
      <Sheet
        open={open}
        onOpenChange={(next) => {
          if (!next && unsaved.current) setAsking(true)
          else onOpenChange(next)
        }}
      >
        {children}
      </Sheet>
      <AlertDialog open={asking} onOpenChange={setAsking}>
        <AlertDialogContent>
          <div className="flex flex-col gap-1.5">
            <AlertDialogTitle>Discard your changes?</AlertDialogTitle>
            <AlertDialogDescription>
              What you entered here has not been saved.
            </AlertDialogDescription>
          </div>
          <div className="flex justify-end gap-2">
            <AlertDialogCancel>Keep editing</AlertDialogCancel>
            <AlertDialogAction
              onClick={() => {
                onOpenChange(false)
              }}
            >
              Discard
            </AlertDialogAction>
          </div>
        </AlertDialogContent>
      </AlertDialog>
    </ReportUnsaved>
  )
}
