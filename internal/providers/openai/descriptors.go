package openai

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"

	"diffractllm/internal/core/errs"
	"diffractllm/internal/core/kinds"
	"diffractllm/internal/core/reqctx"
	"diffractllm/internal/providers"
)

func ServesModelType(t kinds.ModelType) bool {
	if t == kinds.ModelTypeUnknown {
		return false
	}
	for i := range OpenAIDescriptors {
		if OpenAIDescriptors[i].AddToRoute && OpenAIDescriptors[i].RequestKind.ModelType() == t {
			return true
		}
	}
	return false
}

var OpenAIDescriptors = []providers.RouteDescriptor{
	{
		SDK:         kinds.ProviderOpenAI,
		Method:      http.MethodPost,
		Path:        "/v1/chat/completions",
		RequestKind: kinds.ChatRequest,
		NewRequest:  func() any { return &OpenAIChatCompletionRequest{} },
		ToDiffract: func(req any, rctx *reqctx.DiffractLLMContext) any {
			return req.(*OpenAIChatCompletionRequest).ToDMChatCompletionRequest(rctx)
		},
		FromDiffract: func(res any) any {
			diffres := res.(*kinds.DiffractLLMChatCompletionResponse)
			if len(diffres.Raw) > 0 {
				return diffres.Raw
			}
			return ToOpenAIChatCompletionResponse(diffres)
		},
		FromDiffractStream: func(chunk any) (event string, payload any) {
			diffresChunk := chunk.(*kinds.DiffractLLMChatCompletionStreamResponse)
			if len(diffresChunk.Raw) > 0 {
				return "", diffresChunk.Raw
			}
			return "", ToOpenAIChatCompletionStreamResponse(diffresChunk)
		},
		FromDiffractError: openAIError,
		StreamDone: func() (event string, payload []byte) {
			return "", []byte("[DONE]")
		},
		AddToRoute: true,
	},
	{
		SDK:               kinds.ProviderOpenAI,
		Method:            http.MethodGet,
		Path:              "/v1/models",
		RequestKind:       kinds.ModelsRequest,
		FromDiffract:      func(res any) any { return ToOpenAIModelList(res.([]kinds.DiffractLLMModel)) },
		FromDiffractError: openAIError,
		AddToRoute:        true,
	},
	{
		SDK:               kinds.ProviderOpenAI,
		Method:            http.MethodGet,
		Path:              "/v1/models/*model_id",
		RequestKind:       kinds.ModelRetrieveRequest,
		FromDiffract:      func(res any) any { return ToOpenAIModel(res.(kinds.DiffractLLMModel)) },
		FromDiffractError: openAIError,
		AddToRoute:        true,
	},
	{
		SDK:         kinds.ProviderOpenAI,
		Method:      http.MethodPost,
		Path:        "/v1/responses",
		RequestKind: kinds.ResponsesRequest,
		NewRequest:  func() any { return &kinds.DiffractLLMResponsesRequest{} },
		ToDiffract: func(req any, rctx *reqctx.DiffractLLMContext) any {
			return ToDMResponsesRequest(req.(*kinds.DiffractLLMResponsesRequest), rctx)
		},
		FromDiffract: func(res any) any { return json.RawMessage(res.(*kinds.DiffractLLMResponsesResponse).Raw) },
		FromDiffractStream: func(chunk any) (event string, payload any) {
			ev := chunk.(*kinds.DiffractLLMResponsesStreamResponse)
			return string(ev.Type), json.RawMessage(ev.Raw)
		},
		FromDiffractError: openAIError,
		FromDiffractStreamError: func(err *errs.DiffractLLMError) (event string, payload any) {
			return string(kinds.ResponsesStreamEventError), ToOpenAIResponsesStreamError(err)
		},
		AddToRoute: true,
	},
	{
		SDK:         kinds.ProviderOpenAI,
		Method:      http.MethodPost,
		Path:        "/v1/embeddings",
		RequestKind: kinds.EmbeddingRequest,
		NewRequest:  func() any { return &kinds.DiffractLLMEmbeddingRequest{} },
		ToDiffract: func(req any, rctx *reqctx.DiffractLLMContext) any {
			return ToDMEmbeddingRequest(req.(*kinds.DiffractLLMEmbeddingRequest), rctx)
		},
		FromDiffract:      func(res any) any { return res.(*kinds.DiffractLLMEmbeddingResponse).Raw },
		FromDiffractError: openAIError,
		AddToRoute:        true,
	},
	{
		SDK:         kinds.ProviderOpenAI,
		Method:      http.MethodPost,
		Path:        "/v1/moderations",
		RequestKind: kinds.ModerationRequest,
		NewRequest:  func() any { return &kinds.DiffractLLMModerationRequest{} },
		ToDiffract: func(req any, rctx *reqctx.DiffractLLMContext) any {
			return ToDMModerationRequest(req.(*kinds.DiffractLLMModerationRequest), rctx)
		},
		FromDiffract:      func(res any) any { return res.(*kinds.DiffractLLMModerationResponse).Raw },
		FromDiffractError: openAIError,
		AddToRoute:        true,
	},
	{
		SDK:         kinds.ProviderOpenAI,
		Method:      http.MethodPost,
		Path:        "/v1/rerank",
		RequestKind: kinds.RerankRequest,
		NewRequest:  func() any { return &kinds.DiffractLLMRerankRequest{} },
		ToDiffract: func(req any, rctx *reqctx.DiffractLLMContext) any {
			return ToDMRerankRequest(req.(*kinds.DiffractLLMRerankRequest), rctx)
		},
		FromDiffract:      func(res any) any { return res.(*kinds.DiffractLLMRerankResponse).Raw },
		FromDiffractError: openAIError,
		AddToRoute:        true,
	},
	objectRoute(http.MethodGet, "/v1/responses/:response_id", kinds.ResponsesRetrieveRequest),
	objectRoute(http.MethodDelete, "/v1/responses/:response_id", kinds.ResponsesDeleteRequest),
	objectRoute(http.MethodGet, "/v1/responses/:response_id/input_items", kinds.ResponsesInputItemsRequest),
	responsesModelRoute("/v1/responses/input_tokens", kinds.ResponsesInputTokensRequest, responsesPassthrough),
	responsesModelRoute("/v1/responses/compact", kinds.ResponsesCompactRequest, func(res any) any {
		return json.RawMessage(res.(*kinds.DiffractLLMResponsesCompactResponse).Raw)
	}),
}

