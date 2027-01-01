---
id: "rate-limits-and-budgets-for-keys-teams-and-organiz-2027-01-01"
status: "backlog"
priority: "high"
assignee: null
dueDate: null
created: "2027-01-01T18:30:47.000Z"
modified: "2027-01-01T18:30:47.000Z"
completedAt: null
labels: ["P1", "governance", "billing", "stage-3"]
order: "aG"
---

# Rate limits and budgets for keys teams and organizations

**Plan (2027-01-01):** stage 3 (For companies), step 11 of 17

**Needs:** organizations and teams (step 10)

## Why
The gateway has no rate limits. One budget belongs to one active virtual key only, so a team cannot share a budget.

## What
- Rate limits: requests and tokens for each minute, hour or day.
- A limit or a budget belongs to a key, a team or an organization. A request must pass all of them.
- A refused request gets 429 with `Retry-After`.
- The check reads local memory only. It does not read the database.
- Spend stays in nano-USD.

## To decide
- [ ] Limits for each model.
- [ ] How to count tokens before the answer is complete.
- [ ] Budgets in tokens, and a mode that only reports.

## Done when
- [ ] Design approved.
- [ ] A team with two keys stops at the shared limit.
- [ ] A parallel test shows that the count is correct.
