package azure

import (
	"net/http"
	"strings"

	"diffractllm/internal/core/errs"
	"diffractllm/internal/core/kinds"
	"diffractllm/internal/core/reqctx"
	"diffractllm/internal/credential"
	"diffractllm/internal/providers"
	"diffractllm/internal/providers/openai"
	"diffractllm/internal/transport"
)

// Azure serves the OpenAI Responses API at {endpoint}/openai/v1/responses with the same bodies and events, so each
// call builds an openai.ResponsesCallConfig with the Azure URL and auth and runs the OpenAI handler.
var (
	_ providers.ResponsesProvider          = (*AzureProvider)(nil)
	_ providers.ResponsesLifecycleProvider = (*AzureProvider)(nil)
	_ providers.EmbeddingsProvider         = (*AzureProvider)(nil)
	_ providers.RerankProvider             = (*AzureProvider)(nil)
)

func (ap *AzureProvider) Responses(rctx *reqctx.DiffractLLMContext, req *kinds.DiffractLLMResponsesRequest, cred *credential.Credential) (*kinds.DiffractLLMResponsesResponse, *errs.DiffractLLMError) {
	cfg, derr := ap.responsesCall(rctx, cred, http.MethodPost, nil, "", req.Raw, req.UpstreamPreviousResponseID, false)
	if derr != nil {
		return nil, derr
	}
	return openai.HandleResponses(rctx, ap.Transport, cfg)
}

func (ap *AzureProvider) ResponsesStream(rctx *reqctx.DiffractLLMContext, req *kinds.DiffractLLMResponsesRequest, cred *credential.Credential) (<-chan *kinds.DiffractLLMResponsesStreamResponse, *errs.DiffractLLMError) {
	cfg, derr := ap.responsesCall(rctx, cred, http.MethodPost, nil, "", req.Raw, req.UpstreamPreviousResponseID, true)
	if derr != nil {
		return nil, derr
	}
	return openai.HandleResponsesStream(rctx, ap.Transport, cfg)
}

// ResponsesInputTokens is the gateway's 400: Azure has the route, but answers "This model is not supported by
// Responses API" for models whose create works (tested 2026-11-29). Bifrost marks it unsupported too.
func (ap *AzureProvider) ResponsesInputTokens(rctx *reqctx.DiffractLLMContext, _ *kinds.DiffractLLMResponsesModelRequest, _ *credential.Credential) (*kinds.DiffractLLMResponsesPassthrough, *errs.DiffractLLMError) {
	return nil, providers.NewUnsupportedEndpoint(rctx.RequestKind, kinds.ProviderAzure)
}

func (ap *AzureProvider) ResponsesCompact(rctx *reqctx.DiffractLLMContext, req *kinds.DiffractLLMResponsesModelRequest, cred *credential.Credential) (*kinds.DiffractLLMResponsesCompactResponse, *errs.DiffractLLMError) {
	cfg, derr := ap.responsesCall(rctx, cred, http.MethodPost, nil, "", req.Raw, req.UpstreamPreviousResponseID, false)
	if derr != nil {
		return nil, derr
	}
	return openai.HandleResponsesCompact(rctx, ap.Transport, cfg)
}

func (ap *AzureProvider) ResponsesRetrieve(rctx *reqctx.DiffractLLMContext, req *kinds.DiffractLLMObjectRequest, cred *credential.Credential) (*kinds.DiffractLLMResponsesPassthrough, *errs.DiffractLLMError) {
	return ap.responsesObject(rctx, cred, http.MethodGet, req.UpstreamPathParams, req.RawQuery)
}

func (ap *AzureProvider) ResponsesDelete(rctx *reqctx.DiffractLLMContext, req *kinds.DiffractLLMObjectRequest, cred *credential.Credential) (*kinds.DiffractLLMResponsesPassthrough, *errs.DiffractLLMError) {
	return ap.responsesObject(rctx, cred, http.MethodDelete, req.UpstreamPathParams, "")
}

func (ap *AzureProvider) ResponsesInputItems(rctx *reqctx.DiffractLLMContext, req *kinds.DiffractLLMObjectRequest, cred *credential.Credential) (*kinds.DiffractLLMResponsesPassthrough, *errs.DiffractLLMError) {
	return ap.responsesObject(rctx, cred, http.MethodGet, req.UpstreamPathParams, req.RawQuery)
}

