---
id: "v5-check-whether-azure-serves-rerank-2026-12-12"
status: "backlog"
priority: "medium"
assignee: null
dueDate: null
created: "2026-12-12T18:28:01.000Z"
modified: "2027-01-01T18:30:47.000Z"
completedAt: null
labels: ["P1", "phase-1b", "verify", "azure"]
order: "aN"
---

# V5 Check whether Azure serves rerank

**Updated 2027-01-01:** the built-in Azure provider will not serve rerank. Do this check through a custom provider of type Azure (card 1.3a).

**Roadmap:** V5 · **Priority:** P1 · **Needs:** nothing (a cheap live check)

## Why
The catalog has rerank rows for Azure (Cohere rerank on Azure). If Azure serves them, rerank (1.3a)
can ship on Azure without the "custom" provider (1.3-pre), which needs a product decision first.

## What
- Deploy a Cohere rerank model on the Foundry resource (or use an existing one) and find its route
  and body (`/v1/rerank` or `/providers/cohere/v2/rerank`).
- Record the result in the roadmap's VERIFY section.

## Done when
- [ ] The route, body and billing unit of Azure rerank are known, or "not served" is confirmed.

Source: `reference/documentation/endpoint-roadmap-response.llm.txt` and roadmap v2 (dc2a630).
