---
id: "observability-metrics-and-traces-for-outside-tools-2027-01-01"
status: "backlog"
priority: "medium"
assignee: null
dueDate: null
created: "2027-01-01T18:30:47.000Z"
modified: "2027-01-01T18:30:47.000Z"
completedAt: null
labels: ["P1", "observability", "stage-2"]
order: "aC"
---

# Observability metrics and traces for outside tools

**Plan (2027-01-01):** stage 2 (Safe to run), step 8 of 17

**Related:** F6 (why an upstream call failed)

## Why
Companies already use Grafana, Datadog or similar tools. Today the gateway data is visible only in our console.

## What
- A Prometheus endpoint: requests, errors, latency, time to first token, tokens, cost and dropped log events.
- OpenTelemetry traces with the standard `gen_ai` names, sent over OTLP.
- Both are off by default. When they are off, they add no work to a request.
- Prompts and answers are not in the traces, unless the admin permits it.

## To decide
- [ ] The labels. A label for each virtual key can make too many series.
- [ ] The address and the protection of the metrics endpoint.
- [ ] The new dependencies. They need an approval.

## Done when
- [ ] Design approved.
- [ ] Prometheus reads the metrics, and a trace shows in an OpenTelemetry tool.
- [ ] A benchmark shows no cost on the hot path when both are off.
