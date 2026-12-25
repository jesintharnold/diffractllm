import { useRouteError } from 'react-router'
import { PageBody } from '@/components/layout/page-body'
import { PageHeader } from '@/components/layout/page-header'
import { Button } from '@/components/ui/button'
import { InlineAlert } from '@/components/inline-alert'

// Shown inside the shell when a page cannot load or draw. The usual cause is a gateway upgrade: this
// tab still asks for a file of the old build, and a reload fixes that.
export function RouteError() {
  const error = useRouteError()
  return (
    <>
      <PageHeader title="This page did not load" />
      <PageBody>
        <InlineAlert
          tone="bad"
          title="Reload the page"
          action={
            <Button
              size="sm"
              variant="outline"
              onClick={() => {
                window.location.reload()
              }}
            >
              Reload
            </Button>
          }
        >
          The gateway may have been upgraded since you opened the console.
          {error instanceof Error && ` Details: ${error.message}`}
        </InlineAlert>
      </PageBody>
    </>
  )
}
