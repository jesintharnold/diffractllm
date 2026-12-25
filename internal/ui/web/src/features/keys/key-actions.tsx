import { useNavigate } from 'react-router'
import { ConfirmDialog } from '@/components/confirm-dialog'
import { InlineAlert } from '@/components/inline-alert'
import { Button } from '@/components/ui/button'
import {
  useDeleteKey,
  useKeyUsage,
  useRotateKey,
  useSetKeyStatus,
  type CreatedKey,
  type VirtualKey,
} from '@/features/keys/api'
import { formatCount } from '@/lib/format'
import { useSave } from '@/lib/use-save'

interface Props {
  k: VirtualKey
  open: boolean
  onOpenChange: (open: boolean) => void
}

// A new secret for the same key. The old one stops at once, so it says how much traffic that is.
export function ReplaceKey({
  k,
  open,
  onOpenChange,
  onReplaced,
}: Props & { onReplaced: (created: CreatedKey) => void }) {
  const rotate = useRotateKey()
  const requests = useKeyUsage().data?.get(k.id)?.requests ?? 0
  const { save, pending, error } = useSave()
  return (
    <ConfirmDialog
      open={open}
      onOpenChange={onOpenChange}
      title={`Replace the key for ${k.client_id}?`}
      text="The current key stops working at once. Requests fail until the app has the new key."
      confirm="Replace key"
      tone="neutral"
      pending={pending}
      error={error}
      onConfirm={() =>
        void save(
          () => rotate.mutateAsync(k.id),
          '',
          (created) => {
            onOpenChange(false)
            onReplaced(created)
          },
        )
      }
    >
      {requests > 0 && (
        <InlineAlert tone="warn" title="In use now">
          {formatCount(requests)} {requests === 1 ? 'request' : 'requests'} in the last 24 hrs
        </InlineAlert>
      )}
    </ConfirmDialog>
  )
}

export function DeleteKey({ k, open, onOpenChange }: Props) {
  const remove = useDeleteKey()
  const status = useSetKeyStatus()
  const navigate = useNavigate()
  const { save, pending, error } = useSave()
  return (
    <ConfirmDialog
      open={open}
      onOpenChange={onOpenChange}
      title={`Delete ${k.client_id}?`}
      text="Apps that use this key lose access at once. Past requests and costs stay in the logs. This can't be undone."
      confirm="Delete key"
      pending={pending}
      error={error}
      onConfirm={() =>
        void save(
          () => remove.mutateAsync(k.id),
          `${k.client_id} deleted`,
          () => void navigate('/governance/virtual-keys', { replace: true }),
        )
      }
      extra={
        k.is_active && (
          <Button
            variant="outline"
            disabled={pending}
            onClick={() =>
              void save(
                () => status.mutateAsync({ id: k.id, active: false }),
                `${k.client_id} is off`,
                () => {
                  onOpenChange(false)
                },
              )
            }
          >
            Turn off instead
          </Button>
        )
      }
    />
  )
}
