// The nonce the gateway put in this page. Two Radix parts add a <style> tag (the scroll lock and the
// select list); with the nonce the content security policy lets them, and nothing else.
export const cspNonce = document.querySelector<HTMLMetaElement>('meta[property="csp-nonce"]')?.nonce

// The scroll lock reads the nonce from this global (package get-nonce).
Object.assign(globalThis, { __webpack_nonce__: cspNonce })
