---
id: "f5-ownership-ledger-bind-every-stored-object-to-it-2026-12-12"
status: "done"
priority: "critical"
assignee: null
dueDate: null
created: "2026-12-12T18:28:01.000Z"
modified: "2026-12-12T22:42:15.348Z"
completedAt: "2026-12-12T22:42:15.348Z"
labels: ["P0", "phase-0", "security"]
order: "a2"
---

# F5 Sealed response ids bind every stored response to its virtual key

**Roadmap:** F5 · **Priority:** P0 (security fix in shipped code) · **Needs:** F1

## Why
This is a gap in code that is already shipped. A pin is checked against the **credential** only,
not against the **virtual key**. Two virtual keys that share a credential (the normal setup: one
Azure credential, many customers) can retrieve, delete, list the input items of, and continue
(`previous_response_id`) each other's stored responses, if one learns the other's ID.

## What
Full design: `p0-plan.md` section 2 (version 2). The ledger table was replaced by sealed ids
(decided 2026-12-13): no database write per create, no pin header, no cleanup job.
- The client gets `resp_dx1…` (144 characters): XChaCha20-Poly1305 over the provider's id, the
  credential id and the virtual key id. No secret is inside. The key comes from `aes_pass_key` (HKDF).
- The gateway opens the id before selection: the owner is checked and the credential is pinned from
  the id. The provider gets its own id (`BuildResponsesPayload` for `previous_response_id`).
- Another key's id or a damaged id → **404**. A provider id → **403**, unless
  `allow_unmanaged_response_ids` (default off). A pin for a different credential → 400.
- Lists (3.1) still need the owner tag; background billing (2.2) still needs a small pending table.

## Done when
- [x] Key A cannot GET, DELETE, list input items of, or continue a response key B created on the
      same credential (404). Unit test and live on Azure.
- [x] A provider ID is refused by default (403), and served with the pin only when
      `allow_unmanaged_response_ids` is on.
- [x] The chat path is untouched (the open step returns at once for chat).
- [x] Bruno requests updated; the two "without pin (400)" requests became "provider id (403)".
- [x] Code moved into `server/responses.go`; ids set by name with sonic/ast; `Upstream*` fields (review 2).
- [x] Handed to the owner to commit (2026-12-13).

Source: `reference/documentation/p0-plan.md` (version 2) and roadmap v2.
