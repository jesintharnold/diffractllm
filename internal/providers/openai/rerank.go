package openai

import (
	"github.com/bytedance/sonic"
	"go.uber.org/zap"

	"diffractllm/internal/core/errs"
	"diffractllm/internal/core/kinds"
	"diffractllm/internal/core/reqctx"
	"diffractllm/internal/logging"
	transportpkg "diffractllm/internal/transport"
)

func ToDMRerankRequest(req *kinds.DiffractLLMRerankRequest, rctx *reqctx.DiffractLLMContext) any {
	rctx.RequestedModel = req.Model
	req.Raw = rctx.BodyBytes
	return req
}

// HandleRerank reads Cohere's billed units: v4 models bill search units, v5 models bill input tokens.
func HandleRerank(rctx *reqctx.DiffractLLMContext, transport *transportpkg.DiffractLLMTransport, cfg *ResponsesCallConfig) (*kinds.DiffractLLMRerankResponse, *errs.DiffractLLMError) {
	body, derr := callResponsesUpstream(rctx, transport, cfg)
	if derr != nil {
		return nil, derr
	}
	var wire struct {
		Meta struct {
			BilledUnits *struct {
				SearchUnits float64 `json:"search_units"`
				InputTokens float64 `json:"input_tokens"`
			} `json:"billed_units"`
		} `json:"meta"`
	}
	out := &kinds.DiffractLLMRerankResponse{Raw: body}
	if err := sonic.Unmarshal(body, &wire); err != nil || wire.Meta.BilledUnits == nil {
		logging.For("openai").Warn("rerank answer has no billed units; billed at $0", zap.String("request_id", rctx.RequestID), zap.Error(err))
		return out, nil
	}
	tokens := int64(wire.Meta.BilledUnits.InputTokens)
	out.Usage = &kinds.Usage{Queries: int64(wire.Meta.BilledUnits.SearchUnits), InputTokens: tokens, TotalTokens: tokens}
	return out, nil
}
