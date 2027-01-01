---
id: "postgres-support-next-to-sqlite-2027-01-01"
status: "backlog"
priority: "high"
assignee: null
dueDate: null
created: "2027-01-01T18:30:47.000Z"
modified: "2027-01-01T18:30:47.000Z"
completedAt: null
labels: ["P1", "storage", "scale", "stage-3"]
order: "aE"
---

# Postgres support next to SQLite

**Plan (2027-01-01):** stage 3 (For companies), step 9 of 17

## Why
SQLite is one file on one machine. Companies want Postgres, and more than one pod needs it.
This comes before teams, because teams add many tables. Each new table then works on both databases from the start.

## What
- The admin selects the database in the config. SQLite stays the default.
- Budget writes add to the total. Today `FlushBudgetUsage` overwrites it (`internal/storage/sqlstore/budgets.go`), so a second pod loses spend.
- A budget window is a new row. There is no reset to 0.
- Versioned migrations for both databases.

## To decide
- [ ] How a customer moves from SQLite to Postgres, or whether a new start is sufficient.

## Done when
- [ ] Design approved.
- [ ] The full test suite passes on SQLite and on Postgres.
- [ ] Two processes add spend to one budget, and the total is correct.

Related: `cluster-mode-plan.md`, phase 1.
