import { Monitor, Moon, Sun, SunMoon } from 'lucide-react'
import { Button } from '@/components/ui/button'
import {
  Menu,
  MenuContent,
  MenuLabel,
  MenuRadioGroup,
  MenuRadioItem,
  MenuTrigger,
} from '@/components/ui/dropdown-menu'
import { setTheme, THEMES, useTheme, type Theme } from '@/lib/theme'

const ICONS = { dark: Moon, light: Sun, classic: SunMoon, system: Monitor }

export function ThemeSwitch({ side = 'top' }: { side?: 'top' | 'right' }) {
  const theme = useTheme()
  const Icon = ICONS[theme]

  return (
    <Menu>
      <MenuTrigger asChild>
        <Button
          variant="ghost"
          size="icon-sm"
          className="text-muted-foreground"
          aria-label={`Theme: ${THEMES.find((t) => t.value === theme)?.label ?? theme}`}
        >
          <Icon />
        </Button>
      </MenuTrigger>
      <MenuContent side={side} align="end">
        <MenuLabel>Theme</MenuLabel>
        <MenuRadioGroup
          value={theme}
          onValueChange={(next) => {
            setTheme(next as Theme)
          }}
        >
          {THEMES.map((t) => {
            const ItemIcon = ICONS[t.value]
            return (
              <MenuRadioItem key={t.value} value={t.value}>
                <ItemIcon className="size-3.5 text-muted-foreground" />
                {t.label}
              </MenuRadioItem>
            )
          })}
        </MenuRadioGroup>
      </MenuContent>
    </Menu>
  )
}
