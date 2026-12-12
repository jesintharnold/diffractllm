---
id: "f1-return-the-served-credential-id-on-every-model-2026-12-12"
status: "done"
priority: "high"
assignee: null
epic: null
dueDate: null
created: "2026-12-12T18:28:01.000Z"
modified: "2026-12-12T18:42:59.411Z"
completedAt: "2026-12-12T18:42:59.411Z"
labels: ["P0", "phase-0", "foundation"]
order: "a2"
---
# F1 Return the served credential ID on every model call

**Roadmap:** F1 · **Priority:** P0 · **Needs:** nothing

## Why
Stored responses, stored chat completions, conversations and background responses live in the
provider account (the credential) that created them. To read, continue or delete them later, the
client must pin that credential with `x-diffract-credential-id`. Today the gateway never tells the
client which credential served the call, so the client cannot pin it. F5 builds on this.

## What
- Right after selection succeeds (`internal/server/request.go:204`):
  `rctx.SetHeader(reqctx.HeaderCredentialID, cred.ID)` (`SetHeader`: `internal/core/reqctx/context.go:114`).
  Every handler writes headers after this point, so one line covers JSON, SSE and later errors.
- Keep the header on errors AFTER selection (a provider 4xx/5xx). Errors before selection have no
  credential and no header.
- The ID is not a secret: a pin works only with a virtual key that has that credential.

## Done when
- [x] Tests in `internal/server/chat_test.go` and `responses_test.go` see the header on chat JSON,
      a chat stream, a Responses stream, and a provider error after selection.

Source: `reference/documentation/endpoint-roadmap-response.llm.txt` and roadmap v2 (dc2a630).