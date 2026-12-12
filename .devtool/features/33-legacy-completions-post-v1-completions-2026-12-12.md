---
id: "33-legacy-completions-post-v1-completions-2026-12-12"
status: "backlog"
priority: "low"
assignee: null
dueDate: null
created: "2026-12-12T18:28:01.000Z"
modified: "2026-12-12T18:28:01.000Z"
completedAt: null
labels: ["P2", "phase-3", "openai", "azure", "billing"]
order: "aA"
---

# 3.3 Legacy completions POST v1 completions

**Roadmap:** 3.3 · **Priority:** P2 · **Needs:** Phase 0 (independent of F5)

## Why
Some older clients and OpenAI-compatible servers (vLLM) still use `/v1/completions`. Rare, but billed.

## What
- Pass the body through with `model` replaced; decode usage only.
- Stream like chat: set `stream_options.include_usage` on a COPY, bill from the usage chunk, forward
  that chunk only when the client asked (`chat_completion.go:165`, `chat.go:93`). Never bill a stream
  $0 for a missing usage chunk.
- OpenAI; Azure `{endpoint}/openai/v1/completions` by default (deployments route with
  `route_style: deployment`); the "custom" provider after 1.3-pre.

## Done when
- [ ] JSON and stream are billed on OpenAI and Azure, and a stream without the client's
      include_usage is still billed.

Source: `reference/documentation/endpoint-roadmap-response.llm.txt` and roadmap v2 (dc2a630).
