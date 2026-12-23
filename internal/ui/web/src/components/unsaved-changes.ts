import { createContext, useContext, useEffect, useState } from 'react'

export const ReportUnsaved = createContext<(unsaved: boolean) => void>(() => undefined)

// Tells the GuardedSheet around a form whether its values differ from the ones it opened with.
export function useUnsavedChanges(values: unknown) {
  const report = useContext(ReportUnsaved)
  const current = JSON.stringify(values)
  const [initial] = useState(current)
  const unsaved = current !== initial
  useEffect(() => {
    report(unsaved)
    return () => {
      report(false)
    }
  }, [report, unsaved])
}
