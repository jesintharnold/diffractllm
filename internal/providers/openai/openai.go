package openaiprovider

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"diffractllm/internal/core"
	"diffractllm/internal/dataplane"
)

const responseIDParam = "{response_id}"

var openAIPaths = map[core.RequestKind]string{
	core.ChatRequest:                 "/v1/chat/completions",
	core.ResponsesRequest:            "/v1/responses",
	core.ResponsesRetrieveRequest:    "/v1/responses/" + responseIDParam,
	core.ResponsesDeleteRequest:      "/v1/responses/" + responseIDParam,
	core.ResponsesInputItemsRequest:  "/v1/responses/" + responseIDParam + "/input_items",
	core.ResponsesInputTokensRequest: "/v1/responses/input_tokens",
	core.ResponsesCompactRequest:     "/v1/responses/compact",
}

func PathFor(kind core.RequestKind) (string, bool) {
	p, ok := openAIPaths[kind]
	return p, ok
}

func ProviderHeaders(stream bool) map[string]string {
	headers := map[string]string{
		"Content-Type": "application/json",
	}
	if stream {
		headers["Accept"] = "text/event-stream"
		headers["Cache-Control"] = "no-cache"
	}
	return headers
}

type OpenAIProvider struct {
	Transport *dataplane.DiffractLLMTransport
}

func New(transport *dataplane.DiffractLLMTransport) *OpenAIProvider {
	return &OpenAIProvider{Transport: transport}
}

func (op *OpenAIProvider) ProviderName() core.Provider {
	return core.ProviderOpenAI
}

func (op *OpenAIProvider) ChatCompletion(rctx *core.DiffractLLMContext, req *core.DiffractLLMChatCompletionRequest, cred *core.Credential) (*core.DiffractLLMChatCompletionResponse, *core.DiffractLLMError) {
	cfg, derr := op.chatConfig(rctx, req, cred, false)
	if derr != nil {
		return nil, derr
	}

	return HandleChatCompletion(rctx, op.Transport, cfg)
}

func (op *OpenAIProvider) ChatCompletionStream(rctx *core.DiffractLLMContext, req *core.DiffractLLMChatCompletionRequest, cred *core.Credential) (<-chan *core.DiffractLLMChatCompletionStreamResponse, *core.DiffractLLMError) {
	cfg, derr := op.chatConfig(rctx, req, cred, true)
	if derr != nil {
		return nil, derr
	}
	return HandleChatCompletionStream(rctx, op.Transport, cfg)
}

func (op *OpenAIProvider) Responses(rctx *core.DiffractLLMContext, req *core.DiffractLLMResponsesRequest, cred *core.Credential) (*core.DiffractLLMResponsesResponse, *core.DiffractLLMError) {
	cfg, derr := op.responsesCall(rctx, cred, http.MethodPost, "", "", req.Raw, false)
	if derr != nil {
		return nil, derr
	}
	return HandleResponses(rctx, op.Transport, cfg)
}

func (op *OpenAIProvider) ResponsesStream(rctx *core.DiffractLLMContext, req *core.DiffractLLMResponsesRequest, cred *core.Credential) (<-chan *core.DiffractLLMResponsesStreamResponse, *core.DiffractLLMError) {
	cfg, derr := op.responsesCall(rctx, cred, http.MethodPost, "", "", req.Raw, true)
	if derr != nil {
		return nil, derr
	}
	return HandleResponsesStream(rctx, op.Transport, cfg)
}

func (op *OpenAIProvider) ResponsesInputTokens(rctx *core.DiffractLLMContext, req *core.DiffractLLMResponsesModelRequest, cred *core.Credential) (*core.DiffractLLMResponsesPassthrough, *core.DiffractLLMError) {
	cfg, derr := op.responsesCall(rctx, cred, http.MethodPost, "", "", req.Raw, false)
	if derr != nil {
		return nil, derr
	}
	return HandleResponsesPassthrough(rctx, op.Transport, cfg)
}

func (op *OpenAIProvider) ResponsesCompact(rctx *core.DiffractLLMContext, req *core.DiffractLLMResponsesModelRequest, cred *core.Credential) (*core.DiffractLLMResponsesCompactResponse, *core.DiffractLLMError) {
	cfg, derr := op.responsesCall(rctx, cred, http.MethodPost, "", "", req.Raw, false)
	if derr != nil {
		return nil, derr
	}
	return HandleResponsesCompact(rctx, op.Transport, cfg)
}

func (op *OpenAIProvider) ResponsesRetrieve(rctx *core.DiffractLLMContext, req *core.DiffractLLMResponsesObjectRequest, cred *core.Credential) (*core.DiffractLLMResponsesPassthrough, *core.DiffractLLMError) {
	return op.responsesObject(rctx, cred, http.MethodGet, req.ResponseID, req.RawQuery)
}

