---
id: "22-background-mode-with-billing-2026-12-12"
status: "backlog"
priority: "medium"
assignee: null
dueDate: null
created: "2026-12-12T18:28:01.000Z"
modified: "2027-01-01T18:30:47.000Z"
completedAt: null
labels: ["P1", "phase-2", "responses", "billing", "openai", "azure", "stage-1"]
order: "a4"
---

# 2.2 Background mode with billing

**Plan (2027-01-01):** stage 1 (Models and endpoints), step 3 of 17

**Roadmap:** 2.2 · **Priority:** P1 · **Needs:** F5 ✓, 2.1

## Why
Background mode (long agent runs) is refused with a 400 today (`responses.go:77`). It cannot simply be
turned on: a background response returns at once ("queued") with no usage; the usage arrives later.
Without a settlement step, it would be served and billed $0. It must be billed exactly once.

## What
- Remove the background 400 for providers that serve it; keep it for bridged models (2.5).
- Add statuses queued, in_progress, cancelled to ResponsesStatus.
- F5 has no ledger (sealed ids, 2026-12-13), so background billing needs its own small table: one row per
  pending background response (id, credential, virtual key, model, state). Delete the row once settled.
- Settle ONCE on the first terminal state seen from the create stream, a resume stream (2.3), a
  retrieve, or a worker job (polls pending rows older than 30 s, every 30 s; gives up after 24 h with
  an alert). "Once": `UPDATE … SET state='settled' WHERE object_id=? AND state='pending'`; bill only
  when one row changed.
- The request log only appends (`duckdb.go:184`): write a SECOND event, kind "responses_settlement",
  with response ID, usage and cost. The console links them by response ID.
- Budgets: checked on create; the spend is added at settlement.

## Done when
- [ ] A background response is billed exactly once, whether or not the client polls.
- [ ] EVERY cost and spend total includes settlement events (per-key, per-model, budget, overview,
      exports), with a test per total.

Source: `reference/documentation/endpoint-roadmap-response.llm.txt` and roadmap v2 (dc2a630).
