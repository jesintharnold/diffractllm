import type { ReactNode } from 'react'

// A short fact in capitals: "ENTRA ID", "VIRTUAL KEY". One neutral colour for every kind.
export function Tag({ children }: { children: ReactNode }) {
  return (
    <span className="inline-flex h-[22px] shrink-0 items-center rounded-sm border border-tint-neutral-edge bg-tint-neutral px-1.5 text-2xs font-semibold tracking-[0.05em] whitespace-nowrap text-foreground uppercase">
      {children}
    </span>
  )
}
