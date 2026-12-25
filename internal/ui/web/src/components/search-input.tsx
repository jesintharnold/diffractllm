import { Search, X } from 'lucide-react'
import { useEffect, useState } from 'react'
import { Input } from '@/components/ui/input'

const SETTLE_MS = 250

// Reports what was typed once the typing pauses, or at once on Enter and on clear.
export function SearchInput({
  label,
  value,
  onChange,
  className,
}: {
  label: string
  value: string
  onChange: (next: string) => void
  className?: string
}) {
  const [text, setText] = useState(value)
  const [known, setKnown] = useState(value)
  if (value !== known) {
    // The value changed elsewhere (a cleared filter, the Back button), not by typing here.
    setKnown(value)
    if (value !== text.trim()) setText(value)
  }

  useEffect(() => {
    if (text.trim() === value) return
    const timer = setTimeout(() => {
      onChange(text.trim())
    }, SETTLE_MS)
    return () => {
      clearTimeout(timer)
    }
  }, [text, value, onChange])

  return (
    <Input
      type="text"
      role="searchbox"
      icon={Search}
      value={text}
      placeholder={label}
      aria-label={label}
      className={className}
      onChange={(e) => {
        setText(e.target.value)
      }}
      onKeyDown={(e) => {
        if (e.key === 'Enter') onChange(text.trim())
      }}
      end={
        text && (
          <button
            type="button"
            aria-label="Clear search"
            onClick={() => {
              setText('')
              onChange('')
            }}
            className="-mr-1.5 grid size-6 shrink-0 place-items-center rounded-sm text-muted-foreground outline-none hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring"
          >
            <X className="size-3.5" />
          </button>
        )
      }
    />
  )
}
