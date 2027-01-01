---
id: "response-cache-exact-match-then-semantic-2027-01-01"
status: "backlog"
priority: "low"
assignee: null
dueDate: null
created: "2027-01-01T18:30:47.000Z"
modified: "2027-01-01T18:30:47.000Z"
completedAt: null
labels: ["P2", "cost", "cache", "stage-4"]
order: "aM"
---

# Response cache exact match then semantic

**Plan (2027-01-01):** stage 4 (Scale), step 17 of 17

## Why
A repeated question costs money each time. Bifrost, LiteLLM, Portkey and Kong have a semantic cache.

## What
- Phase 1: exact match. The same request gets the stored answer. This is safe and needs no vector database.
- Phase 2: semantic match. A similar question gets the stored answer. It needs an embedding model and a vector store.
- Both are off by default.

## Risks
- A similar question is not the same question. Semantic match can return a wrong answer.
- The cache must never share an answer between teams.
- Requests with tools, and long conversations, need their own rule.

## Done when
- [ ] Phase 1: design approved. A repeated request returns from the cache, and the log shows cost 0 and "cached".
- [ ] A test proves that two teams never share an entry.
- [ ] Phase 2 has its own decision, after phase 1 has real hit numbers.
