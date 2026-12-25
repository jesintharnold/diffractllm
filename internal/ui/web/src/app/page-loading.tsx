import { Skeleton } from '@/components/ui/skeleton'

// In the main area while the first page is still downloading.
export function PageLoading() {
  return (
    <div role="status" aria-label="Loading" className="flex flex-col gap-4 px-4 pt-5 md:px-5">
      <Skeleton className="h-6 w-48" />
      <Skeleton className="h-[101px] rounded-xl" />
      <Skeleton className="h-[400px] rounded-xl" />
    </div>
  )
}
