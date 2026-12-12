---
id: "v6-re-test-azure-stored-chat-completions-2026-12-12"
status: "backlog"
priority: "low"
assignee: null
dueDate: null
created: "2026-12-12T18:28:01.000Z"
modified: "2026-12-12T18:28:01.000Z"
completedAt: null
labels: ["P2", "verify", "azure"]
order: "aD"
---

# V6 Re-test Azure stored chat completions

**Roadmap:** V6 · **Priority:** P2 · **Needs:** nothing

## Why
On our Azure resource, a chat completion created with `store: true` was not stored (routes answer,
everything 404, the list stays empty). Azure may limit stored completions to some regions or models.
3.1 leaves Azure unsupported until this is checked.

## What
- Check Microsoft's region and model limits for stored completions; re-test in a supported region.

## Done when
- [ ] Either Azure stores and lists completions (then extend 3.1 to Azure), or "unsupported" is confirmed.

Source: `reference/documentation/endpoint-roadmap-response.llm.txt` and roadmap v2 (dc2a630).
