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

const defaultModerationModel = "omni-moderation-latest"

// moderationModel names the provider: only OpenAI serves moderations, so a key with other providers must not draw one.
func moderationModel(model string) string {
	provider, name := kinds.ParseModelString(model)
	if name == "" {
		name = defaultModerationModel
	}
	if provider == "" {
		provider = kinds.ProviderOpenAI
	}
	return string(provider) + "/" + name
}

func ToDMModerationRequest(req *kinds.DiffractLLMModerationRequest, rctx *reqctx.DiffractLLMContext) any {
	rctx.RequestedModel = moderationModel(req.Model)
	req.Raw = rctx.BodyBytes
	return req
}

func HandleModerations(rctx *reqctx.DiffractLLMContext, transport *transportpkg.DiffractLLMTransport, cfg *ResponsesCallConfig) (*kinds.DiffractLLMModerationResponse, *errs.DiffractLLMError) {
	body, derr := callResponsesUpstream(rctx, transport, cfg)
	if derr != nil {
		return nil, derr
	}
	var wire struct {
		Results []struct {
			Flagged bool `json:"flagged"`
		} `json:"results"`
	}
	err := sonic.Unmarshal(body, &wire)
	flagged := make([]bool, len(wire.Results))
	for i := range wire.Results {
		flagged[i] = wire.Results[i].Flagged
	}
	logging.For("openai").Info("moderation", zap.String("request_id", rctx.RequestID), zap.Bools("flagged", flagged), zap.Error(err))
	return &kinds.DiffractLLMModerationResponse{Raw: body}, nil
}
