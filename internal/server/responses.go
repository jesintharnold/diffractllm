package server

import (
	"errors"
	"net/http"

	"github.com/bytedance/sonic"
	"github.com/bytedance/sonic/ast"
	"go.uber.org/zap"

	"diffractllm/internal/catalog"
	"diffractllm/internal/core/errs"
	"diffractllm/internal/core/kinds"
	"diffractllm/internal/core/reqctx"
	"diffractllm/internal/credential"
	"diffractllm/internal/governance/sealedid"
	"diffractllm/internal/providers"
)

const (
	responsesEndpoint = "/v1/responses"
	pinRequired       = "conversation and encrypted input items need this header, set to the id of the credential that created them"
)

// responseIDPolicy is read once at start, as the other governance settings are.
type responseIDPolicy struct {
	sealer         *sealedid.Sealer
	allowUnmanaged bool // serve ids the gateway did not issue, with the pin header
}

type sealedObject struct{ family, name string }

var responseObject = sealedObject{sealedid.Response, "Response"}

// sealedPathParams are the path parameters that carry a sealed id.
var sealedPathParams = map[string]sealedObject{"response_id": responseObject}

// openSealedIDs runs after parsing and before selection: it opens the sealed ids the request names, checks
// that the caller created them, and pins their credential. Stored state still unpinned after that needs the header.
func (ds *DiffractLLMServer) openSealedIDs(rctx *reqctx.DiffractLLMContext, dfRequest any) *errs.DiffractLLMError {
	var refs *kinds.ResponsesStateRefs
	var raw []byte
	switch req := dfRequest.(type) {
	case *kinds.DiffractLLMObjectRequest:
		for param, id := range req.PathParams {
			object, sealed := sealedPathParams[param]
			if !sealed {
				continue
			}
			upstream, err := ds.openSealedID(rctx, object, param, id)
			if err != nil {
				return err
			}
			req.UpstreamPathParams[param] = upstream
		}
		return nil
	case *kinds.DiffractLLMResponsesRequest:
		refs, raw = &req.ResponsesStateRefs, req.Raw
	case *kinds.DiffractLLMResponsesModelRequest:
		refs, raw = &req.ResponsesStateRefs, req.Raw
	default:
		return nil
	}
	if prev := refs.PreviousResponseID; prev != nil && *prev != "" {
		id, err := ds.openSealedID(rctx, responseObject, "previous_response_id", *prev)
		if err != nil {
			return err
		}
		if id != *prev {
			refs.UpstreamPreviousResponseID = id
		}
	}
	if rctx.RequestedCredentialID == "" && refs.HasStoredState(raw) {
		return errs.NewInvalidParameter(reqctx.HeaderCredentialID, pinRequired)
	}
	return nil
}

// openSealedID returns the provider's id. Another key's object and a damaged id get the same 404, so the
// caller learns nothing about objects it did not create.
func (ds *DiffractLLMServer) openSealedID(rctx *reqctx.DiffractLLMContext, object sealedObject, param, id string) (string, *errs.DiffractLLMError) {
	ref, err := ds.responseIDs.sealer.Open(object.family, id)
	switch {
	case errors.Is(err, sealedid.ErrNotSealed):
		if ds.responseIDs.allowUnmanaged {
			return id, nil
		}
		return "", errs.NewUnmanagedObjectID(param, id)
	case err != nil, ref.VirtualKeyID != rctx.VirtualKeyID:
		return "", errs.NewObjectNotFound(object.name, id)
	}
	if pin := rctx.RequestedCredentialID; pin != "" && pin != ref.CredentialID {
		return "", errs.NewInvalidParameter(reqctx.HeaderCredentialID, "the id names another credential; leave this header out")
	}
	rctx.RequestedCredentialID = ref.CredentialID
	return ref.ObjectID, nil
}

func (ds *DiffractLLMServer) sealResponseID(rctx *reqctx.DiffractLLMContext, cred *credential.Credential, providerID string) string {
	if providerID == "" {
		return ""
	}
	return ds.responseIDs.sealer.Seal(sealedid.Response, sealedid.Ref{ObjectID: providerID, CredentialID: cred.ID, VirtualKeyID: rctx.VirtualKeyID})
}

