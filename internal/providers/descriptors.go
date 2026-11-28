package providers

import (
	"diffractllm/internal/core"
	openaiprovider "diffractllm/internal/providers/openai"
	"encoding/json"
	"net/http"
)

type RouteDescriptor struct {
	SDK                core.Provider
	Method             string
	Path               string
	RequestKind        core.RequestKind
	NewRequest         func() any // nil: the route has no body (GET, DELETE)
	ToDiffract         func(req any, rctx *core.DiffractLLMContext) any
	FromDiffract       func(res any) any
	FromDiffractStream func(chunk any) (event string, payload any)
	FromDiffractError  func(err *core.DiffractLLMError) (event string, payload any)
	// FromDiffractStreamError builds the error frame inside a stream; nil uses FromDiffractError.
	FromDiffractStreamError func(err *core.DiffractLLMError) (event string, payload any)
	StreamDone              func() (event string, payload []byte)
	AddToRoute              bool
}

func (d *RouteDescriptor) StreamError(err *core.DiffractLLMError) (event string, payload any) {
	if d.FromDiffractStreamError != nil {
		return d.FromDiffractStreamError(err)
	}
	return d.FromDiffractError(err)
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
	{
		SDK:         core.ProviderOpenAI,
		Method:      http.MethodPost,
		Path:        "/v1/responses",
		RequestKind: core.ResponsesRequest,
		NewRequest:  func() any { return &core.DiffractLLMResponsesRequest{} },
		ToDiffract: func(req any, rctx *core.DiffractLLMContext) any {
			return openaiprovider.ToDMResponsesRequest(req.(*core.DiffractLLMResponsesRequest), rctx)
		},
		FromDiffract: func(res any) any { return json.RawMessage(res.(*core.DiffractLLMResponsesResponse).Raw) },
		FromDiffractStream: func(chunk any) (event string, payload any) {
			ev := chunk.(*core.DiffractLLMResponsesStreamResponse)
			return string(ev.Type), json.RawMessage(ev.Raw)
		},
		FromDiffractError: openAIError,
		FromDiffractStreamError: func(err *core.DiffractLLMError) (event string, payload any) {
			return string(core.ResponsesStreamEventError), openaiprovider.ToOpenAIResponsesStreamError(err)
		},
		AddToRoute: true,
	},
	responsesObjectRoute(http.MethodGet, "/v1/responses/:response_id", core.ResponsesRetrieveRequest),
	responsesObjectRoute(http.MethodDelete, "/v1/responses/:response_id", core.ResponsesDeleteRequest),
	responsesObjectRoute(http.MethodGet, "/v1/responses/:response_id/input_items", core.ResponsesInputItemsRequest),
	responsesModelRoute("/v1/responses/input_tokens", core.ResponsesInputTokensRequest, responsesPassthrough),
	responsesModelRoute("/v1/responses/compact", core.ResponsesCompactRequest, func(res any) any {
		return json.RawMessage(res.(*core.DiffractLLMResponsesCompactResponse).Raw)
	}),
}

func openAIError(err *core.DiffractLLMError) (event string, payload any) {
	return "", openaiprovider.ToOpenAIError(err)
}

func responsesPassthrough(res any) any {
	return json.RawMessage(res.(*core.DiffractLLMResponsesPassthrough).Raw)
}

func responsesObjectRoute(method, path string, kind core.RequestKind) RouteDescriptor {
	return RouteDescriptor{
		SDK: core.ProviderOpenAI, Method: method, Path: path, RequestKind: kind,
		ToDiffract:        func(_ any, rctx *core.DiffractLLMContext) any { return openaiprovider.ToDMResponsesObjectRequest(rctx) },
		FromDiffract:      responsesPassthrough,
		FromDiffractError: openAIError,
		AddToRoute:        true,
	}
}

func responsesModelRoute(path string, kind core.RequestKind, fromDiffract func(any) any) RouteDescriptor {
	return RouteDescriptor{
		SDK: core.ProviderOpenAI, Method: http.MethodPost, Path: path, RequestKind: kind,
		NewRequest: func() any { return &core.DiffractLLMResponsesModelRequest{} },
		ToDiffract: func(req any, rctx *core.DiffractLLMContext) any {
			return openaiprovider.ToDMResponsesModelRequest(req.(*core.DiffractLLMResponsesModelRequest), rctx)
		},
		FromDiffract:      fromDiffract,
		FromDiffractError: openAIError,
		AddToRoute:        true,
	}
}
