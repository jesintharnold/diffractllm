import * as React from 'react'
import { cn } from 'cn'
import { CheckIcon } from 'lucide-react'
import { DropdownMenu as MenuPrimitive } from 'radix-ui'

const Menu = MenuPrimitive.Root
const MenuTrigger = MenuPrimitive.Trigger
const MenuRadioGroup = MenuPrimitive.RadioGroup

const itemClass =
  'flex min-h-8 cursor-default items-center gap-2 rounded-sm px-2.5 text-xs outline-none select-none data-disabled:opacity-50 data-highlighted:bg-hover-band'

function MenuContent({
  className,
  align = 'end',
  sideOffset = 4,
  ...props
}: React.ComponentProps<typeof MenuPrimitive.Content>) {
  return (
    <MenuPrimitive.Portal>
      <MenuPrimitive.Content
        align={align}
        sideOffset={sideOffset}
        className={cn(
          'z-50 flex min-w-44 flex-col gap-0.5 rounded-xl border border-tag-edge bg-popover p-1 text-popover-foreground shadow-menu duration-140 ease-calm data-closed:animate-out data-closed:duration-100 data-closed:fade-out-0 data-open:animate-in data-open:fade-in-0 data-[side=bottom]:data-open:slide-in-from-top-1 data-[side=top]:data-open:slide-in-from-bottom-1',
          className,
        )}
        {...props}
      />
    </MenuPrimitive.Portal>
  )
}

function MenuItem({ className, ...props }: React.ComponentProps<typeof MenuPrimitive.Item>) {
  return <MenuPrimitive.Item className={cn(itemClass, className)} {...props} />
}

function MenuRadioItem({
  className,
  children,
  ...props
}: React.ComponentProps<typeof MenuPrimitive.RadioItem>) {
  return (
    <MenuPrimitive.RadioItem
      className={cn(itemClass, 'data-[state=checked]:font-semibold', className)}
      {...props}
    >
      {children}
      <MenuPrimitive.ItemIndicator className="ml-auto pl-4">
        <CheckIcon className="size-3.5" />
      </MenuPrimitive.ItemIndicator>
    </MenuPrimitive.RadioItem>
  )
}

function MenuLabel({ className, ...props }: React.ComponentProps<typeof MenuPrimitive.Label>) {
  return (
    <MenuPrimitive.Label
      className={cn('px-2.5 py-1.5 text-2xs font-medium text-muted-foreground', className)}
      {...props}
    />
  )
}

export { Menu, MenuContent, MenuItem, MenuLabel, MenuRadioGroup, MenuRadioItem, MenuTrigger }
