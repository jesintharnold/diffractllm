---
id: "13b-rerank-via-nvidia-nim-ranking-2026-12-12"
status: "backlog"
priority: "low"
assignee: null
dueDate: null
created: "2026-12-12T18:28:01.000Z"
modified: "2027-01-01T18:30:47.000Z"
completedAt: null
labels: ["P2", "phase-1b"]
order: "aU"
---

# 1.3b Rerank via NVIDIA NIM ranking

**Updated 2027-01-01:** not now. When a customer needs it, add it as one more provider type of the custom provider, not as a new provider package.

**Roadmap:** 1.3b · **Priority:** P2 · **Needs:** 1.3a

## Why
NVIDIA NIM serves reranking at `/v1/ranking` with a different shape; clients using the gateway's
rerank shape should reach NIM models too.

## What
- Map query/documents → `query{text}`/`passages[{text}]`, and `rankings` → results. At most 512 passages.
- Score: return the raw logit as `relevance_score` and add `"score_kind": "logit"`. Never apply a
  sigmoid silently.

## Done when
- [ ] The NIM mapping and the labelled logit are tested.

Source: `reference/documentation/endpoint-roadmap-response.llm.txt` and roadmap v2 (dc2a630).
