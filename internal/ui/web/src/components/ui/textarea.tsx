import type { ComponentProps } from 'react'
import { useField } from '@/components/ui/field'
import { controlFocus } from '@/components/ui/input'
import { cn } from '@/lib/utils'

export function Textarea({ className, ...props }: ComponentProps<'textarea'>) {
  const field = useField()
  return (
    <textarea
      className={cn(
        'min-h-48 w-full resize-y rounded-lg border bg-background p-3 text-sm outline-none',
        controlFocus,
        className,
      )}
      {...field}
      {...props}
    />
  )
}
