---
id: "21-responses-cancel-2026-12-12"
status: "backlog"
priority: "medium"
assignee: null
dueDate: null
created: "2026-12-12T18:28:01.000Z"
modified: "2027-01-01T18:30:47.000Z"
completedAt: null
labels: ["P1", "phase-2", "responses", "openai", "azure", "stage-1"]
order: "a3"
---

# 2.1 Responses cancel

**Plan (2027-01-01):** stage 1 (Models and endpoints), step 3 of 17

**Roadmap:** 2.1 · **Priority:** P1 · **Needs:** F3 ✓, F5 ✓; add its F4 interface in this card (`ResponsesCancel`). Route: one `objectRoute` line

## Why
A background response can run for minutes; the client must be able to stop it (and stop paying for
it). The gateway has no cancel route today (404). Azure serves it (live): a background response →
200 "cancelled", usage 0; a synchronous one → 400 "Cannot cancel a synchronous response.".

## What
- `objectRoute(POST, "/v1/responses/:response_id/cancel", ResponsesCancelRequest)`.
- ResponsesCancel on OpenAI AND Azure (the same object call as retrieve).
- F5 owner check: open the sealed response id (`openResponseIDs` in `server/responses.go`); no pin header needed.

## Done when
- [ ] Cancel works on both providers, and key B cannot cancel key A's response.

Source: `reference/documentation/endpoint-roadmap-response.llm.txt` and roadmap v2 (dc2a630).
