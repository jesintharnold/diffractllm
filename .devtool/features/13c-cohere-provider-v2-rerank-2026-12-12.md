---
id: "13c-cohere-provider-v2-rerank-2026-12-12"
status: "backlog"
priority: "low"
assignee: null
dueDate: null
created: "2026-12-12T18:28:01.000Z"
modified: "2026-12-12T18:28:01.000Z"
completedAt: null
labels: ["P2", "phase-1b"]
order: "aC"
---

# 1.3c Cohere provider v2 rerank

**Roadmap:** 1.3c · **Priority:** P2 · **Needs:** 1.3a

## Why
Cohere's own API is the main rerank provider; a native provider bills in Cohere's search units.

## What
- New provider package `internal/providers/cohere`, `/v2/rerank`, billed in search units.

## Done when
- [ ] Cohere rerank works and is billed per search unit.

Source: `reference/documentation/endpoint-roadmap-response.llm.txt` and roadmap v2 (dc2a630).
