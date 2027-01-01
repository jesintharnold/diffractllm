---
id: "f4-provider-capability-interfaces-2026-12-12"
status: "backlog"
priority: "medium"
assignee: null
dueDate: null
created: "2026-12-12T18:28:01.000Z"
modified: "2027-01-01T18:30:47.000Z"
completedAt: null
labels: ["P0", "phase-0", "foundation"]
order: "aR"
---

# F4 Provider capability interfaces

**Updated 2027-01-01:** no separate work. Each interface comes with its endpoint. Embeddings and moderations are committed. Rerank is written but not committed.

**Roadmap:** F4 · **Priority:** P0 · **Needs:** F2 ✓

## Why
A provider without a capability must give the client the gateway's clear 400
(`NewUnsupportedEndpoint`, `internal/providers/providers.go:34`), not a crash or the provider's 404.
One optional interface per capability is how AZR-1 did it for Responses, and it lets each provider
declare exactly what it serves.

## What
- Add to `internal/providers/providers.go`: EmbeddingsProvider, ModerationsProvider, RerankProvider,
  ChatStoreProvider, ConversationsProvider, CompletionsProvider.
- Add ResponsesCancel and ResponsesStreamGet to ResponsesLifecycleProvider. This breaks OpenAI and
  Azure: implement both (Azure serves background, cancel and resume, V3).
- Assertions stay in each provider package, never in `internal/providers` (TestImportRules forbids it).

## Decision (2026-12-13)
Deferred: each interface is added with its first endpoint card (1.1, 1.2, 1.3, 2.1, 3.1, 3.2, 3.3), because
its request and response types are designed there. No interface ships without a route and a test.

## Done when
- [ ] The interfaces exist; OpenAI and Azure assert what they implement; TestImportRules passes.

Source: `reference/documentation/endpoint-roadmap-response.llm.txt` and roadmap v2 (dc2a630).
