package providers

import (
	"diffractllm/internal/core"
	openaiprovider "diffractllm/internal/providers/openai"
	"net/http"
)

type RouteDescriptor struct {
	SDK                core.Provider
	Method             string
	Path               string
	RequestKind        core.RequestKind
	NewRequest         func() any
	ToDiffract         func(req any, rctx *core.DiffractLLMContext) any
	FromDiffract       func(res any) any
	FromDiffractStream func(chunk any) (event string, payload any)
	FromDiffractError  func(err *core.DiffractLLMError) (event string, payload any)
	StreamDone         func() (event string, payload []byte)
	AddToRoute         bool
}

func ServesModelType(t core.ModelType) bool {
	if t == core.ModelTypeUnknown {
		return false
	}
	for i := range OpenAIDescriptors {
		if OpenAIDescriptors[i].AddToRoute && OpenAIDescriptors[i].RequestKind.ModelType() == t {
			return true
		}
	}
	return false
}

var OpenAIDescriptors = []RouteDescriptor{
	{
		SDK:         core.ProviderOpenAI,
		Method:      http.MethodPost,
		Path:        "/v1/chat/completions",
		RequestKind: core.ChatRequest,
		NewRequest:  func() any { return &openaiprovider.OpenAIChatCompletionRequest{} },
		ToDiffract: func(req any, rctx *core.DiffractLLMContext) any {
			return req.(*openaiprovider.OpenAIChatCompletionRequest).ToDMChatCompletionRequest(rctx)
		},
		FromDiffract: func(res any) any {
			diffres := res.(*core.DiffractLLMChatCompletionResponse)
			if len(diffres.Raw) > 0 {
				return diffres.Raw
			}
			return openaiprovider.ToOpenAIChatCompletionResponse(diffres)
		},
		FromDiffractStream: func(chunk any) (event string, payload any) {
			diffresChunk := chunk.(*core.DiffractLLMChatCompletionStreamResponse)
			if len(diffresChunk.Raw) > 0 {
				return "", diffresChunk.Raw
			}
			return "", openaiprovider.ToOpenAIChatCompletionStreamResponse(diffresChunk)
		},
		FromDiffractError: openAIError,
		StreamDone: func() (event string, payload []byte) {
			return "", []byte("[DONE]")
		},
		AddToRoute: true,
	},
	{
		SDK:               core.ProviderOpenAI,
		Method:            http.MethodGet,
		Path:              "/v1/models",
		RequestKind:       core.ModelsRequest,
		FromDiffract:      func(res any) any { return openaiprovider.ToOpenAIModelList(res.([]core.DiffractLLMModel)) },
		FromDiffractError: openAIError,
		AddToRoute:        true,
	},
	{
		SDK:               core.ProviderOpenAI,
		Method:            http.MethodGet,
		Path:              "/v1/models/*model_id",
		RequestKind:       core.ModelRetrieveRequest,
		FromDiffract:      func(res any) any { return openaiprovider.ToOpenAIModel(res.(core.DiffractLLMModel)) },
		FromDiffractError: openAIError,
		AddToRoute:        true,
	},
}

func openAIError(err *core.DiffractLLMError) (event string, payload any) {
	return "", openaiprovider.ToOpenAIError(err)
}