func openAIError(err *errs.DiffractLLMError) (event string, payload any) {
	return "", ToOpenAIError(err)
}

func responsesPassthrough(res any) any {
	return json.RawMessage(res.(*kinds.DiffractLLMResponsesPassthrough).Raw)
}

func objectRoute(method, path string, kind kinds.RequestKind) providers.RouteDescriptor {
	names := pathParamNames(path)
	return providers.RouteDescriptor{
		SDK: kinds.ProviderOpenAI, Method: method, Path: path, RequestKind: kind,
		ToDiffract:        func(_ any, rctx *reqctx.DiffractLLMContext) any { return ToDMObjectRequest(rctx, names) },
		FromDiffract:      responsesPassthrough,
		FromDiffractError: openAIError,
		AddToRoute:        true,
	}
}

func responsesModelRoute(path string, kind kinds.RequestKind, fromDiffract func(any) any) providers.RouteDescriptor {
	return providers.RouteDescriptor{
		SDK: kinds.ProviderOpenAI, Method: http.MethodPost, Path: path, RequestKind: kind,
		NewRequest: func() any { return &kinds.DiffractLLMResponsesModelRequest{} },
		ToDiffract: func(req any, rctx *reqctx.DiffractLLMContext) any {
			return ToDMResponsesModelRequest(req.(*kinds.DiffractLLMResponsesModelRequest), rctx)
		},
		FromDiffract:      fromDiffract,
		FromDiffractError: openAIError,
		AddToRoute:        true,
	}
}

func pathParamNames(path string) []string {
	var names []string
	for _, segment := range strings.Split(path, "/") {
		if name, ok := strings.CutPrefix(segment, ":"); ok {
			names = append(names, name)
		}
	}
	return names
}

// ToDMObjectRequest reads the named path parameters and the query. The sealed ids open later, in the server.
func ToDMObjectRequest(rctx *reqctx.DiffractLLMContext, names []string) any {
	query, err := url.ParseQuery(rctx.Request.URL.RawQuery)
	if err != nil {
		return errs.NewInvalidParameter("query", "the query string is not valid")
	}
	if query.Get("stream") == "true" {
		return errs.NewInvalidParameter("stream", "streaming a stored response is not supported yet")
	}
	params := make(map[string]string, len(names))
	upstream := make(map[string]string, len(names))
	for _, name := range names {
		value := rctx.Request.PathValue(name)
		params[name], upstream[name] = value, value
	}
	return &kinds.DiffractLLMObjectRequest{PathParams: params, UpstreamPathParams: upstream, RawQuery: rctx.Request.URL.RawQuery}
}
