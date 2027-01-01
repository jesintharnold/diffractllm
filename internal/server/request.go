package server

import (
	"bytes"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/bytedance/sonic"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"diffractllm/internal/catalog"
	"diffractllm/internal/core/errs"
	"diffractllm/internal/core/kinds"
	"diffractllm/internal/core/reqctx"
	"diffractllm/internal/providers"
)

func (ds *DiffractLLMServer) logRequest(rctx *reqctx.DiffractLLMContext) {
	// 4xx stays Info: bad keys and spent budgets come from clients and must not flood Warn.
	level := zapcore.InfoLevel
	if rctx.ResponseStatus >= http.StatusInternalServerError {
		level = zapcore.ErrorLevel
	}
	ce := ds.logger.Check(level, "request complete")
	if ce == nil {
		return
	}

	fields := []zap.Field{
		zap.String("event", "request"),
		zap.String("request_id", rctx.RequestID),
		zap.String("sdk", string(rctx.SDKProvider)),
		zap.String("kind", string(rctx.RequestKind)),
		zap.String("model", rctx.Modelkey.SlashKey()),
		zap.String("requested_model", rctx.RequestedModel),
		zap.Int("response_status", rctx.ResponseStatus),
		zap.Int("upstream_status", rctx.UpstreamStatus),
		zap.Duration("ttfb", rctx.TTFB),
		zap.Int("response_bytes", rctx.ResponseBytes),
		zap.Bool("completed", rctx.RequestCompleted),
		zap.Duration("hooks_pre_call", rctx.HookLog.PreCallTotal),
		zap.Duration("hooks_pre_provider", rctx.HookLog.PreProviderTotal),
		zap.Duration("hooks_post_provider", rctx.HookLog.PostProviderTotal),
		zap.Duration("hooks_post_call", rctx.HookLog.PostCallTotal),
	}

	if rctx.VirtualKeyID != "" {
		fields = append(fields,
			zap.String("virtual_key_id", rctx.VirtualKeyID),
			zap.String("client_id", rctx.ClientID),
			zap.String("budget_ref", rctx.BudgetRef))
	}
	if cred := rctx.SelectedCredential; cred != nil {
		fields = append(fields,
			zap.String("credential_id", cred.ID),
			zap.String("credential_name", cred.Name))
	}
	if a := &rctx.Affinity; a.Outcome != "" {
		fields = append(fields,
			zap.String("affinity", string(a.Outcome)),
			zap.String("session_id", a.Session),
			zap.String("affinity_source", a.Source),
			zap.String("affinity_reason", string(a.Reason)))
	}
	if rctx.StreamChunks > 0 || rctx.StreamAborted {
		fields = append(fields,
			zap.Int32("stream_chunks", rctx.StreamChunks),
			zap.String("finish_reason", string(rctx.FinishReason)),
			zap.Bool("stream_aborted", rctx.StreamAborted))
	}
	if u := rctx.Usage; u != nil {
		fields = append(fields,
			zap.Int64("input_tokens", u.InputTokens),
			zap.Int64("output_tokens", u.OutputTokens),
			zap.Int64("cached_input_tokens", u.CachedInputTokens),
			zap.Int64("reasoning_tokens", u.ReasoningTokens),
			zap.Float64("cost", rctx.Cost))
	}
	if e := rctx.Error; e != nil {
		fields = append(fields,
			zap.String("error_code", string(e.Code)),
			zap.String("error_category", string(e.ErrorCategory)),
			zap.String("error_message", e.Message))
	}

	ce.Write(fields...)
}

const (
	maxPreallocBody = 1 << 20             // trust Content-Length this far; bigger bodies grow as bytes arrive
	chunkedBodyHint = 16 << 10            // no Content-Length
	maxPooledBody   = 2 * maxPreallocBody // headroom for MinRead and size-class rounding; bigger is dropped
)

var bodyPool = sync.Pool{New: func() any { return new(bytes.Buffer) }}

// headerCredentialKey is canonical, so Header.Get does not allocate a canonical copy on every request.
var headerCredentialKey = http.CanonicalHeaderKey(reqctx.HeaderCredentialID)

func putBody(buf *bytes.Buffer) {
	if buf == nil || buf.Cap() > maxPooledBody {
		return
	}
	bodyPool.Put(buf)
}

func (ds *DiffractLLMServer) readBody(rctx *reqctx.DiffractLLMContext) (*bytes.Buffer, *errs.DiffractLLMError) {
	maxBody := int64(ds.config.MaxBodySize) << 10
	size := rctx.Request.ContentLength
	if size > maxBody {
		return nil, errs.NewPayloadTooLarge(maxBody)
	}
	switch {
	case size < 0:
		size = chunkedBodyHint
	case size > maxPreallocBody:
		size = maxPreallocBody
	}

	buf := bodyPool.Get().(*bytes.Buffer)
	buf.Reset()
	buf.Grow(int(size) + bytes.MinRead) // MinRead spare stops ReadFrom doubling at EOF
	if _, err := buf.ReadFrom(io.LimitReader(rctx.Request.Body, maxBody)); err != nil {
		putBody(buf)
		return nil, errs.NewInvalidRequestBody("reading body", err)
	}
	if int64(buf.Len()) >= maxBody {
		var probe [1]byte
		if n, _ := rctx.Request.Body.Read(probe[:]); n > 0 {
			putBody(buf)
			return nil, errs.NewPayloadTooLarge(maxBody)
		}
	}
	return buf, nil
}

