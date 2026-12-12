---
id: "31-stored-chat-completions-2026-12-12"
status: "backlog"
priority: "medium"
assignee: null
dueDate: null
created: "2026-12-12T18:28:01.000Z"
modified: "2026-12-12T23:04:22.173Z"
completedAt: null
labels: ["P1", "phase-3", "openai", "security"]
order: "a4"
---

# 3.1 Stored chat completions

**Roadmap:** 3.1 · **Priority:** P1 · **Needs:** F3 ✓, F5 ✓; add its F4 interface in this card (`ChatStoreProvider`); add `completion_id` to `sealedPathParams`

## Why
A chat completion created with `store: true` is kept by the provider; clients (evals, distillation,
audit) list, read, update and delete them. The gateway serves none of the 5 routes. The list route is
the reason F5 must exist first: without the owner filter it leaks every key's completions.

## What
- Routes (pinned, not billed): list, get, update metadata, delete, messages.
- Create with `store: true`: set the owner tag (overwrite the client value) and seal the id (a new
  `sealedid` family for `chatcmpl-`), as F5 does for responses. No table.
- List: require the pin (else 400); force `metadata[diffract_owner]` = the caller's tag.
- get, update, messages, delete: open the sealed id (owner check and credential pin, as F5).
- OpenAI only. **Azure: do not implement ChatStoreProvider** (live: nothing is stored on our
  resource, V2). Re-test in another region first (V6).

## Done when
- [ ] Create with store, then list (only own), get, update, messages, delete all work; key B's list
      never shows key A's completions.

Source: `reference/documentation/endpoint-roadmap-response.llm.txt` and roadmap v2 (dc2a630).
