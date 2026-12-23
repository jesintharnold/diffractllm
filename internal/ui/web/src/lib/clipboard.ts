// Copies the text an element shows. The Clipboard API is missing on plain http hosts, so this falls
// back to selecting the element. On false the text stays selected, ready for Ctrl+C.
export async function copyFrom(element: HTMLElement): Promise<boolean> {
  try {
    await navigator.clipboard.writeText(element.textContent)
    return true
  } catch {
    getSelection()?.selectAllChildren(element)
    // eslint-disable-next-line @typescript-eslint/no-deprecated -- the only way to copy over http
    return document.execCommand('copy')
  }
}
