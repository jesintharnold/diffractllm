---
id: "console-v2-rebuild-the-console-and-serve-it-at-ui-2026-12-23"
status: "in-progress"
priority: "high"
assignee: null
dueDate: null
created: "2026-12-23T17:30:00.000Z"
modified: "2026-12-23T19:12:56.498Z"
completedAt: null
labels: ["console", "ui", "design-v2"]
order: "aK"
---

# Console v2: rebuild the console and serve it at /ui

**Status:** plan approved (2026-12-24). Phase 1 is committed. Phase 2 is coded and waits for review.
**Plan:** `reference/documentation/console-v2-plan.md` (version 2).
**Design:** `ui/design/diffractllm-console-v2.pen`.

## Why
- Design v2 is ready, and the code still has the v1 look.
- The audit found 8 correctness bugs. Examples: 14.2 million shows as "14.2"; unsaved edits can disappear; a new secret can be lost; hidden tabs continue to send requests.
- Every screen loads in one 908 kB file (271 kB gzip).
- The gateway does not serve the console (lead L18).
- There are no console tests.

## Direction proposed
- Keep the code base and change it screen by screen.
- 48 components: 42 shared, 6 for one feature. Anything used on two or more screens is shared.
- Open-source parts with our tokens: shadcn/Radix (have), visx for charts, TanStack Table, react-hook-form. No animation library.
- The Go binary embeds the console. It has one address, `/ui/`. The base URL `/` redirects to it.
- Login comes later. The plan keeps the places for it.

## Done when
- [x] Plan approved. One decision stays open: phone and tablet frames.
- [x] Phase 1: bugs B1 to B8 fixed, each with a test.
- [x] Phase 2: the binary serves the console at `/ui/`.
- [ ] Phase 3: tokens, three modes, shell and shared components.
- [ ] Phase 4: Catalog, Pricing, API keys, Virtual keys, Budgets.
- [ ] Phase 5: Overview, Requests, request detail, session view.
- [ ] Phase 6: Governance, Observability and Gateway settings.
- [ ] Phase 7: 375, 768, 1280 and 1440 px, all modes, keyboard, axe with no serious violations, size limits met.
- [ ] Console rules in `AGENTS.md` updated (radius, charts, font weight); L12, L13 and L18 closed.

## Not in this story
- Login, access control, `Idempotency-Key` and `If-Match` for `/v1/admin`: see `admin-api-login-safe-retries-and-lost-update-prote-2026-12-24.md`.

Source: audit of `internal/ui` and design v2, 2026-12-23.
