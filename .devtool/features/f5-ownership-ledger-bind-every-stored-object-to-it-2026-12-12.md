---
id: "f5-ownership-ledger-bind-every-stored-object-to-it-2026-12-12"
status: "todo"
priority: "critical"
assignee: null
dueDate: null
created: "2026-12-12T18:28:01.000Z"
modified: "2026-12-12T18:28:01.000Z"
completedAt: null
labels: ["P0", "phase-0", "security"]
order: "a2"
---

# F5 Ownership ledger bind every stored object to its virtual key

**Roadmap:** F5 · **Priority:** P0 (security fix in shipped code) · **Needs:** F1

## Why
This is a gap in code that is already shipped. A pin is checked against the **credential** only,
not against the **virtual key**. Two virtual keys that share a credential (the normal setup: one
Azure credential, many customers) can already retrieve, delete, list the input items of, and
continue (`previous_response_id`) each other's stored responses, if one learns the other's ID.

It gets worse with the roadmap: Phase 3's list route (`GET /v1/chat/completions`) needs no ID. With a
pin, it would return every stored chat completion on that credential, from every key. That is a
cross-customer data leak. F5 must be done before 2.1–2.3 and Phase 3.

## What
Full design: `p0-plan.md` section 4 (P0.2).
- Table `sqlstore.StoreOwnedObject` (GORM AutoMigrate): object_id, family
  (response | chat_completion | conversation), virtual_key_id, credential_id, provider, model,
  budget_id, state, created_at. `state` is used by 2.2 (pending | settled).
- Record a row on every create that stores state (Responses with store not false; later 3.1, 3.2).
- Check on every pinned call, and on create with `previous_response_id` or `conversation`:
  - caller owns it → continue
  - another key owns it → **404 "not found"** (does not reveal that it exists)
  - no row (unmanaged ID) → setting `unmanaged_ids`: **deny by default**, with a transition switch
    `allow_unmanaged_until=<date>` for IDs created before the ledger.
- Owner tag for list calls (3.1): `diffract_owner` = HMAC-SHA256(server secret, virtual_key_id), hex,
  first 32 chars. Never send the raw key ID. Set it on every stored create (overwrite the client's
  value); force it as a filter on every list. If the client already sends 16 metadata pairs
  (OpenAI's limit), return the gateway's 400.
- LRU cache in front of the owner lookup; never on the plain chat path.
- Worker job deletes rows older than 30 days (the provider's retention).

## Done when
- [ ] Key A cannot GET, DELETE, list input items of, or continue a response key B created on the
      same credential (404).
- [ ] An unmanaged ID is refused by default, and allowed only before `allow_unmanaged_until`.
- [ ] The plain chat path does not touch the ledger (no extra query, in a test).

Source: `reference/documentation/endpoint-roadmap-response.llm.txt` and roadmap v2 (dc2a630).
