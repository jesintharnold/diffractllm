---
id: "console-v2-rebuild-the-console-and-serve-it-at-ui-2026-12-23"
status: "backlog"
priority: "high"
assignee: null
dueDate: null
created: "2026-12-23T17:30:00.000Z"
modified: "2026-12-23T17:30:00.000Z"
completedAt: null
labels: ["console", "ui", "design-v2"]
order: "aK"
---

# Console v2: rebuild the console and serve it at /ui

**Status:** audit done, plan written (2026-12-23). Plan not yet approved. No code changed.
**Plan:** `reference/documentation/console-v2-plan.md` (version 1).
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
- The Go binary embeds the console. `/ui/` is the real address; `/` and `/diffractllm` redirect to it.
- Login comes later. The plan keeps the places for it.

## Done when
- [ ] Plan approved, with the 5 decisions in section 15.
- [ ] Phase 1: bugs B1 to B8 fixed, each with a test.
- [ ] Phase 2: the binary serves the console at `/ui/`.
- [ ] Phase 3: tokens, three modes, shell and shared components.
- [ ] Phase 4: Catalog, Pricing, API keys, Virtual keys, Budgets.
- [ ] Phase 5: Overview, Requests, request detail, session view.
- [ ] Phase 6: Governance, Observability and Gateway settings.
- [ ] Phase 7: 375, 768, 1280 and 1440 px, all modes, keyboard, axe with no serious violations, size limits met.
- [ ] Console rules in `AGENTS.md` updated (radius, charts, font weight); L12, L13 and L18 closed.

## Not in this story
- Login and access control for the console and `/v1/admin`.
- `Idempotency-Key` and `If-Match` on the admin API (plan section 7.3).

Source: audit of `internal/ui` and design v2, 2026-12-23.
