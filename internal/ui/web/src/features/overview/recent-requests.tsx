import type { UseQueryResult } from '@tanstack/react-query'
import { RefreshCw } from 'lucide-react'
import { Card, CardHeader } from '@/components/card'
import { Button } from '@/components/ui/button'
import { useSync } from '@/features/metrics/use-sync'
import { RECENT_ROWS, type RequestPage } from '@/features/requests/api'
import { RequestColumns, RequestsTable } from '@/features/requests/request-table'
import { cn } from '@/lib/utils'

export function RecentRequests({ requests }: { requests: UseQueryResult<RequestPage> }) {
  const { sync, syncing } = useSync()

  return (
    <Card className="overflow-hidden">
      <CardHeader
        className="px-[18px] py-3"
        title="Recent requests"
        note={`Newest ${String(RECENT_ROWS)}, last 1 hr`}
      >
        <RequestColumns />
        <Button
          variant="outline"
          size="icon-sm"
          className="size-[30px]"
          aria-label="Refresh"
          onClick={sync}
        >
          <RefreshCw className={cn('size-3.5', syncing && 'animate-spin')} />
        </Button>
      </CardHeader>
      <RequestsTable
        rows={requests.data?.rows ?? []}
        loading={requests.isPending}
        loadingRows={RECENT_ROWS}
        empty="No requests in the last hour."
      />
    </Card>
  )
}
