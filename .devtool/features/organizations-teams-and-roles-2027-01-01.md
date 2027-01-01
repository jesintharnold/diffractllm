---
id: "organizations-teams-and-roles-2027-01-01"
status: "backlog"
priority: "high"
assignee: null
dueDate: null
created: "2027-01-01T18:30:47.000Z"
modified: "2027-01-01T18:30:47.000Z"
completedAt: null
labels: ["P1", "tenancy", "security", "stage-3"]
order: "aF"
---

# Organizations teams and roles

**Plan (2027-01-01):** stage 3 (For companies), step 10 of 17

**Needs:** admin login (step 6) and Postgres support (step 9)

## Why
One company has many teams. Each team must see and manage only its own keys, budgets and logs.
Limits and single sign-on need teams, so teams come first.

## What
- An organization has teams. A team has users and virtual keys.
- Simple roles, for example organization admin, team admin and viewer.
- Each admin API call and each log query checks the organization and the team.
- Existing keys and budgets move to a default organization and team.

## To decide
- [ ] Do we need more than one organization in one installation, or only teams?
- [ ] Are providers and credentials shared by all teams, or can a team have its own?

## Done when
- [ ] Design approved.
- [ ] A test for each admin route proves that team A cannot read or change the data of team B.

Reference: customers and teams in Bifrost (`reference/bifrost/framework/configstore/tables/team.go`).
