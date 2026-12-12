package server

import (
	"net/http"

	"go.uber.org/zap"

	"diffractllm/internal/catalog"
	"diffractllm/internal/core/errs"
	"diffractllm/internal/core/kinds"
	"diffractllm/internal/core/reqctx"
	"diffractllm/internal/credential"
	"diffractllm/internal/providers"
)

const responsesEndpoint = "/v1/responses"

// responses serves every Responses endpoint as a passthrough: the client gets the provider's bytes, and usage and
// tool calls are read on the way for billing and audit. A provider without the Responses interfaces gets a 400 (D7);
// the chat fallback for those providers plugs in here later.
func (ds *DiffractLLMServer) responses(
	rctx *reqctx.DiffractLLMContext, desc *providers.RouteDescriptor,
	providerInstance providers.Provider, cred *credential.Credential,
	pricing *catalog.Pricing, dfRequest any) {

	rp, served := providerInstance.(providers.ResponsesProvider)
	lp, stored := providerInstance.(providers.ResponsesLifecycleProvider)
	_, isObject := dfRequest.(*kinds.DiffractLLMResponsesObjectRequest)
	if (isObject && !stored) || (!isObject && !served) {
		writeErr(rctx, desc, providers.NewUnsupportedEndpoint(rctx.RequestKind, providerInstance.ProviderName()))
		return
	}
	// A model the feed lists as chat-only (Azure's Fireworks-hosted FW-* models, the audio models) is refused
	// before any upstream call. The chat bridge (deferred-work P0) will serve it instead.
	if !isObject && !ds.ModelCatalog.SupportsEndpoint(rctx.Modelkey, responsesEndpoint) {
		writeErr(rctx, desc, catalog.NewEndpointNotSupported(rctx.Modelkey, responsesEndpoint))
		return
	}

	var res any
	var err *errs.DiffractLLMError
	switch req := dfRequest.(type) {
	case *kinds.DiffractLLMResponsesObjectRequest:
		switch rctx.RequestKind {
		case kinds.ResponsesDeleteRequest:
			res, err = lp.ResponsesDelete(rctx, req, cred)
		case kinds.ResponsesInputItemsRequest:
			res, err = lp.ResponsesInputItems(rctx, req, cred)
		default:
			res, err = lp.ResponsesRetrieve(rctx, req, cred)
		}

	case *kinds.DiffractLLMResponsesModelRequest:
		if rctx.RequestKind == kinds.ResponsesInputTokensRequest {
			res, err = rp.ResponsesInputTokens(rctx, req, cred)
			break
		}
		compacted, cerr := rp.ResponsesCompact(rctx, req, cred)
		if cerr == nil {
			rctx.Usage = compacted.Usage // compacted output is history: no tool calls
		}
		res, err = compacted, cerr

	case *kinds.DiffractLLMResponsesRequest:
		if !req.IsStreaming() {
			created, cerr := rp.Responses(rctx, req, cred)
			if cerr == nil {
				rctx.ToolInvocations = kinds.ToolInvocationsFromItems(created.ID, created.Output)
				rctx.Usage = created.Usage
				rctx.Usage.AddToolUsage(created.ToolUsage, rctx.ToolInvocations, req.Tools)
			}
			res, err = created, cerr
			break
		}

		if _, ok := rctx.Writer.(http.Flusher); !ok {
			writeErr(rctx, desc, errs.NewInternalError("server-handler", "client does not support streaming", nil))
			return
		}
		events, serr := rp.ResponsesStream(rctx, req, cred)
		if serr != nil {
			writeErr(rctx, desc, serr)
			return
		}

		rctx.SetHeader("Content-Type", "text/event-stream")
		rctx.SetHeader("Cache-Control", "no-cache")
		rctx.SetHeader("Connection", "keep-alive")
		rctx.SetHeader("X-Accel-Buffering", "no")
		rctx.Writer.WriteHeader(http.StatusOK)
		rctx.ResponseStatus = http.StatusOK
		rctx.Flush()

		ctx := rctx.Context()
		responseID := ""
		for ev := range events {
			if ctx.Err() != nil {
				break
			}
			if ev == nil {
				continue
			}
			if r := ev.Response; r != nil {
				if r.ID != "" {
					responseID = r.ID
				}
				if r.Usage != nil {
					rctx.Usage = r.Usage
				}
			}
			if inv, ok := kinds.ToolInvocationFromItem(responseID, ev.Item); ok {
				rctx.RecordToolInvocation(inv) // output_item.added, then .done for the same call
			}

			var werr error
			if len(ev.Raw) > 0 {
				if rctx.StreamChunks == 0 {
					rctx.Mark(reqctx.StageFirstToken)
				}
				rctx.StreamChunks++
				event, payload := desc.FromDiffractStream(ev)
				werr = writeSSE(rctx, event, payload)
			} else if ev.Error != nil {
				event, payload := desc.StreamError(ev.Error)
				werr = writeSSE(rctx, event, payload)
			}
			if werr != nil {
				ds.logger.Debug("sse write failed", zap.Error(werr), zap.Int32("chunks", rctx.StreamChunks))
				break
			}

			if ev.Error == nil && !ev.Type.IsTerminal() {
				continue
			}
			// A terminal or error event ends the stream; usage comes only with the terminal event.
			if ev.Type.IsTerminal() && ev.Response != nil {
				rctx.StreamFinishReason = kinds.FinishReason(ev.Response.Status)
				rctx.Usage.AddToolUsage(ev.Response.ToolUsage, rctx.ToolInvocations, req.Tools)
			}
			if ev.Error != nil {
				rctx.Error = ev.Error
				rctx.ResponseStatus = ev.Error.StatusCode
			} else {
				rctx.RequestCompleted = true
			}
			awaitResponsesStreamEnd(events)
			ds.price(rctx, pricing)
			return
		}

		// The client left, or a write to it failed: the pump stops once it sees the cancelled context.
		rctx.StreamAborted = true
		rctx.ResponseStatus = statusClientClosed
		awaitResponsesStreamEnd(events)
		ds.price(rctx, pricing)
		return
	}

	if err != nil {
		writeErr(rctx, desc, err)
		return
	}
	ds.price(rctx, pricing) // no usage (retrieve, delete, input_items, input_tokens): no cost
	rctx.ResponseStatus = http.StatusOK
	writeJSON(rctx, http.StatusOK, desc.FromDiffract(res))
	rctx.RequestCompleted = true
}

func awaitResponsesStreamEnd(ch <-chan *kinds.DiffractLLMResponsesStreamResponse) {
	for range ch {
	}
}
