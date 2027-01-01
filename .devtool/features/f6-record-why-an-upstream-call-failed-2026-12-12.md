---
id: "f6-record-why-an-upstream-call-failed-2026-12-12"
status: "backlog"
priority: "medium"
assignee: null
dueDate: null
created: "2026-12-12T18:28:01.000Z"
modified: "2027-01-01T18:30:47.000Z"
completedAt: null
labels: ["P1", "phase-0", "observability", "stage-2"]
order: "aD"
---

# F6 Record why an upstream call failed

**Plan (2027-01-01):** stage 2 (Safe to run), step 8 of 17

**Roadmap:** F6 · **Priority:** P1 · **Needs:** nothing (any time)

## Why
During the live tests a 74-second network outage gave 14 failures logged only as
"502 upstream_unavailable". The cause (each attempt hit the 5 s dial timeout) had to be guessed from
timing. Operators need the cause in the request log to tell a network problem from a provider one.

## What
- Classify the transport error in `internal/transport`: dial_timeout, dns, connection_reset, tls,
  response_header_timeout, stream_idle, body_too_large.
- New request-log column `upstream_cause` (DuckDB migration; can share 0003 with 2.5's served_via).
- Show it in the request detail.

## Done when
- [ ] A forced dial timeout, DNS failure and reset each log their cause; the request detail shows it.

Source: `reference/documentation/endpoint-roadmap-response.llm.txt` and roadmap v2 (dc2a630).
