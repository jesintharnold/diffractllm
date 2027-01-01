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

func ToDMEmbeddingRequest(req *kinds.DiffractLLMEmbeddingRequest, rctx *reqctx.DiffractLLMContext) any {
	rctx.RequestedModel = req.Model
	req.Raw = rctx.BodyBytes
	return req
}

func HandleEmbeddings(rctx *reqctx.DiffractLLMContext, transport *transportpkg.DiffractLLMTransport, cfg *ResponsesCallConfig) (*kinds.DiffractLLMEmbeddingResponse, *errs.DiffractLLMError) {
	body, derr := callResponsesUpstream(rctx, transport, cfg)
	if derr != nil {
		return nil, derr
	}
	var wire struct {
		Usage *OpenAIChatCompletionUsage `json:"usage"`
	}
	if err := sonic.Unmarshal(body, &wire); err != nil || wire.Usage == nil {
		logging.For("openai").Warn("embeddings answer has no usage; billed at $0", zap.String("request_id", rctx.RequestID), zap.Error(err))
	}
	return &kinds.DiffractLLMEmbeddingResponse{Usage: wire.Usage.ToDMChatCompletionUsage(), Raw: body}, nil
}
