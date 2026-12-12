---
id: "f2-kind-flags-for-every-new-request-kind-2026-12-12"
status: "done"
priority: "high"
assignee: null
dueDate: null
created: "2026-12-12T18:28:01.000Z"
modified: "2026-12-12T23:01:16.783Z"
completedAt: "2026-12-12T23:01:16.783Z"
labels: ["P0", "phase-0", "foundation"]
order: "a3"
---

# F2 Kind flags for every new request kind

**Roadmap:** F2 · **Priority:** P0 · **Needs:** nothing (do it with F4)

## Why
`RequiresModel`, `IsBillable` and `ModelType` (`internal/core/kinds/request_kind.go`) decide routing,
the price lookup and the "missing price" setting for every request. Each new endpoint needs its
kind declared once, with all three flags decided, or it is routed or billed wrongly.

## What
Add the new kinds with the table in roadmap F2: embedding (billable), moderation (not billable, V1),
rerank (billable), responses_cancel, responses_stream_get, the 5 chat_store_* kinds, the 8
conversation_* kinds (all pinned, not billable), completion (billable).
- A background response is billed by the 2.2 settlement, never by the GET.
- Rerank needs a per-query usage field: reuse `Usage.SearchQueries` (`usage.go:101`) or add
  `RerankQueries`. Decide in the 1.3 plan.

## Done when
- [x] Every kind in the F2 table exists with its three flags, and a test covers the flags
      (`TestRequestKindFlags`). Stored-object kinds share `IsStoredObject()`; moderation is not billable.

Source: `reference/documentation/endpoint-roadmap-response.llm.txt` and roadmap v2 (dc2a630).
