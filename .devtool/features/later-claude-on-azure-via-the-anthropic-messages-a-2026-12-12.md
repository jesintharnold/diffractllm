---
id: "later-claude-on-azure-via-the-anthropic-messages-a-2026-12-12"
status: "backlog"
priority: "low"
assignee: null
dueDate: null
created: "2026-12-12T18:28:01.000Z"
modified: "2026-12-12T18:28:01.000Z"
completedAt: null
labels: ["later", "azure", "anthropic"]
order: "aH"
---

# Later Claude on Azure via the Anthropic Messages API

**Roadmap:** Later · **Priority:** later

## Why
The catalog has 20 Claude rows on Azure. Today a Claude model on Azure gets a clean 400 (AZR-1); it
needs Azure's Anthropic route (`/anthropic/v1/messages`), which needs an Anthropic provider first.

## What
After the Anthropic provider exists: route Claude models on Azure to `{endpoint}/anthropic/v1/messages`
for chat and Responses (azure-responses-research.md, option C).

Source: `reference/documentation/endpoint-roadmap-response.llm.txt` and roadmap v2 (dc2a630).
