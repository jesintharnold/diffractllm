---
id: "32-conversations-api-2026-12-12"
status: "backlog"
priority: "medium"
assignee: null
dueDate: null
created: "2026-12-12T18:28:01.000Z"
modified: "2026-12-12T23:04:22.173Z"
completedAt: null
labels: ["P1", "phase-3", "openai", "responses"]
order: "a5"
---

# 3.2 Conversations API

**Roadmap:** 3.2 · **Priority:** P1 · **Needs:** F3 ✓, F5 ✓; add its F4 interface in this card (`ConversationsProvider`); add `conversation_id` to `sealedPathParams`

## Why
Responses can keep state in a conversation (`conversation` parameter) instead of chaining
`previous_response_id`. Clients need the 8 conversation routes to create and manage them. None exist.

## What
- Routes (pinned, not billed): create, get, update, delete; items list, create, get, delete.
- Create has no model: require the pin (else 400). Seal the conversation id (a new `sealedid` family for
  `conv_`), as F5 does for responses.
- Every other route: open the sealed conversation_id (owner check and credential pin).
- A Responses create with `conversation`: open the sealed id, which drops the pin-header rule for it;
  refused on bridged models (2.5).
- OpenAI only. **Azure does not serve it** (live 404, V2): do not implement ConversationsProvider.

## Done when
- [ ] Create a conversation, use it in two Responses calls with the same pin, list its items, delete
      it; key B gets 404 on all of these.

Source: `reference/documentation/endpoint-roadmap-response.llm.txt` and roadmap v2 (dc2a630).
