package openai

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"diffractllm/internal/core/errs"
	"diffractllm/internal/core/kinds"
	"diffractllm/internal/core/reqctx"
	"diffractllm/internal/credential"
	"diffractllm/internal/providers"
	"diffractllm/internal/transport"
)

var (
	_ providers.ResponsesProvider          = (*OpenAIProvider)(nil)
	_ providers.ResponsesLifecycleProvider = (*OpenAIProvider)(nil)
)

const responseIDParam = "{response_id}"

var openAIPaths = map[kinds.RequestKind]string{
	kinds.ChatRequest:                 "/v1/chat/completions",
	kinds.ResponsesRequest:            "/v1/responses",
	kinds.ResponsesRetrieveRequest:    "/v1/responses/" + responseIDParam,
	kinds.ResponsesDeleteRequest:      "/v1/responses/" + responseIDParam,
	kinds.ResponsesInputItemsRequest:  "/v1/responses/" + responseIDParam + "/input_items",
	kinds.ResponsesInputTokensRequest: "/v1/responses/input_tokens",
	kinds.ResponsesCompactRequest:     "/v1/responses/compact",
}

func PathFor(kind kinds.RequestKind) (string, bool) {
	p, ok := openAIPaths[kind]
	return p, ok
}

// ResponsesURL is base plus the Responses path of kind, with the response id and the client's query filled in.
// OpenAI passes its endpoint; Azure passes {endpoint}/openai, so both send the same /v1/responses paths.
func ResponsesURL(base string, kind kinds.RequestKind, responseID, rawQuery string) (string, error) {
	if base == "" {
		return "", errors.New("endpoint is required")
	}
	path, ok := PathFor(kind)
	if !ok {
		return "", fmt.Errorf("unsupported request kind %s", kind)
	}
	if responseID != "" {
		path = strings.Replace(path, responseIDParam, url.PathEscape(responseID), 1)
	}
	if rawQuery != "" {
		path += "?" + rawQuery
	}
	return strings.TrimRight(base, "/") + path, nil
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
	Transport *transport.DiffractLLMTransport
}

func New(transport *transport.DiffractLLMTransport) *OpenAIProvider {
	return &OpenAIProvider{Transport: transport}
}

func (op *OpenAIProvider) ProviderName() kinds.Provider {
	return kinds.ProviderOpenAI
}

func (op *OpenAIProvider) ChatCompletion(rctx *reqctx.DiffractLLMContext, req *kinds.DiffractLLMChatCompletionRequest, cred *credential.Credential) (*kinds.DiffractLLMChatCompletionResponse, *errs.DiffractLLMError) {
	cfg, derr := op.chatConfig(rctx, req, cred, false)
	if derr != nil {
		return nil, derr
	}

	return HandleChatCompletion(rctx, op.Transport, cfg)
}

func (op *OpenAIProvider) ChatCompletionStream(rctx *reqctx.DiffractLLMContext, req *kinds.DiffractLLMChatCompletionRequest, cred *credential.Credential) (<-chan *kinds.DiffractLLMChatCompletionStreamResponse, *errs.DiffractLLMError) {
	cfg, derr := op.chatConfig(rctx, req, cred, true)
	if derr != nil {
		return nil, derr
	}
	return HandleChatCompletionStream(rctx, op.Transport, cfg)
}

func (op *OpenAIProvider) Responses(rctx *reqctx.DiffractLLMContext, req *kinds.DiffractLLMResponsesRequest, cred *credential.Credential) (*kinds.DiffractLLMResponsesResponse, *errs.DiffractLLMError) {
	cfg, derr := op.responsesCall(rctx, cred, http.MethodPost, "", "", req.Raw, req.UpstreamPreviousResponseID, false)
	if derr != nil {
		return nil, derr
	}
	return HandleResponses(rctx, op.Transport, cfg)
}

func (op *OpenAIProvider) ResponsesStream(rctx *reqctx.DiffractLLMContext, req *kinds.DiffractLLMResponsesRequest, cred *credential.Credential) (<-chan *kinds.DiffractLLMResponsesStreamResponse, *errs.DiffractLLMError) {
	cfg, derr := op.responsesCall(rctx, cred, http.MethodPost, "", "", req.Raw, req.UpstreamPreviousResponseID, true)
	if derr != nil {
		return nil, derr
	}
	return HandleResponsesStream(rctx, op.Transport, cfg)
}

func (op *OpenAIProvider) ResponsesInputTokens(rctx *reqctx.DiffractLLMContext, req *kinds.DiffractLLMResponsesModelRequest, cred *credential.Credential) (*kinds.DiffractLLMResponsesPassthrough, *errs.DiffractLLMError) {
	cfg, derr := op.responsesCall(rctx, cred, http.MethodPost, "", "", req.Raw, req.UpstreamPreviousResponseID, false)
	if derr != nil {
		return nil, derr
	}
	return HandleResponsesPassthrough(rctx, op.Transport, cfg)
}

func (op *OpenAIProvider) ResponsesCompact(rctx *reqctx.DiffractLLMContext, req *kinds.DiffractLLMResponsesModelRequest, cred *credential.Credential) (*kinds.DiffractLLMResponsesCompactResponse, *errs.DiffractLLMError) {
	cfg, derr := op.responsesCall(rctx, cred, http.MethodPost, "", "", req.Raw, req.UpstreamPreviousResponseID, false)
	if derr != nil {
		return nil, derr
	}
	return HandleResponsesCompact(rctx, op.Transport, cfg)
}

