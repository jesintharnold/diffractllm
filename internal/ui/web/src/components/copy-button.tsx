import { Check, Copy } from 'lucide-react'
import { useEffect, useState } from 'react'
import { Button } from '@/components/ui/button'
import { copyFrom } from '@/lib/clipboard'

// Copies the text that an element of the page shows, and says so for a moment.
export function CopyButton({ label, of }: { label: string; of: () => HTMLElement | null }) {
  const [copied, setCopied] = useState(false)
  useEffect(() => {
    if (!copied) return
    const timer = setTimeout(() => {
      setCopied(false)
    }, 2000)
    return () => {
      clearTimeout(timer)
    }
  }, [copied])
  return (
    <>
      <Button
        variant="ghost"
        size="icon-sm"
        aria-label={label}
        title={label}
        onClick={() => {
          const element = of()
          if (element) void copyFrom(element).then(setCopied)
        }}
      >
        {copied ? <Check className="text-status-2xx-text" /> : <Copy />}
      </Button>
      <span role="status" className="sr-only">
        {copied ? 'Copied' : ''}
      </span>
    </>
  )
}