func (ap *AzureProvider) responsesObject(rctx *reqctx.DiffractLLMContext, cred *credential.Credential, method string, params map[string]string, rawQuery string) (*kinds.DiffractLLMResponsesPassthrough, *errs.DiffractLLMError) {
	cfg, derr := ap.responsesCall(rctx, cred, method, params, rawQuery, nil, "", false)
	if derr != nil {
		return nil, derr
	}
	return openai.HandleResponsesPassthrough(rctx, ap.Transport, cfg)
}

func (ap *AzureProvider) Embeddings(rctx *reqctx.DiffractLLMContext, req *kinds.DiffractLLMEmbeddingRequest, cred *credential.Credential) (*kinds.DiffractLLMEmbeddingResponse, *errs.DiffractLLMError) {
	cfg, derr := ap.responsesCall(rctx, cred, http.MethodPost, nil, "", req.Raw, "", false)
	if derr != nil {
		return nil, derr
	}
	return openai.HandleEmbeddings(rctx, ap.Transport, cfg)
}

func (ap *AzureProvider) Rerank(rctx *reqctx.DiffractLLMContext, req *kinds.DiffractLLMRerankRequest, cred *credential.Credential) (*kinds.DiffractLLMRerankResponse, *errs.DiffractLLMError) {
	cfg, derr := ap.responsesCall(rctx, cred, http.MethodPost, nil, "", req.Raw, "", false)
	if derr != nil {
		return nil, derr
	}
	return openai.HandleRerank(rctx, ap.Transport, cfg)
}

// responsesCall builds one Azure Responses, embeddings or rerank call: {endpoint}/openai plus the OpenAI path of rctx.RequestKind, the
// path parameters and the client's query, and the client body with model set to the alias's deployment (nil for
// calls with no body). Azure has no deployment-style route for Responses, so an alias's route_style and
// api_version apply to chat and embeddings only.
func (ap *AzureProvider) responsesCall(rctx *reqctx.DiffractLLMContext, cred *credential.Credential, method string, params map[string]string, rawQuery string, raw []byte, previousResponseID string, stream bool) (*openai.ResponsesCallConfig, *errs.DiffractLLMError) {
	if cred == nil || cred.Settings.Azure == nil {
		return nil, errs.NewInternalError("azure-provider", "azure credential settings are required", nil)
	}
	if cred.Endpoint == "" {
		return nil, errs.NewInternalError("azure-provider", "endpoint is required", nil)
	}
	base := "/openai"
	if rctx.RequestKind == kinds.RerankRequest {
		base = "/providers/cohere"
	}
	target, err := openai.ObjectURL(strings.TrimRight(cred.Endpoint, "/")+base, rctx.RequestKind, params, rawQuery)
	if err != nil {
		return nil, errs.NewInternalError("azure-provider", "building url", err)
	}

	cfg := &openai.ResponsesCallConfig{Provider: kinds.ProviderAzure, Method: method, URL: target, Headers: openai.ProviderHeaders(stream)}
	if raw != nil {
		alias := cred.CheckModelAlias(rctx.Modelkey.ModelName)
		if protocol := alias.Protocol(rctx.Modelkey.ModelName); protocol != credential.ProtocolOpenAI {
			return nil, unsupportedProtocol(protocol)
		}
		body, derr := openai.BuildResponsesPayload(raw, alias.ModelID, previousResponseID)
		if derr != nil {
			return nil, derr
		}
		cfg.Body, rctx.UpstreamModel = body, alias.ModelID
		if rctx.RequestKind == kinds.EmbeddingRequest && alias.RouteStyle == credential.AzureRouteDeployment {
			path, _ := openai.PathFor(rctx.RequestKind)
			cfg.URL = deploymentURL(cred, alias, path)
		}
	}
	if err := ap.AuthInjection(rctx, cred, cfg.Headers); err != nil {
		return nil, errs.NewUpstreamAuth("azure", transport.SanitizeBackendURL(cfg.URL), err.Error())
	}
	return cfg, nil
}
