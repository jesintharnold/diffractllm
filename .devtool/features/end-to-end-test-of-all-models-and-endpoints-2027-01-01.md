---
id: "end-to-end-test-of-all-models-and-endpoints-2027-01-01"
status: "backlog"
priority: "high"
assignee: null
dueDate: null
created: "2027-01-01T18:30:47.000Z"
modified: "2027-01-01T18:30:47.000Z"
completedAt: null
labels: ["P1", "testing", "stage-1"]
order: "a7"
---

# End-to-end test of all models and endpoints

**Plan (2027-01-01):** stage 1 (Models and endpoints), step 5 of 17

**Needs:** steps 1 to 4. Run it again after each later stage.

## Why
Most tests use mock servers. A mock does not show what the real provider accepts or sends.

## What
- One table: each endpoint against OpenAI, Azure and a custom server.
- Endpoints: chat, Responses, embeddings, moderations, rerank and OCR. Use JSON and streams where the endpoint has both.
- For each cell, check the answer, the tokens, the cost, the request log and the error for a wrong model.
- A Bruno request for each cell.

## Live checks that are open now
- [ ] OpenAI moderations.
- [ ] Azure rerank.

## Done when
- [ ] Each cell is "works" or "not supported", with the date of the check.
- [ ] Each failure has a fix or its own card.
