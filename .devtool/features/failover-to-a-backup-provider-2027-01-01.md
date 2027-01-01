---
id: "failover-to-a-backup-provider-2027-01-01"
status: "backlog"
priority: "high"
assignee: null
dueDate: null
created: "2027-01-01T18:30:47.000Z"
modified: "2027-01-01T18:30:47.000Z"
completedAt: null
labels: ["P1", "routing", "reliability", "stage-2"]
order: "aB"
---

# Failover to a backup provider

**Plan (2027-01-01):** stage 2 (Safe to run), step 7 of 17

## Why
The gateway has weights, but a weight only selects the provider before the call. If that provider fails, the client gets the error.
`internal/engine/selection/health.go` has code for the health of a credential, but nothing calls it.

## What
- An ordered backup list for a model. The gateway tries the next entry after a failure.
- The gateway skips a bad provider for a short time, then tries it again.
- The existing weights stay as they are. They select the first provider.
- No conditions and no expression language. Those are not in this card.

## Rules to design
- Which failures start the failover: timeout, connection error, 429 and 5xx. A 400 from the client does not.
- After the first byte of a stream, the gateway cannot change the provider.
- A request with a pinned credential or a stored response id stays on its provider.
- How the failover changes a session binding (session affinity).
- The log shows each attempt. The client pays only for the attempts that have usage.

## Done when
- [ ] Design approved.
- [ ] The first provider fails, and the client gets the answer of the second.
- [ ] A bad provider is skipped, and it returns after the wait time.
- [ ] The request page shows all attempts.

Reference: virtual models in agentgateway (`reference/agentgateway/crates/agentgateway/src/types/local.rs`).
