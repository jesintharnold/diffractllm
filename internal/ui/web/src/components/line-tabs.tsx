import { Tabs } from 'radix-ui'
import { useLayoutEffect, useRef, type ReactNode } from 'react'
import { cn } from '@/lib/utils'

// Tabs with one underline that moves between them. The panels are `TabPanel`s among the children.
export function LineTabs<T extends string>({
  label,
  value,
  onChange,
  tabs,
  note,
  listClassName,
  className,
  children,
}: {
  label: string
  value: T
  onChange: (next: T) => void
  tabs: readonly { value: T; label: string }[]
  note?: ReactNode // quiet text at the right end of the row
  listClassName?: string
  className?: string
  children: ReactNode
}) {
  const list = useRef<HTMLDivElement>(null)
  const line = useRef<HTMLSpanElement>(null)

  useLayoutEffect(() => {
    const place = () => {
      const tab = list.current?.querySelector<HTMLElement>('[data-state=active]')
      if (!tab || !line.current) return
      line.current.style.transform = `translateX(${String(tab.offsetLeft)}px) scaleX(${String(tab.offsetWidth)})`
    }
    place()
    // The label widths change when the web font arrives.
    const watch = new ResizeObserver(place)
    if (list.current) watch.observe(list.current)
    return () => {
      watch.disconnect()
    }
  }, [value])

  return (
    <Tabs.Root
      value={value}
      onValueChange={(next) => {
        onChange(next as T)
      }}
      className={cn('flex min-w-0 flex-col gap-4', className)}
    >
      <div className={cn('flex items-center border-b', listClassName)}>
        <Tabs.List ref={list} aria-label={label} className="relative flex">
          {tabs.map((t) => (
            <Tabs.Trigger
              key={t.value}
              value={t.value}
              className="h-10 rounded-sm px-3.5 text-sm font-medium text-muted-foreground transition-colors outline-none hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset data-[state=active]:text-foreground"
            >
              {t.label}
            </Tabs.Trigger>
          ))}
          <span
            ref={line}
            aria-hidden
            className="absolute -bottom-px left-0 h-0.5 w-px origin-left bg-foreground transition-transform duration-200 motion-reduce:transition-none"
          />
        </Tabs.List>
        {note && (
          <span className="ml-auto hidden truncate pl-4 text-xs text-muted-foreground sm:block">
            {note}
          </span>
        )}
      </div>
      {children}
    </Tabs.Root>
  )
}

export function TabPanel({
  value,
  className,
  children,
}: {
  value: string
  className?: string
  children: ReactNode
}) {
  return (
    <Tabs.Content value={value} className={cn('min-w-0 outline-none', className)}>
      {children}
    </Tabs.Content>
  )
}
