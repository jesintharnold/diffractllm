---
id: "console-v2-rebuild-the-console-and-serve-it-at-ui-2026-12-23"
status: "done"
priority: "high"
assignee: null
dueDate: null
created: "2026-12-23T17:30:00.000Z"
modified: "2026-12-25T18:00:54.964Z"
completedAt: "2026-12-25T18:00:54.964Z"
labels: ["console", "ui", "design-v2"]
order: "aK"
---

# Console v2: rebuild the console and serve it at /ui

**Status:** done (2026-12-25). Phases 1 to 6 are committed (`45779fc`). What is left moved to `console-v2-follow-up-gateway-settings-data-and-the-2026-12-25.md`.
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
- Open-source parts with our tokens: shadcn/Radix (have), visx for charts, react-hook-form. No animation library.
- The Go binary embeds the console. It has one address, `/ui/`. The base URL `/` redirects to it.
- Login comes later. The plan keeps the places for it.

## Done when
- [x] Plan approved. One decision stays open: phone and tablet frames.
- [x] Phase 1: bugs B1 to B8 fixed, each with a test.
- [x] Phase 2: the binary serves the console at `/ui/`.
- [x] Phase 3: tokens, three modes, shell, security policy and the shared components that 1.x uses. Form components come with the first layout that needs them.
- [x] Layout 1.x: Overview, sidebar and loading. The metrics API now gives counts per status code, provider and model, and the `4xx` and `5xx` filters.
- [x] Layouts 2.x to 7.x, 9.x and 10.x.
- [x] Layouts 8.1 and 8.2: request list and request detail (simple path, waterfall, zoom).
- [x] Layout 8.3 (one session), the session card and the pod in 8.2. Plan: `reference/documentation/sessions-and-provider-settings-plan.md`.
- [x] Provider settings: back to the gateway defaults, and 0 retries.
- [x] Phase 4: Catalog, Pricing, API keys, Virtual keys, Budgets.
- [x] Phase 5: Overview, Requests, request detail, session view.
- [x] Phase 6: Governance, Observability and Gateway settings.
- [x] Console rules in `AGENTS.md` updated (radius, charts, font); L12 and L18 closed.

## Not in this story
- The rest of the Gateway page, phase 7 and lead L13: see `console-v2-follow-up-gateway-settings-data-and-the-2026-12-25.md`.
- Login, access control, `Idempotency-Key` and `If-Match` for `/v1/admin`: see `admin-api-login-safe-retries-and-lost-update-prote-2026-12-24.md`.

Source: audit of `internal/ui` and design v2, 2026-12-23.
