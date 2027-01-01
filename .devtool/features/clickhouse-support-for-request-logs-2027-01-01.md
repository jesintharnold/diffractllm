---
id: "clickhouse-support-for-request-logs-2027-01-01"
status: "backlog"
priority: "medium"
assignee: null
dueDate: null
created: "2027-01-01T18:30:47.000Z"
modified: "2027-01-01T18:30:47.000Z"
completedAt: null
labels: ["P2", "storage", "metrics", "scale", "stage-4"]
order: "aK"
---

# ClickHouse support for request logs

**Plan (2027-01-01):** stage 4 (Scale), step 15 of 17

**Needs:** the same release as cluster mode, or later

## Why
DuckDB is a local file. With more than one pod, each pod has its own logs, and the console cannot show one total.

## What
- A second implementation of `OLAPStore` (`internal/engine/metrics/store.go`). DuckDB stays the default.
- The same migrations, queries and deletion of old rows as DuckDB.

## Done when
- [ ] Design approved.
- [ ] The same store tests pass on DuckDB and on ClickHouse.
- [ ] Two pods write, and the console shows one total.
