---
id: "f7-session-affinity-keep-a-session-on-one-credential-2026-12-13"
status: "done"
priority: "high"
assignee: null
dueDate: null
created: "2026-12-13T06:00:00.000Z"
modified: "2026-12-25T18:00:54.964Z"
completedAt: "2026-12-25T18:00:54.964Z"
labels: ["P1", "routing", "cost"]
order: "a3"
---

# F7 Session affinity keep a session on one credential

**Priority:** P1 (cost) · **Needs:** nothing

## Why
Each request is load-balanced on its own, so one long chat is spread across credentials. OpenAI and
Azure cache prompt prefixes per account/resource: a session that changes credentials loses its cache
hits (cheaper cached input, lower latency). Bifrost (`x-bf-session-id`, provider + key binding, 1 h TTL)
and LiteLLM (`deployment_affinity_check.py`: session id, API key, `previous_response_id`) both ship it.

## What (design to approve)
Full plan and code: `reference/documentation/f7-session-affinity-plan.md` (version 5, the only version:
plan, complete production code, Bifrost comparison).
- **Off by default**; settings `session_affinity` and `session_affinity_ttl_seconds` (3600), live.
- Session id from `x-diffract-session-id`, else `x-claude-code-session-id`, `x-session-affinity`, `x-session-id`,
  `session-id`, `session_id`, `thread-id`, `conversation_id` (Claude Code, OpenCode, Codex CLI).
- Request headers: `x-diffract-session-affinity: off|false|0` opts out; `x-diffract-session-ttl` sets this request's TTL.
- Binding: SHA-256(virtual key + model + session id), 16 bytes -> credential. A hard pin or sealed id wins.
- New session: weighted rendezvous placement (provider weight shared by its credentials).
- Bind after a 2xx (first claim wins unless the request followed the binding); on 401/403/404/408/429/5xx or a
  timeout, a 60 s tombstone skips the failed credential; keep on a client error or a client cancel; drop at once
  when the credential is no longer a candidate.
- In memory, max 100,000 bindings. Several pods (plan section 11): every pod holds the whole table; claims,
  moves and deletes go through the key's owner pod over gRPC (cluster plan).
- Used by every model route: chat completions, responses (+stream), compact, input_tokens; later routes for free.

## Done when
- [x] Two requests with the same session id land on the same credential while weighted balancing
      would split them (`TestSessionLifecycle`, `TestE2ESessionAffinity`). Not run live with two Azure credentials.
- [x] A failed bound credential is dropped and the next request rebalances (`TestFailureClasses`, E2E with a 429).
- [x] No session header: no lookup (`BenchmarkResolve`). One 16-byte allocation stays, for the
      `X-Diffract-Affinity: none` response header. With the setting off, `Resolve` returns at once.

Source: `reference/bifrost/core/sessionaffinity.go`, `reference/litellm/litellm/router_utils/pre_call_checks/deployment_affinity_check.py`.
