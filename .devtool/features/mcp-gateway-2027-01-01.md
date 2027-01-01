---
id: "mcp-gateway-2027-01-01"
status: "backlog"
priority: "medium"
assignee: null
dueDate: null
created: "2027-01-01T18:30:47.000Z"
modified: "2027-01-01T18:30:47.000Z"
completedAt: null
labels: ["P2", "mcp", "stage-4"]
order: "aL"
---

# MCP gateway

**Plan (2027-01-01):** stage 4 (Scale), step 16 of 17

## Why
Agents use tools through MCP servers. Companies need one address, one login and one log for all tools.
It is part of our mission, and agentgateway already has it.

## What
- One endpoint in front of many MCP servers. Tool names get the server name as a prefix.
- Permissions for each tool, by key, team and role.
- OAuth login for MCP clients.
- Each tool call is in the request log.
- No cost on the hot path of model calls when MCP is off.

## To decide
- [ ] The first transports. Streamable HTTP is the candidate.
- [ ] Local (stdio) servers run programs on the gateway machine. Decide whether we permit that.
- [ ] OpenAPI to tools: now or later.

## Done when
- [ ] Research and design approved. This is a large work and needs its own plan.

Reference: `reference/agentgateway/crates/agentgateway/src/mcp/`.