// setResponseIDs writes the client's ids into a provider answer by name, as BuildResponsesPayload does for
// requests: id and previous_response_id at the top, or under at ("response" in a stream event). An empty id
// leaves its field as it is.
func setResponseIDs(raw []byte, at, id, previousID string) []byte {
	if id == "" && previousID == "" {
		return raw
	}
	root, err := sonic.Get(raw)
	if err != nil {
		return raw
	}
	obj := &root
	if at != "" {
		if obj = root.Get(at); !obj.Exists() {
			return raw
		}
	}
	if id != "" {
		_, _ = obj.Set("id", ast.NewString(id))
	}
	if previousID != "" && obj.Get("previous_response_id").Exists() {
		_, _ = obj.Set("previous_response_id", ast.NewString(previousID))
	}
	out, err := root.MarshalJSON()
	if err != nil {
		return raw
	}
	return out
}

// responses serves every Responses endpoint as a passthrough: the client gets the provider's bytes, and usage and
// tool calls are read on the way for billing and audit. A provider without the Responses interfaces gets a 400 (D7);
// the chat fallback for those providers plugs in here later.
func (ds *DiffractLLMServer) responses(
	rctx *reqctx.DiffractLLMContext, desc *providers.RouteDescriptor,
	providerInstance providers.Provider, cred *credential.Credential,
	pricing *catalog.Pricing, dfRequest any) {

	rp, served := providerInstance.(providers.ResponsesProvider)
	lp, stored := providerInstance.(providers.ResponsesLifecycleProvider)
	_, isObject := dfRequest.(*kinds.DiffractLLMObjectRequest)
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
	case *kinds.DiffractLLMObjectRequest:
		var pass *kinds.DiffractLLMResponsesPassthrough
		switch rctx.RequestKind {
		case kinds.ResponsesDeleteRequest:
			pass, err = lp.ResponsesDelete(rctx, req, cred)
		case kinds.ResponsesInputItemsRequest:
			pass, err = lp.ResponsesInputItems(rctx, req, cred)
		default:
			pass, err = lp.ResponsesRetrieve(rctx, req, cred)
		}
		// The answer names the id the client sent; a retrieved response's previous id is sealed fresh.
		// input_items lists item ids only. An unmanaged id keeps the provider's ids.
		id := req.PathParams["response_id"]
		if err == nil && req.UpstreamPathParams["response_id"] != id && rctx.RequestKind != kinds.ResponsesInputItemsRequest {
			previousID := ""
			if rctx.RequestKind == kinds.ResponsesRetrieveRequest {
				if prev, perr := sonic.Get(pass.Raw, "previous_response_id"); perr == nil {
					p, _ := prev.String()
					previousID = ds.sealResponseID(rctx, cred, p)
				}
			}
			pass.Raw = setResponseIDs(pass.Raw, "", id, previousID)
		}
		res = pass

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
		// A created response gets a sealed id and names the previous id as the client sent it.
		previousID := ""
		if req.PreviousResponseID != nil {
			previousID = *req.PreviousResponseID
		}
		if !req.IsStreaming() {
			created, cerr := rp.Responses(rctx, req, cred)
			if cerr == nil {
				rctx.ToolInvocations = kinds.ToolInvocationsFromItems(created.ID, created.Output)
				rctx.Usage = created.Usage
				rctx.FinishReason = kinds.FinishReason(created.Status)
				rctx.Usage.AddToolUsage(created.ToolUsage, rctx.ToolInvocations, req.Tools)
				created.Raw = setResponseIDs(created.Raw, "", ds.sealResponseID(rctx, cred, created.ID), previousID)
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
		responseID, sealedID := "", ""
		for ev := range events {
			if ctx.Err() != nil {
				break
			}
			if ev == nil {
				continue
			}
			if r := ev.Response; r != nil {
				if r.ID != "" {
					if responseID == "" {
						sealedID = ds.sealResponseID(rctx, cred, r.ID)
					}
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
				if ev.Type.CarriesResponse() {
					ev.Raw = setResponseIDs(ev.Raw, "response", sealedID, previousID)
				}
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
			// A terminal or error event ends the stream; usage and the whole answer come only with the terminal event.
			if ev.Type.IsTerminal() && ds.metrics.KeepsAnswers() {
				if whole, rerr := sonic.Get(ev.Raw, "response"); rerr == nil {
					rctx.ResponseBody, _ = whole.MarshalJSON()
				}
			}
			if ev.Type.IsTerminal() && ev.Response != nil {
				rctx.FinishReason = kinds.FinishReason(ev.Response.Status)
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
