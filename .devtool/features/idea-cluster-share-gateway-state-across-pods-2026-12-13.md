---
id: "idea-cluster-share-gateway-state-across-pods-2026-12-13"
status: "backlog"
priority: "medium"
assignee: null
dueDate: null
created: "2026-12-13T07:00:00.000Z"
modified: "2027-01-01T18:30:47.000Z"
completedAt: null
labels: ["cluster", "scale", "stage-4"]
order: "aJ"
---

# Cluster mode: share gateway state across pods

**Plan (2027-01-01):** stage 4 (Scale), step 14 of 17

**Needs:** Postgres support (step 9).
**Question to answer first:** agentgateway has no traffic between pods. Its pods share one Postgres, which tells them about changes. That is much simpler than gossip and gRPC, and can be sufficient for a few pods. Our plan rejected it because it aims at 100 pods in many regions.

**Status:** requirements and direction agreed (2026-12-22). Detailed design not yet approved.
**Plan:** `reference/documentation/cluster-mode-plan.md` (version 1).

## Why
Each pod keeps its state in its own memory, and the store is SQLite. With two or more pods:
- Virtual-key and other configuration changes reach other pods only on the 10 s poll.
- `FlushBudgetUsage` overwrites the total with one pod's value (`sqlstore/budgets.go:216`), and `ResetBudgetWindow` sets it to 0 (`:225`). Spend from other pods is lost.
- Budgets and rate limits are counted per pod, so a key can overspend.
- Session affinity (F7) loses the binding when a turn lands on another pod.

## Direction agreed
- **Gossip (Serf on memberlist)** for membership, failure detection, join and rejoin only.
- **gRPC between pods** for data: configuration rows with versions, usage totals, the join snapshot, session claims. ACK, retry, dedup, ordering, one stream per traffic type.
- **Postgres** is the durable store. It is never on the request path.
- **Configuration:** written to the database synchronously, then sent as the full row and version to every pod. The admin call waits for the ACKs.
- **Usage:** cumulative per-pod totals go to the owner pod of each key about every 100 ms. Each pod flushes additive per-pod rows to the database about every 1 s.
- **No leader:** each job runs on the pod that owns `hash(job)`. Jobs are idempotent.
- **Embedded by default**, with optional external services allowed. One cluster per region. External relay for platforms that block pod-to-pod traffic.

## Done when
- [x] Requirements and direction agreed (plan version 1).
- [x] Session affinity across pods (I1–I3) agreed with F7 (F7 plan version 5, section 10).
- [ ] Detailed design approved: packages, types, gRPC messages, settings.
- [ ] Prerequisite: Postgres store and additive per-pod spend rows.
- [ ] First cluster release (phase 2 in the plan).

Source: discussions 2026-12-13 and 2026-12-22; debate with the Codex session `01a299d1-54e1-7cb0-aee4-41b719004b3b`.
