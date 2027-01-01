---
id: "single-sign-on-with-keycloak-entra-and-others-2027-01-01"
status: "backlog"
priority: "medium"
assignee: null
dueDate: null
created: "2027-01-01T18:30:47.000Z"
modified: "2027-01-01T18:30:47.000Z"
completedAt: null
labels: ["P1", "security", "console", "stage-3"]
order: "aH"
---

# Single sign-on with Keycloak Entra and others

**Plan (2027-01-01):** stage 3 (For companies), step 12 of 17

**Needs:** admin login (step 6) and teams (step 10)

## Why
Companies do not want a separate password for the gateway. They want to use their own login.

## What
- **Console:** OIDC login. One standard login covers Keycloak, Microsoft Entra, Okta and Auth0.
- **Applications:** the gateway accepts a JWT from the company login in place of a virtual key.
- A setting maps the groups of the login to our teams and roles. Entra and Keycloak send groups in different formats.

## Not in this card
MCP OAuth (it belongs to the MCP gateway), SAML, mTLS and basic auth.

## To decide
- [ ] What happens to a user with no group.
- [ ] Which budget and limits apply to a JWT with no virtual key.

## Done when
- [ ] Design approved.
- [ ] Login works with a real Keycloak and a real Entra tenant.
- [ ] A user who leaves a group loses the access at the next login.

Reference: https://agentgateway.dev/docs/standalone/latest/integrations/auth/
