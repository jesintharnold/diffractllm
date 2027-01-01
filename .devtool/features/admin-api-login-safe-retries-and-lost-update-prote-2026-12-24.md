---
id: "admin-api-login-safe-retries-and-lost-update-prote-2026-12-24"
status: "backlog"
priority: "high"
assignee: null
dueDate: null
created: "2026-12-23T18:58:18.253Z"
modified: "2027-01-01T18:30:47.000Z"
completedAt: null
labels: ["admin-api", "security", "console", "stage-2"]
order: "aA"
---

# Admin API: login, safe retries and lost-update protection

**Plan (2027-01-01):** stage 2 (Safe to run), step 6 of 17

**First part only:** one admin login (part 1). Single sign-on, more users and roles have their own cards in stage 3.
The origin check is already in the code (`internal/server/admin.go`).

**Status:** not designed. Each part below needs a design and an approval before code.
**Related:** `reference/documentation/console-v2-plan.md`, sections 7.3 and 11.5.

## Why
- `/v1/admin/*` has no authentication. Everyone who can reach the port can create keys, read settings and delete credentials.
- A web page in an admin's browser can send a POST to the admin API, because the server does not check the origin or the content type.
- If a response is lost and the user tries again, the server can create a second credential, or rotate a key a second time. The first new secret is then lost.
- If two people change the same row, the last save wins and nobody sees it.

## How the others do it (local source code, 2026-12-24)
| | LiteLLM | Bifrost |
| --- | --- | --- |
| Console | `/ui`, login page `/ui/login` | `/` |
| Login | `UI_USERNAME` and `UI_PASSWORD`; the master key is the fallback | user name and password; `/api/session/login` and `/logout` |
| Cookie | `SameSite=Lax`, readable by scripts | `HttpOnly`, `SameSite=Lax`, `Secure` on HTTPS |
| Before login is configured | the master key is the password | a setup token is necessary; requests from other origins are refused |
| SSO | yes | not checked |

Proposed direction: the address and login page of LiteLLM, the cookie and the setup lock of Bifrost.

## Part 1: login and protection
- One middleware on the `/v1/admin` group. It accepts a session cookie (console) or a bearer token (scripts).
- Login page at `/ui/login`. Endpoints for login, logout and "who am I".
- Cookie: `HttpOnly`, `SameSite=Lax`, `Secure` on HTTPS.
- Compare passwords in constant time. Use one message for a wrong user name and a wrong password. Limit the number of attempts.
- Setup lock: with no login configured, the admin API must not be open to the network. To decide: a setup token, or localhost only.
- Origin check with `http.CrossOriginProtection` (Go 1.25). It does not depend on the login and can go first.

## Part 2: safe retries and lost updates
- `Idempotency-Key` on the POST routes. A repeat returns the first result. A result that contains a secret stays in memory only.
- `If-Match` with `updated_at` on the PUT routes. The server returns 412 if the row changed.
- Unique credential name for each provider. To decide: what to do with duplicates that exist.

## Part 3: small defects
- Provider settings: an empty body is refused (`internal/server/providers.go:76`), so overrides cannot be removed.
- `max_retries: 0` has no effect, because the transport only reads values above 0.
- Virtual key create and update always return 400 on an error. Use 404, 409 and 500 where they apply.

## Later
- Audit log. Single sign-on, more users and roles moved to their own cards (steps 10 and 12).

## To decide
- [ ] Where the first user name and password come from: environment, config file or a setup page.
- [ ] Where sessions are stored. With more than one pod, all pods must accept the same session.
- [ ] Session length.

## Done when
- [ ] Design approved for each part.
- [ ] A request to `/v1/admin/*` with no session and no token gets 401. The data plane does not change.
- [ ] A POST from another origin is refused.
- [ ] The console sends the user to `/ui/login` after a 401, and then back to the same page.
- [ ] A repeated create or rotate with the same key returns the first result.
- [ ] A save over a newer row returns 412, and the console shows it.
- [ ] The defects in part 3 are fixed.
- [ ] Tests for each point; Bruno collection and API documents updated.
