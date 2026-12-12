---
id: "f3-generic-pinned-object-route-with-named-path-par-2026-12-12"
status: "done"
priority: "high"
assignee: null
dueDate: null
created: "2026-12-12T18:28:01.000Z"
modified: "2026-12-12T23:01:16.783Z"
completedAt: "2026-12-12T23:01:16.783Z"
labels: ["P0", "phase-0", "foundation"]
order: "a5"
---

# F3 Generic pinned object route with named path parameters

**Roadmap:** F3 · **Priority:** P0 · **Needs:** F4

## Why
Phases 2 and 3 add 14 pinned routes. Conversation items have TWO IDs
(`/v1/conversations/{conversation_id}/items/{item_id}`), but today's helpers carry one:
`openai.ResponsesURL` fills only `{response_id}` (`provider.go:42`), and
`ToDMResponsesObjectRequest` reads only `PathValue("response_id")` (`responses.go:106`).

## What
- Route side: `objectRoute(method, path, kind)`; the path names its parameters; the descriptor reads
  every path parameter into a map.
- IR: `kinds.DiffractLLMObjectRequest { PathParams map[string]string; RawQuery string }`, with a
  `ResponseID()` method so existing callers compile.
- Provider side: `openai.ObjectURL(base, kind, params, rawQuery)`; each placeholder replaced with
  `url.PathEscape(value)`; a missing value is an internal error, never an empty segment.
  `ResponsesURL` becomes a thin wrapper, so AZR-1 does not change.

## Done when
- [x] The Responses lifecycle tests pass unchanged, and the live Azure run passes (2026-12-13).
- [x] Built as `objectRoute`, `kinds.DiffractLLMObjectRequest{PathParams, UpstreamPathParams}`, `openai.ObjectURL`;
      the server opens sealed path parameters from one table (`sealedPathParams`).

Source: `reference/documentation/endpoint-roadmap-response.llm.txt` and roadmap v2 (dc2a630).
