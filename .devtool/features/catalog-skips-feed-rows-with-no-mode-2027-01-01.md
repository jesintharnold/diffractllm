---
id: "catalog-skips-feed-rows-with-no-mode-2027-01-01"
status: "backlog"
priority: "medium"
assignee: null
dueDate: null
created: "2027-01-01T14:39:34.041Z"
modified: "2027-01-01T14:39:34.041Z"
completedAt: null
labels: ["catalog", "pricing"]
order: "aO"
---

# Catalog skips feed rows that have no model type

## Problem
The catalog feed has 47 rows with no `mode` and no `alias_of` (feed of 2027-01-01). The gateway skips them.
The sync reports only the count (`unknown: 47`), not the names, so nobody sees which models are missing.

## The 47 rows
| Group | Rows | What they are |
| --- | --- | --- |
| `nvidia_nim/*` | 34 | Real models (chat, vision, embeddings), with no prices |
| `fireworks-ai-*` | 8 | Price bands by model size (`fireworks-ai-default`, `fireworks-ai-up-to-4b`), not models |
| `deepgram/aura`, `deepgram/aura-2` | 2 | Real text-to-speech models, priced for each character |
| `azure/claude-mythos-5` | 1 | Real model; the row has only reasoning levels, no price and no limits |
| `minimax/MiniMax-H3-Context-IR` | 1 | Real model with prices |
| `fallback_generalizations` | 1 | Feed rules, not a model |

Only `azure/claude-mythos-5` is for a provider that we support today.

## Where
`internal/catalog/pricing_source.go`: `decodeEntry` returns `errControlRow` when `mode` is empty;
`modelParser` then adds 1 to `TotalUnknown`.

## To decide
- Report the names of the skipped rows, as is done for invalid rows.
- Where a row is a real model, find its type (from the endpoint, the price fields or a small list of our own).
- `azure/claude-mythos-5`: a type alone is not enough, because the row has no price.

## Done when
- [ ] The names of all skipped rows are visible.
- [ ] Real models are in the catalog with the correct type. Price bands and feed rules stay out.
