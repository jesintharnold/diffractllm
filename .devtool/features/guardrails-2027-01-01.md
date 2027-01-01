---
id: "guardrails-2027-01-01"
status: "backlog"
priority: "medium"
assignee: null
dueDate: null
created: "2027-01-01T18:30:47.000Z"
modified: "2027-01-01T18:30:47.000Z"
completedAt: null
labels: ["P1", "security", "responsible-ai", "stage-3"]
order: "aI"
---

# Guardrails

**Plan (2027-01-01):** stage 3 (For companies), step 13 of 17

**Plan:** `reference/documentation/plan-guard-rails.md`. Research and design are written. No code is written.

## Why
Companies must stop personal data and harmful text before it goes to a model or back to a user.

## What
- Phase 1: input checks with the customer's own endpoint and Azure AI Content Safety, for chat and Responses.
- Phase 2: output checks, streams, OpenAI moderation and the console pages.
- Phase 3: hide personal data, with built-in rules.
- Each guardrail can only report (`monitor`) or stop the request (`block`).

## To decide (plan, section 2.12)
- [ ] The contract of the customer's own endpoint.
- [ ] The default when a guardrail service fails.
- [ ] Streams: hold the full answer, or check in parts. agentgateway holds about 1 KB, checks it, then releases it.
- [ ] Only an admin selects guardrails.
- [ ] Selection for a team, and not only for a key, when teams exist.

## Done when
- [ ] The decisions are made and the plan is approved.
- [ ] Phase 1 works in `monitor` and in `block`.
- [ ] No cost on the hot path when no guardrail is configured.
