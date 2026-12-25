import { Button } from '@/components/ui/button'
import { useRunJob, type JobName } from '@/features/governance/api'
import { ACTIONS, JOBS } from '@/features/governance/jobs'
import { useSave } from '@/lib/use-save'

// "Sync now" / "Flush now" for one governance job. It stays busy until the run has finished, and a
// toast says what the run did or why it failed.
export function RunJobButton({ job }: { job: JobName }) {
  const { action, done, failed, did } = JOBS[job]
  const { label, busy, icon: Icon } = ACTIONS[action]
  const run = useRunJob(job)
  const { save, pending } = useSave(failed)
  return (
    <Button
      variant="outline"
      className="min-w-[108px]"
      pending={pending}
      onClick={() =>
        void save(
          () => run.mutateAsync(),
          (stats) => ({ title: done, detail: did(stats.last_detail ?? {}) }),
        )
      }
    >
      <Icon />
      {pending ? busy : label}
    </Button>
  )
}