func (op *OpenAIProvider) ResponsesRetrieve(rctx *reqctx.DiffractLLMContext, req *kinds.DiffractLLMResponsesObjectRequest, cred *credential.Credential) (*kinds.DiffractLLMResponsesPassthrough, *errs.DiffractLLMError) {
	return op.responsesObject(rctx, cred, http.MethodGet, req.UpstreamResponseID, req.RawQuery)
}

func (op *OpenAIProvider) ResponsesDelete(rctx *reqctx.DiffractLLMContext, req *kinds.DiffractLLMResponsesObjectRequest, cred *credential.Credential) (*kinds.DiffractLLMResponsesPassthrough, *errs.DiffractLLMError) {
	return op.responsesObject(rctx, cred, http.MethodDelete, req.UpstreamResponseID, "")
}

func (op *OpenAIProvider) ResponsesInputItems(rctx *reqctx.DiffractLLMContext, req *kinds.DiffractLLMResponsesObjectRequest, cred *credential.Credential) (*kinds.DiffractLLMResponsesPassthrough, *errs.DiffractLLMError) {
	return op.responsesObject(rctx, cred, http.MethodGet, req.UpstreamResponseID, req.RawQuery)
}

func (op *OpenAIProvider) responsesObject(rctx *reqctx.DiffractLLMContext, cred *credential.Credential, method, responseID, rawQuery string) (*kinds.DiffractLLMResponsesPassthrough, *errs.DiffractLLMError) {
	cfg, derr := op.responsesCall(rctx, cred, method, responseID, rawQuery, nil, "", false)
	if derr != nil {
		return nil, derr
	}
	return HandleResponsesPassthrough(rctx, op.Transport, cfg)
}

// responsesCall builds one Responses call: the path of rctx.RequestKind, the response id, the client's query,
// and the client body with only model replaced (nil for calls with no body).
func (op *OpenAIProvider) responsesCall(rctx *reqctx.DiffractLLMContext, cred *credential.Credential, method, responseID, rawQuery string, raw []byte, previousResponseID string, stream bool) (*ResponsesCallConfig, *errs.DiffractLLMError) {
	if cred == nil {
		return nil, errs.NewInternalError("openai", "credential is required", nil)
	}
	target, err := ResponsesURL(cred.Endpoint, rctx.RequestKind, responseID, rawQuery)
	if err != nil {
		return nil, errs.NewInternalError("openai", "building url", err)
	}
	cfg := &ResponsesCallConfig{Provider: kinds.ProviderOpenAI, Method: method, URL: target, Headers: ProviderHeaders(stream)}
	if raw != nil {
		model := cred.CheckModelAlias(rctx.Modelkey.ModelName).ModelID
		body, derr := BuildResponsesPayload(raw, model, previousResponseID)
		if derr != nil {
			return nil, derr
		}
		cfg.Body, rctx.UpstreamModel = body, model
	}
	if err := op.AuthInjection(cred, cfg.Headers); err != nil {
		return nil, errs.NewUpstreamAuth("openai", transport.SanitizeBackendURL(target), err.Error())
	}
	return cfg, nil
}

func (op *OpenAIProvider) chatConfig(rctx *reqctx.DiffractLLMContext, req *kinds.DiffractLLMChatCompletionRequest, cred *credential.Credential, stream bool) (*ChatCompletionConfig, *errs.DiffractLLMError) {
	if req == nil {
		return nil, errs.NewInvalidRequestBody("chat request is required", nil)
	}
	if cred == nil {
		return nil, errs.NewInternalError("openai", "credential is required", nil)
	}

	model := cred.CheckModelAlias(rctx.Modelkey.ModelName)

	url, err := op.endpoint(cred, kinds.ChatRequest)
	if err != nil {
		return nil, errs.NewInternalError("openai", "building url", err)
	}

	headers := ProviderHeaders(stream)
	if err := op.AuthInjection(cred, headers); err != nil {
		return nil, errs.NewUpstreamAuth("openai", transport.SanitizeBackendURL(url), err.Error())
	}
	rctx.UpstreamModel = model.ModelID
	return &ChatCompletionConfig{
		Provider: kinds.ProviderOpenAI,
		URL:      url,
		Model:    model.ModelID,
		Request:  req,
		Headers:  headers,
	}, nil
}

func (op *OpenAIProvider) endpoint(cred *credential.Credential, kind kinds.RequestKind) (string, error) {
	if cred.Endpoint == "" {
		return "", errors.New("endpoint is required")
	}
	path, ok := PathFor(kind)
	if !ok {
		return "", fmt.Errorf("unsupported request kind %s", kind)
	}
	return strings.TrimRight(cred.Endpoint, "/") + path, nil
}

func (op *OpenAIProvider) AuthInjection(cred *credential.Credential, headers map[string]string) error {
	if cred.APIKey == "" {
		return errors.New("missing api key")
	}
	headers["Authorization"] = "Bearer " + cred.APIKey
	return nil
}
