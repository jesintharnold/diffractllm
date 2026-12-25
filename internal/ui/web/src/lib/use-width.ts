import { useLayoutEffect, useRef, useState } from 'react'

const BEFORE_MEASURE = 720

// The width of an element, kept up to date. A chart draws in real pixels, so its text never scales.
export function useWidth<T extends HTMLElement>() {
  const ref = useRef<T>(null)
  const [width, setWidth] = useState(BEFORE_MEASURE)

  useLayoutEffect(() => {
    const el = ref.current
    if (!el) return
    const measure = () => {
      const next = Math.round(el.getBoundingClientRect().width)
      if (next > 0) setWidth(next)
    }
    measure()
    const observer = new ResizeObserver(measure)
    observer.observe(el)
    return () => {
      observer.disconnect()
    }
  }, [])

  return [ref, width] as const
}
