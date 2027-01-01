---
id: "13-pre-custom-openai-compatible-provider-2026-12-12"
status: "todo"
priority: "high"
assignee: null
dueDate: null
created: "2026-12-12T18:28:01.000Z"
modified: "2027-01-02T09:00:00.000Z"
completedAt: null
labels: ["P1", "stage-1"]
order: "a0"
---

# 1.3-pre Custom provider

**Plan (2027-01-01):** stage 1 (Models and endpoints), step 1 of 17

**Roadmap:** 1.3-pre · **Plan:** `reference/documentation/provider-architecture-plan.md` (version 6, for review). No code is written.

## Why
An admin cannot add a self-hosted or compatible model server (vLLM, Ollama, LM Studio, a Cohere model on Azure).
The OpenAI provider needs an API key, private addresses are blocked, and the gateway refuses models that are not in the catalog.

## What
- The admin adds a provider in the console: name, provider type (OpenAI or Azure), auth mode, base URL, endpoints and models with a price.
- One custom provider serves chat, Responses, embeddings and rerank.
- The built-in OpenAI and Azure providers do not change. They answer "not supported" for rerank and OCR.

## Open points
Version 6 of the plan (2027-01-02) covers the prices, the rerank unit, the endpoints for each model, the secret rule, the load order and the endpoint filter.
It also keeps the catalog sync away from custom providers and their price rows.
- [ ] Correct first: a model name with no provider can go to a provider where the virtual key blocks the model (plan, section 4).
- [ ] Decide: no read or delete of stored responses; the price is mandatory and `0` is permitted; send the original chat body.

## Done when
- [ ] Version 6 is approved.
- [ ] A custom provider on a private address with no key serves chat, Responses, embeddings and rerank.
- [ ] The request log shows the tokens or the searches, and the cost. It shows "Usage missing" when the server sends no usage.
- [ ] The console can add, edit and delete a custom provider.

Sources: `_review/codex-provider-issue.md`, `_review/REPORT-2027-01-02.md` and the discussion of 2027-01-01.
