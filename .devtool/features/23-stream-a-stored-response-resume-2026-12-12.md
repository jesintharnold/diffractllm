---
id: "23-stream-a-stored-response-resume-2026-12-12"
status: "backlog"
priority: "medium"
assignee: null
dueDate: null
created: "2026-12-12T18:28:01.000Z"
modified: "2027-01-01T18:30:47.000Z"
completedAt: null
labels: ["P1", "phase-2", "responses", "openai", "azure", "stage-1"]
order: "a5"
---

# 2.3 Stream a stored response resume

**Plan (2027-01-01):** stage 1 (Models and endpoints), step 3 of 17

**Roadmap:** 2.3 · **Priority:** P1 · **Needs:** 2.2 (same change set is fine)

## Why
A client that loses its connection during a long (background) stream must resume without losing or
duplicating events. Refused with a 400 today (`responses.go:103`). Azure serves it (live:
`starting_after=2` resumed at sequence_number 3).

## What
- Remove the 400; reuse the Responses stream handler with method GET.
- Forward `starting_after` unchanged. A terminal event settles through 2.2.
- OpenAI AND Azure.

## Done when
- [ ] An interrupted stream resumes with no duplicate events, on both providers.

Source: `reference/documentation/endpoint-roadmap-response.llm.txt` and roadmap v2 (dc2a630).
