---
id: "25-responses-to-chat-bridge-reject-never-drop-2026-12-12"
status: "todo"
priority: "high"
assignee: null
dueDate: null
created: "2026-12-12T18:28:01.000Z"
modified: "2027-01-01T18:30:47.000Z"
completedAt: null
labels: ["P1", "phase-2", "responses", "azure", "stage-1"]
order: "a2"
---

# 2.5 Responses to Chat bridge reject never drop

**Plan (2027-01-01):** stage 1 (Models and endpoints), step 3 of 17

The bridge comes before OCR, because most custom servers serve only chat. It lets them answer Responses calls too.

**Roadmap:** 2.5 · **Priority:** P1 · **Needs:** Phase 0 (in parallel with 2.1–2.3, different files)

## Why
A model that serves only Chat Completions gets a 400 on every Responses call today: the 17 Azure
FW-* rows, the 8 audio rows, and every future chat-only provider (NIM, Groq, Mistral, Ollama, vLLM).
Azure's own Responses route caps FW-* output at 4,096 tokens (Bifrost #6782). Microsoft's advice for
"400 Model not supported" is to use Chat Completions; Bifrost and LiteLLM both bridge.

## What
Full code (about 940 lines, compiled and stream-tested): `p0-plan.md` section 3 (P0.1).
- New package `internal/providers/bridge`: implements `providers.ResponsesProvider` on top of any
  provider's ChatCompletion / ChatCompletionStream. The server's Responses code does not change.
- REJECT, NEVER DROP: a field chat cannot carry gets a 400 that names it (previous_response_id,
  conversation, store: true, background, built-in tools, any unread top-level field). Bifrost drops
  them silently; LiteLLM shipped that bug (#48366).
- Bridged IDs start with `resp_chat_`; lifecycle calls on them get a 400.
- Request log: `served_via = "chat"` (DuckDB migration 0003, shared with F6).

## Done when
- [ ] A chat-only model answers Responses calls (JSON and stream); each unsupported field gets its own
      named 400.

Source: `reference/documentation/endpoint-roadmap-response.llm.txt` and roadmap v2 (dc2a630).
