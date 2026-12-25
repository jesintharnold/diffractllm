import { createContext, useContext } from 'react'

// Lets a page header open the drawer. Outside the shell (tests, the login page later) it does nothing.
export const ShellContext = createContext<{ openDrawer: () => void }>({
  openDrawer: () => undefined,
})

export const useShell = () => useContext(ShellContext)
