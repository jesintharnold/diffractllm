---
id: "full-mode-stores-embedding-vectors-2026-12-28"
status: "backlog"
priority: "medium"
assignee: null
dueDate: null
created: "2026-12-27T18:49:35.911Z"
modified: "2026-12-27T18:49:35.912Z"
completedAt: null
labels: ["bug", "metrics", "storage", "embeddings"]
order: "aN"
---

# Bug: full payload mode stores embedding vectors

## Problem
With `payload_mode: full`, the gateway stores the returned vectors of each `/openai/v1/embeddings` call.
The numbers have no use on the request page. A few large vectors reach `payload_max_kb` (256 KB).

Over the limit, the body is not valid JSON any more: `clip` shortens long strings only, and a vector is an
array of numbers. The page then shows it as cut raw text.

The default mode, `errors_only`, does not store them.

## Where
`internal/engine/metrics/payload.go` (`capturePayload`, `clip`)

## Solution
Open. The first idea, to skip the response body of embeddings, was not accepted (2026-12-28).

## Done when
- [ ] A solution is agreed.
- [ ] A large embeddings answer in `full` mode does not fill the metrics database with vectors.
- [ ] The request body and the errors of an embeddings call are still kept.
