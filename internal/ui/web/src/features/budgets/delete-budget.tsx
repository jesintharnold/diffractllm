import { useNavigate } from 'react-router'
import { ConfirmDialog } from '@/components/confirm-dialog'
import { InlineAlert } from '@/components/inline-alert'
import { useDeleteBudget, type Budget } from '@/features/budgets/api'
import type { VirtualKey } from '@/features/keys/api'
import { useSave } from '@/lib/use-save'

// A budget that a working key spends from cannot go; the dialog then leads to that key.
export function DeleteBudget({
  budget: b,
  usedBy,
  open,
  onOpenChange,
}: {
  budget: Budget
  usedBy?: VirtualKey
  open: boolean
  onOpenChange: (open: boolean) => void
}) {
  const remove = useDeleteBudget()
  const navigate = useNavigate()
  const { save, pending, error } = useSave()
  if (b.status === 'bound') {
    return (
      <ConfirmDialog
        open={open}
        onOpenChange={onOpenChange}
        title={`${b.name} is still in use`}
        text={`${usedBy ? `The ${usedBy.client_id}` : 'A'} key spends from this budget. Turn off or delete that key first.`}
        cancel="Close"
        confirm={usedBy ? 'Open key' : 'View keys'}
        tone="neutral"
        onConfirm={() =>
          void navigate(
            `/governance/virtual-keys${usedBy ? `/${encodeURIComponent(usedBy.id)}` : ''}`,
          )
        }
      />
    )
  }
  return (
    <ConfirmDialog
      open={open}
      onOpenChange={onOpenChange}
      title={`Delete ${b.name}?`}
      text="Past requests and costs stay in the logs. This can't be undone."
      confirm="Delete budget"
      pending={pending}
      error={error}
      onConfirm={() =>
        void save(
          () => remove.mutateAsync(b.id),
          `${b.name} deleted`,
          () => void navigate('/governance/budgets', { replace: true }),
        )
      }
    >
      {usedBy && (
        <InlineAlert tone="warn" title={`The ${usedBy.client_id} key, now off, uses this budget.`}>
          It won't work if you turn it on again.
        </InlineAlert>
      )}
    </ConfirmDialog>
  )
}
