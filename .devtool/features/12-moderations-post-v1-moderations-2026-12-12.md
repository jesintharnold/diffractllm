---
id: "12-moderations-post-v1-moderations-2026-12-12"
status: "todo"
priority: "high"
assignee: null
dueDate: null
created: "2026-12-12T18:28:01.000Z"
modified: "2026-12-12T18:28:01.000Z"
completedAt: null
labels: ["P0", "phase-1", "openai"]
order: "a7"
---

# 1.2 Moderations POST v1 moderations

**Roadmap:** 1.2 · **Priority:** P0 · **Needs:** 1.1

## Why
Small, and the base for a later pre-call "moderation guard" hook in front of chat and Responses.

## What
- `model` is optional in the spec. Set the default BEFORE the model-access hook runs (in the
  descriptor's ToDiffract, as `ToDMResponsesRequest` sets RequestedModel), or the request fails with
  400 "Missing required parameter: model". Default: setting `moderation.default_model` =
  `omni-moderation-latest` (in the catalog, $0). Write it into the forwarded body.
- Pass `input` through; decode only `results[].flagged` for the log. `IsBillable = false` (V1).
- OpenAI: `{base}/v1/moderations`. **Azure does not serve it** (live 404, V2): do not implement
  ModerationsProvider on Azure, so the client gets the gateway's 400, not Azure's 404.
- Keep the provider call reusable for the moderation guard.

## Done when
- [ ] With and without `model` works on OpenAI; an Azure model gets the gateway's 400; the log shows
      flagged true/false.

Source: `reference/documentation/endpoint-roadmap-response.llm.txt` and roadmap v2 (dc2a630).
