---
id: "ocr-endpoint-2027-01-01"
status: "backlog"
priority: "medium"
assignee: null
dueDate: null
created: "2027-01-01T18:30:47.000Z"
modified: "2027-01-01T18:30:47.000Z"
completedAt: null
labels: ["P1", "custom-provider", "billing", "stage-1"]
order: "a6"
---

# OCR endpoint

**Plan (2027-01-01):** stage 1 (Models and endpoints), step 4 of 17

**Needs:** the custom provider (1.3-pre)

## Why
Customers send documents and images and need the text. OCR models have their own endpoint. Chat does not replace it.

## What
- `POST /openai/v1/ocr`, with its own handler, types, route and files.
- The custom provider serves it, with one more tick box in the form. OpenAI and Azure answer "not supported".
- Billing for each page. The catalog code already has the OCR page and credit prices (`internal/catalog/cost.go`).
- Check the request and the response against the provider source before the design.

## Done when
- [ ] Design approved.
- [ ] An OCR call works, and the log shows the pages and the cost.