func (ds *DiffractLLMServer) GenericRequestHandler(w http.ResponseWriter, r *http.Request, desc *providers.RouteDescriptor) {
	rctx := ds.CtxPool.Acquire(r.Context(), r, w)
	var body *bytes.Buffer
	defer func() {
		if !desc.RequestKind.IsMetadata() {
			ds.HookEngine.RunPostCallHooks(rctx)
		}
		ds.logRequest(rctx)
		rctx.BodyBytes = nil // never alias a buffer another request may own
		putBody(body)        // after post-call hooks: metrics copies BodyBytes there
		ds.CtxPool.Release(rctx)
	}()

	rctx.RequestID = w.Header().Get("X-Request-ID")
	rctx.SDKProvider = desc.SDK
	rctx.RequestKind = desc.RequestKind
	rctx.RequestedCredentialID = strings.TrimSpace(r.Header.Get(headerCredentialKey))
	rctx.StartedAt = time.Now()

	// Check virtual key authentication
	if authErr := ds.governance.ValidatevKeyAuth(rctx); authErr != nil {
		writeErr(rctx, desc, authErr)
		return
	}
	rctx.Mark(reqctx.StageAuth)

	switch desc.RequestKind {
	case kinds.ModelsRequest:
		ds.listSDKModels(rctx, desc)
		return
	case kinds.ModelRetrieveRequest:
		ds.retrieveSDKModel(rctx, desc)
		return
	}

	var payload any
	if desc.NewRequest != nil {
		buf, err := ds.readBody(rctx)
		if err != nil {
			writeErr(rctx, desc, err)
			return
		}
		body = buf
		rctx.BodyBytes = buf.Bytes()
		rctx.Mark(reqctx.StageReadBody)

		// Now convert the json into struct
		payload = desc.NewRequest()
		if err := sonic.Unmarshal(rctx.BodyBytes, payload); err != nil {
			writeErr(rctx, desc, errs.NewInvalidRequestBody("parsing request", err))
			return
		}
	}

	// Now convert the sdk rquest into the Internal diffract LLM rquest
	dfRequest := desc.ToDiffract(payload, rctx)
	rctx.Mark(reqctx.StageParse)
	if derr, ok := dfRequest.(*errs.DiffractLLMError); ok {
		writeErr(rctx, desc, derr)
		return
	}

	// Sealed response ids name the credential to pin, so they open before selection.
	if err := ds.openSealedIDs(rctx, dfRequest); err != nil {
		writeErr(rctx, desc, err)
		return
	}

	// Execute Pre call hooks
	if err := ds.HookEngine.RunPreCallHooks(rctx); err != nil {
		writeErr(rctx, desc, err)
		return
	}
	rctx.Mark(reqctx.StageAdmission)

	// Pick the provider and credential , pricing and provider instance + transport
	cred, err := ds.selectionEngine.Resolve(rctx)
	if err != nil {
		writeErr(rctx, desc, err)
		return
	}
	// The credential that served the call; the sealed response id carries it on later calls.
	rctx.SetHeader(reqctx.HeaderCredentialID, cred.ID)

	// A kind that runs no billed model needs no price: it is served at $0, priced or not.
	pricing := &catalog.Pricing{}
	if desc.RequestKind.IsBillable() {
		if pricing = ds.ModelCatalog.ResolvePrice(rctx.VirtualKeyID, rctx.Modelkey, catalog.EmptySelectorKey); pricing == nil {
			// Catalog setting "When a model has no price": reject (default) or serve and bill $0.
			if ds.ModelCatalog.MissingPrice() != catalog.MissingPriceChargeZero {
				writeErr(rctx, desc, catalog.NewUnpricedModel(rctx.Modelkey))
				return
			}
			model := rctx.Modelkey.SlashKey()
			if _, seen := ds.logWarnedUnpriced.LoadOrStore(model, struct{}{}); !seen {
				ds.logger.Warn("serving an unpriced model at zero cost", zap.String("model", model))
			}
			pricing = &catalog.Pricing{}
		}
	}
	rctx.Pricing = pricing

	provInstance, dErr := ds.ProviderRegistry.Get(rctx.Modelkey.Provider)
	if dErr != nil {
		writeErr(rctx, desc, dErr)
		return
	}

	// Run Pre-provider hooks here
	if err = ds.HookEngine.RunPreProviderHooks(rctx); err != nil {
		writeErr(rctx, desc, err)
		return
	}
	rctx.Mark(reqctx.StageRouting)

	defer ds.HookEngine.RunPostProviderHooks(rctx)

	// Redirect to the respective method

	switch desc.RequestKind {
	case kinds.ChatRequest:
		req := dfRequest.(*kinds.DiffractLLMChatCompletionRequest)
		ds.chatCompletion(rctx, desc, provInstance, cred, pricing, req)
	case kinds.ResponsesRequest, kinds.ResponsesRetrieveRequest, kinds.ResponsesDeleteRequest,
		kinds.ResponsesInputItemsRequest, kinds.ResponsesInputTokensRequest, kinds.ResponsesCompactRequest:
		ds.responses(rctx, desc, provInstance, cred, pricing, dfRequest)
	case kinds.EmbeddingRequest:
		ds.embeddings(rctx, desc, provInstance, cred, pricing, dfRequest.(*kinds.DiffractLLMEmbeddingRequest))
	case kinds.RerankRequest:
		ds.rerank(rctx, desc, provInstance, cred, pricing, dfRequest.(*kinds.DiffractLLMRerankRequest))
	case kinds.ModerationRequest:
		ds.moderations(rctx, desc, provInstance, cred, dfRequest.(*kinds.DiffractLLMModerationRequest))
	default:
		writeErr(rctx, desc, errs.NewInternalError("server handler", "unknown request kind", nil))
		return
	}

}
