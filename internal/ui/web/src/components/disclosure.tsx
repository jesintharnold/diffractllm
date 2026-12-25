import { ChevronRight } from 'lucide-react'
import { useId, useState, type ReactNode } from 'react'
import { cn } from '@/lib/utils'

// Fields that few people need, behind one line that says what is in it.
export function Disclosure({
  title,
  note,
  startOpen = false,
  children,
}: {
  title: string
  note?: string
  startOpen?: boolean
  children: ReactNode
}) {
  const id = useId()
  const [open, setOpen] = useState(startOpen)
  return (
    <div className="rounded-lg border">
      <button
        type="button"
        aria-expanded={open}
        aria-controls={id}
        onClick={() => {
          setOpen(!open)
        }}
        className="flex min-h-10 w-full items-center gap-2.5 rounded-lg px-3.5 text-left text-sm outline-none hover:bg-nav-selected focus-visible:ring-2 focus-visible:ring-ring"
      >
        <ChevronRight
          className={cn(
            'size-3.5 shrink-0 text-muted-foreground transition-transform duration-200 motion-reduce:transition-none',
            open && 'rotate-90',
          )}
          aria-hidden
        />
        <span className="font-medium">{title}</span>
        {note && <span className="ml-auto truncate text-xs text-muted-foreground">{note}</span>}
      </button>
      {open && (
        <div id={id} className="flex flex-col gap-4 border-t p-3.5">
          {children}
        </div>
      )}
    </div>
  )
}
