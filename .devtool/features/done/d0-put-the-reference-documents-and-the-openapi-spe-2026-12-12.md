---
id: "d0-put-the-reference-documents-and-the-openapi-spe-2026-12-12"
status: "done"
priority: "critical"
assignee: null
dueDate: null
created: "2026-12-12T18:28:01.000Z"
modified: "2026-12-12T18:32:05.000Z"
completedAt: "2026-12-12T18:32:05.000Z"
labels: ["P0", "blocker", "docs"]
order: "a1"
---

# D0 Put the reference documents and the OpenAPI spec in the repository

**Roadmap:** D0 · **Priority:** P0 (blocker) · **Needs:** nothing

## Why
Several roadmap items cite documents that are not in the repository at dc2a630. An item that cites
a missing document is blocked: the agent that builds it cannot read the design it must follow.

- `reference/documentation/p0-plan.md` (the bridge code, the ownership ledger, settlement)
- `reference/documentation/deferred-work.md` (C5, C6, B5–B7)
- `reference/documentation/azure-responses-research.md`, `azure-responses-design.md`
- `refactor-architecture-final.md`
- `research/oapi/openapi.yaml` (OpenAI API spec v2.3.0)

## What
- `.gitignore` excludes `**/reference` and `**.md`, so these files cannot be committed where they are.
  Either move them to a tracked folder (for example `docs/`) or add `!` exceptions, as `.gitignore`
  already does for `internal/ui/web/index.html` and the board.
- For the OpenAPI spec, a pinned public URL is enough.
- Update every reference in the roadmap to the real location.

## Decision (2026-12-12)
**Closed without committing the documents.** The `reference/` folder stays local and git-ignored
(`**/reference` in `.gitignore`); it is not pushed to the repository. The documents are shared
directly with the agents that need them (the roadmap owner receives
`endpoint-roadmap-response.llm.txt` and `p0-plan.md` by hand).

Consequence for the other cards: a path under `reference/documentation/` means the local copy on the
main dev machine. An agent working elsewhere asks for the file instead of treating the item as blocked.

## Done when
- [x] Decision recorded: the reference documents stay local and are shared directly.

Source: `reference/documentation/endpoint-roadmap-response.llm.txt` and roadmap v2 (dc2a630).
