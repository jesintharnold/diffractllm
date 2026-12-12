package azure

import (
	"fmt"
	"sync"

	"diffractllm/internal/core/errs"
	"diffractllm/internal/core/kinds"
	"diffractllm/internal/core/reqctx"
	"diffractllm/internal/credential"
	"diffractllm/internal/providers"
	"diffractllm/internal/providers/openai"
	"diffractllm/internal/transport"
)

var _ providers.Provider = (*AzureProvider)(nil)

type AzureProvider struct {
	Transport       *transport.DiffractLLMTransport
	CredentialCache sync.Map
}

func New(transport *transport.DiffractLLMTransport) *AzureProvider {
	return &AzureProvider{Transport: transport}
}

func (op *AzureProvider) ProviderName() kinds.Provider {
	return kinds.ProviderAzure
}

func (ap *AzureProvider) ChatCompletion(rctx *reqctx.DiffractLLMContext, req *kinds.DiffractLLMChatCompletionRequest, cred *credential.Credential) (*kinds.DiffractLLMChatCompletionResponse, *errs.DiffractLLMError) {
	alias, derr := resolveAlias(rctx, req, cred)
	if derr != nil {
		return nil, derr
	}

	switch protocol := alias.Protocol(rctx.Modelkey.ModelName); protocol {
	case credential.ProtocolOpenAI:
		cfg, derr := ap.openaichatConfig(rctx, req, cred, alias, false)
		if derr != nil {
			return nil, derr
		}
		return openai.HandleChatCompletion(rctx, ap.Transport, cfg)

	default:
		return nil, unsupportedProtocol(protocol)
	}
}

func (ap *AzureProvider) ChatCompletionStream(rctx *reqctx.DiffractLLMContext, req *kinds.DiffractLLMChatCompletionRequest, cred *credential.Credential) (<-chan *kinds.DiffractLLMChatCompletionStreamResponse, *errs.DiffractLLMError) {
	alias, derr := resolveAlias(rctx, req, cred)
	if derr != nil {
		return nil, derr
	}

	switch protocol := alias.Protocol(rctx.Modelkey.ModelName); protocol {
	case credential.ProtocolOpenAI:
		cfg, derr := ap.openaichatConfig(rctx, req, cred, alias, true)
		if derr != nil {
			return nil, derr
		}
		return openai.HandleChatCompletionStream(rctx, ap.Transport, cfg)

	default:
		return nil, unsupportedProtocol(protocol)
	}
}

func resolveAlias(rctx *reqctx.DiffractLLMContext, req *kinds.DiffractLLMChatCompletionRequest, cred *credential.Credential) (*credential.Alias, *errs.DiffractLLMError) {
	if req == nil {
		return nil, errs.NewInvalidRequestBody("chat request is required", nil)
	}
	if cred == nil || cred.Settings.Azure == nil {
		return nil, errs.NewInternalError("azure-provider", "azure credential settings are required", nil)
	}

	return cred.CheckModelAlias(rctx.Modelkey.ModelName), nil
}

func unsupportedProtocol(protocol credential.EndpointProtocol) *errs.DiffractLLMError {
	return errs.NewInvalidParameter("model", fmt.Sprintf("models that use the %s protocol are not supported on azure yet", protocol))
}
