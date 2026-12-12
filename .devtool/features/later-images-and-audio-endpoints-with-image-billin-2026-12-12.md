---
id: "later-images-and-audio-endpoints-with-image-billin-2026-12-12"
status: "backlog"
priority: "low"
assignee: null
dueDate: null
created: "2026-12-12T18:28:01.000Z"
modified: "2026-12-12T18:28:01.000Z"
completedAt: null
labels: ["later", "phase-4", "billing"]
order: "aF"
---

# Later Images and audio endpoints with image billing

**Roadmap:** Phase 4 (later) · **Priority:** later

## Why
Images (875 catalog rows), transcription (139) and speech (99) are common; the gateway serves none.
The image route also closes billing gap B6: the catalog already has the image price grid and size
classes (`internal/catalog/pricing.go`, outputImageRate), but nothing fills the usage fields.

## What
- Two foundations first: multipart passthrough that reads `model` from a form field, and binary
  response passthrough.
- Fill `Usage.ImageSize`, `ImageQuality`, `OutputPixels` from the request and response.

Source: `reference/documentation/endpoint-roadmap-response.llm.txt` and roadmap v2 (dc2a630).