func (op *OpenAIProvider) ResponsesDelete(rctx *core.DiffractLLMContext, req *core.DiffractLLMResponsesObjectRequest, cred *core.Credential) (*core.DiffractLLMResponsesPassthrough, *core.DiffractLLMError) {
	return op.responsesObject(rctx, cred, http.MethodDelete, req.ResponseID, "")
}

func (op *OpenAIProvider) ResponsesInputItems(rctx *core.DiffractLLMContext, req *core.DiffractLLMResponsesObjectRequest, cred *core.Credential) (*core.DiffractLLMResponsesPassthrough, *core.DiffractLLMError) {
	return op.responsesObject(rctx, cred, http.MethodGet, req.ResponseID, req.RawQuery)
}

func (op *OpenAIProvider) responsesObject(rctx *core.DiffractLLMContext, cred *core.Credential, method, responseID, rawQuery string) (*core.DiffractLLMResponsesPassthrough, *core.DiffractLLMError) {
	cfg, derr := op.responsesCall(rctx, cred, method, responseID, rawQuery, nil, false)
	if derr != nil {
		return nil, derr
	}
	return HandleResponsesPassthrough(rctx, op.Transport, cfg)
}

// responsesCall builds one Responses call: the path of rctx.RequestKind, the response id, the client's query,
// and the client body with only model replaced (nil for calls with no body).
func (op *OpenAIProvider) responsesCall(rctx *core.DiffractLLMContext, cred *core.Credential, method, responseID, rawQuery string, raw []byte, stream bool) (*ResponsesCallConfig, *core.DiffractLLMError) {
	if cred == nil {
		return nil, core.NewInternalError("openai", "credential is required", nil)
	}
	target, err := op.endpoint(cred, rctx.RequestKind)
	if err != nil {
		return nil, core.NewInternalError("openai", "building url", err)
	}
	if responseID != "" {
		target = strings.Replace(target, responseIDParam, url.PathEscape(responseID), 1)
	}
	if rawQuery != "" {
		target += "?" + rawQuery
	}
	cfg := &ResponsesCallConfig{Provider: core.ProviderOpenAI, Method: method, URL: target, Headers: ProviderHeaders(stream)}
	if raw != nil {
		model := cred.CheckModelAlias(rctx.Modelkey.ModelName).ModelID
		body, derr := BuildResponsesPayload(raw, model)
		if derr != nil {
			return nil, derr
		}
		cfg.Body, rctx.UpstreamModel = body, model
	}
	if err := op.AuthInjection(cred, cfg.Headers); err != nil {
		return nil, core.NewUpstreamAuth("openai", core.SanitizeBackendURL(target), err.Error())
	}
	return cfg, nil
}

func (op *OpenAIProvider) chatConfig(rctx *core.DiffractLLMContext, req *core.DiffractLLMChatCompletionRequest, cred *core.Credential, stream bool) (*ChatCompletionConfig, *core.DiffractLLMError) {
	if req == nil {
		return nil, core.NewInvalidRequestBody("chat request is required", nil)
	}
	if cred == nil {
		return nil, core.NewInternalError("openai", "credential is required", nil)
	}

	model := cred.CheckModelAlias(rctx.Modelkey.ModelName)

	url, err := op.endpoint(cred, core.ChatRequest)
	if err != nil {
		return nil, core.NewInternalError("openai", "building url", err)
	}

	headers := ProviderHeaders(stream)
	if err := op.AuthInjection(cred, headers); err != nil {
		return nil, core.NewUpstreamAuth("openai", core.SanitizeBackendURL(url), err.Error())
	}
	rctx.UpstreamModel = model.ModelID
	return &ChatCompletionConfig{
		Provider: core.ProviderOpenAI,
		URL:      url,
		Model:    model.ModelID,
		Request:  req,
		Headers:  headers,
	}, nil
}

func (op *OpenAIProvider) endpoint(cred *core.Credential, kind core.RequestKind) (string, error) {
	if cred.Endpoint == "" {
		return "", errors.New("endpoint is required")
	}
	path, ok := PathFor(kind)
	if !ok {
		return "", fmt.Errorf("unsupported request kind %s", kind)
	}
	return strings.TrimRight(cred.Endpoint, "/") + path, nil
}

func (op *OpenAIProvider) AuthInjection(cred *core.Credential, headers map[string]string) error {
	if cred.APIKey == "" {
		return errors.New("missing api key")
	}
	headers["Authorization"] = "Bearer " + cred.APIKey
	return nil
}
