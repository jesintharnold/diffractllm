<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="brand/svg/lockup-horizontal-on-dark.svg">
    <img src="brand/svg/lockup-horizontal-on-light.svg" alt="DiffractLLM" width="340">
  </picture>
</p>

<p align="center"><strong>Self-hosted AI gateway for routing, budgets and request tracing</strong></p>

DiffractLLM gives teams one place to manage how their applications use OpenAI and Azure OpenAI. Applications send requests through an OpenAI-compatible API using a **virtual key**. Your team controls which models that key can use, how requests are routed and how much the application can spend.

The built-in console connects each request to the credential that served it, the time it took and the cost of the model and supported provider tools.

## What you can do

| Capability | How it works |
| --- | --- |
| **Manage access** | Give each application its own virtual key. Choose the models it can use, set an expiry and rotate or revoke the key independently of your provider credentials. |
| **Route requests** | Select a provider directly or distribute traffic by weight across eligible providers. With session affinity enabled, related requests can reuse a credential and move to another after certain failures. |
| **Control spending** | Set a budget for a time window. Monitor spend or stop new requests once recorded usage reaches the limit. Requests already in progress can take spending above the limit. |
| **Understand costs** | Compare catalog prices, set custom rates and inspect the cost breakdown for a request. See token usage and charges for supported tools such as web search and code interpreter sessions. |
| **Investigate a request** | Follow the request from authentication through routing and the provider response. Inspect timing, errors, tool calls and the other requests in a recorded session. |

## A request in practice

Imagine a support assistant and an internal reporting app sharing the same provider account. You give each app a virtual key and a separate budget. When the assistant’s spending rises, you can filter requests by its key, open a costly turn and see how much came from tokens and how much came from web searches.

If the conversation slowed down, the same request view shows where time went. You can follow the session to see whether the credential changed between turns.

## What the gateway sees

DiffractLLM supports **Chat Completions** and the **Responses API**, including streaming. Available operations depend on the provider and model. For stored responses, the gateway ties the response ID to the virtual key and credential that created it. A follow-up can return to the same credential without giving another key access to that response.

The console shows tool names, call IDs and reported states when available. For a tool run by your application, a completed call can mean the model finished generating the arguments. Confirming execution requires evidence from the application or tool service.

You can choose whether to retain request and response bodies, limit their size and set how long to keep them. Captured bodies can contain customer data. The current payload view does not retain streamed response text.

## Project direction

DiffractLLM is in active development. The next goal is to make an entire agent run easier to investigate. We want teams to follow a prompt through a tool request, see what the tool returned and compare that result with what the application sent back to the model. Planned MCP support would let the gateway observe tool execution directly when calls pass through it.

The current gateway is intended for a trusted network. The console and administration API share the gateway listener and do not yet require an administrator login.
