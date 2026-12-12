---
id: "13a-rerank-passthrough-2026-12-12"
status: "backlog"
priority: "medium"
assignee: null
dueDate: null
created: "2026-12-12T18:28:01.000Z"
modified: "2026-12-12T18:28:01.000Z"
completedAt: null
labels: ["P1", "phase-1b", "billing"]
order: "a9"
---

# 1.3a Rerank passthrough

**Roadmap:** 1.3a · **Priority:** P1 · **Needs:** 1.3-pre, or V5 = Azure serves rerank

## Why
RAG pipelines rerank retrieved documents. Rerank is not an OpenAI endpoint; "OpenAI-compatible" RAG
tools call the vLLM / Jina / Cohere-v1 shape, and the Cohere SDK calls Cohere v2. The catalog prices
42 rerank models (per query and per token).

## What
- Routes: `POST /openai/v1/rerank` (vLLM/Jina/Cohere-v1 shape) and `POST /cohere/v2/rerank`
  (Cohere v2 shape; new SDK group "cohere"). Both map to DiffractLLMRerankRequest / Response.
- Billing: per query and/or per token, from the catalog row (V4).

## Done when
- [ ] Tests: top_n; return_documents true/false; index order kept; empty documents → 400.

Source: `reference/documentation/endpoint-roadmap-response.llm.txt` and roadmap v2 (dc2a630).
