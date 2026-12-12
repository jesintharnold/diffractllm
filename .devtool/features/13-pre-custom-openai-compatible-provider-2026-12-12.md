---
id: "13-pre-custom-openai-compatible-provider-2026-12-12"
status: "backlog"
priority: "medium"
assignee: null
dueDate: null
created: "2026-12-12T18:28:01.000Z"
modified: "2026-12-12T18:28:01.000Z"
completedAt: null
labels: ["P1", "phase-1b", "decision-needed"]
order: "a8"
---

# 1.3-pre Custom OpenAI-compatible provider

**Roadmap:** 1.3-pre · **Priority:** P1 · **Needs:** Phase 0, and a product decision first

## Why
Rerank (and chat) against a self-hosted server such as vLLM, Ollama or LM Studio fails three ways
today:
1. The OpenAI provider requires an API key ("missing api key", `provider.go:218`); self-hosted
   servers usually have none.
2. Private addresses are blocked unless `allow_private_network` is set (`network.go:49`), and that is
   per PROVIDER, so it would also open OpenAI's real endpoint to private addresses.
3. The model-access hook refuses models not in the catalog ("unknown model").

## What
Use `kinds.ProviderCustom` (exists, unused, `provider.go:16`) with:
- an API key that is optional per credential;
- `allow_private_network` per credential, not per provider;
- models declared on the credential, with a custom price or $0, so the model-access hook and billing
  see them.
This also opens vLLM, Ollama and LM Studio for chat, not only for rerank.

## Done when
- [ ] The decision is recorded; a keyless private vLLM credential serves chat with a declared model.

Source: `reference/documentation/endpoint-roadmap-response.llm.txt` and roadmap v2 (dc2a630).
