---
id: "24-azure-responses-api-2026-12-12"
status: "done"
priority: "high"
assignee: null
dueDate: null
created: "2026-12-12T18:28:01.000Z"
modified: "2026-12-12T18:28:01.000Z"
completedAt: "2026-11-29T18:00:00.000Z"
labels: ["phase-2", "responses", "azure"]
order: "a0"
---

# 2.4 Azure Responses API

**Roadmap:** 2.4 · **Done:** commit dc2a630 (AZR-1)

## Why
Every Responses call through Azure returned 400, a Claude model on Azure returned 500, and chat-only
models reached Azure's capped Responses route.

## What was built
- `internal/providers/azure/responses_route.go`: create, stream, compact, retrieve, delete, input
  items through the OpenAI handlers, at `{endpoint}/openai/v1/responses…`.
- `input_tokens` on Azure: the gateway's 400 (Azure refuses it for models whose create works).
- Chat-only models (feed lists endpoints without /v1/responses): 400 before any upstream call.
- A Claude model on Azure: 400 instead of 500.
- One E2E test file per provider. Bruno moved to `azure/gpt-6-luna`.

## Verified
- [x] Race suite 22/22 · Bruno 23/23 live · Node SDK checklist 42/42 live · billing reconciled exactly.
- [x] Azure web_search works and is billed per query.

Source: `reference/documentation/endpoint-roadmap-response.llm.txt` and roadmap v2 (dc2a630).
