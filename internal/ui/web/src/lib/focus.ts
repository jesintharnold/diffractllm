// A dialog gives focus back to what opened it. When that is gone (its row was deleted), the title of
// the page takes it, so the keyboard does not start again from the top of the window.
export function keepFocus() {
  setTimeout(() => {
    if (document.activeElement === document.body) {
      document.querySelector<HTMLElement>('main h1')?.focus()
    }
  })
}
