---
id: "13a-rerank-passthrough-2026-12-12"
status: "in-progress"
priority: "high"
assignee: null
dueDate: null
created: "2026-12-12T18:28:01.000Z"
modified: "2027-01-02T09:00:00.000Z"
completedAt: null
labels: ["P1", "billing", "stage-1"]
order: "a1"
---

# 1.3a Rerank

**Plan (2027-01-01):** stage 1 (Models and endpoints), step 2 of 17

**Roadmap:** 1.3a · **Needs:** the custom provider (1.3-pre)

## Why
RAG applications use rerank to put the best documents first.

## State
The code for `POST /openai/v1/rerank` is written, tested with mock servers and committed.
The call now sits in the `openai` provider. It must move to the custom provider. OpenAI and Azure then answer "not supported".

## Done when
- [ ] The call is in `internal/providers/custom/rerank.go`.
- [ ] The gateway reads the usage that vLLM sends.
- [ ] The price for each search and for each 1M tokens is correct, also with a price override.
- [ ] One live call to Azure rerank works through a custom provider of type Azure.
- [ ] OpenAI and Azure answer "not supported" for rerank.
