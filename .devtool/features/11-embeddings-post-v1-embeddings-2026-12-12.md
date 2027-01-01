---
id: "11-embeddings-post-v1-embeddings-2026-12-12"
status: "review"
priority: "high"
assignee: null
dueDate: null
created: "2026-12-12T18:28:01.000Z"
modified: "2027-01-01T18:30:47.000Z"
completedAt: null
labels: ["P0", "phase-1", "openai", "azure", "billing", "stage-1"]
order: "a8"
---

# 1.1 Embeddings POST v1 embeddings

**Plan (2027-01-01):** stage 1 (Models and endpoints), step 5 of 17

**State:** built and committed in `13e792a` (2027-01-01). What is left is the check against the live provider. It is part of "End-to-end test of all models and endpoints".

**Roadmap:** 1.1 · **Priority:** P0 · **Needs:** Phase 0

## Why
Embeddings are small, common (every RAG pipeline) and billed, and the gateway does not serve them.
The catalog already prices 226 embedding models, including Azure's text-embedding-3-small/-large,
ada-002 and Cohere-embed-v3.

## What
- Pass the body through with only `model` replaced (the `BuildResponsesPayload` pattern,
  `responses.go:177`). Do not decode `input`; keep `encoding_format` and `dimensions`.
- Return the provider bytes as Raw (base64 output byte for byte); decode only usage.
- Billing: `usage.prompt_tokens` × the catalog input price. No stream.
- OpenAI: `{base}/v1/embeddings`. Azure: `{endpoint}/openai/v1/embeddings` by default; the deployments
  route only with `route_style: deployment` (as chat, `openai_route.go:28`). Live: the v1 route exists.
- Unknown model is a **400** invalid_parameter (model-access hook), not a 404.

## Done when
- [ ] Provider E2E files: base64 unchanged; Azure v1 URL; Azure deployment-route URL.
- [ ] `internal/server/embeddings_test.go`: usage billed; alias rewrite; unknown model → 400.
- [ ] The Node SDK calls `/openai/v1/embeddings` through the gateway (OpenAI fake upstream, Azure
      live) and the request log shows tokens and cost.

Source: `reference/documentation/endpoint-roadmap-response.llm.txt` and roadmap v2 (dc2a630).
