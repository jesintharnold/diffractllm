---
id: "later-chat-compatibility-gaps-unknown-fields-dropp-2026-12-12"
status: "backlog"
priority: "low"
assignee: null
dueDate: null
created: "2026-12-12T18:28:01.000Z"
modified: "2026-12-12T18:28:01.000Z"
completedAt: null
labels: ["later", "openai", "compat"]
order: "aG"
---

# Later Chat compatibility gaps unknown fields dropped

**Roadmap:** Later (deferred-work C6) · **Priority:** later

## Why
Chat re-encodes the request from a typed struct, so any request field the struct does not know
(`verbosity`, legacy `functions`, Azure `data_sources`, future fields) is dropped silently: the client
gets a 200 and the parameter did not apply. The new endpoints avoid this by passing the body through.

## What
See `deferred-work.md` C6: keep unknown top-level fields and add them back when re-encoding; test
the carried-but-untested parameters; serve stored chat completions (3.1); strip `"usage": null` only
if wanted; test against OpenAI itself.

Source: `reference/documentation/endpoint-roadmap-response.llm.txt` and roadmap v2 (dc2a630).
