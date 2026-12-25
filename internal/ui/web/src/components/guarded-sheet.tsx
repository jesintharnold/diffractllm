import { useCallback, useRef, useState, type ReactNode } from 'react'
import { ConfirmDialog } from '@/components/confirm-dialog'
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
      <ConfirmDialog
        open={asking}
        onOpenChange={setAsking}
        title="Discard your changes?"
        text="What you entered here has not been saved."
        cancel="Keep editing"
        confirm="Discard"
        onConfirm={() => {
          setAsking(false)
          onOpenChange(false)
        }}
      />
    </ReportUnsaved>
  )
}
