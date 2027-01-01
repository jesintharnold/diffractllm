package azure

import (
	"fmt"
	neturl "net/url"
	"strings"

	"diffractllm/internal/core/errs"
	"diffractllm/internal/core/kinds"
	"diffractllm/internal/core/reqctx"
	"diffractllm/internal/credential"
	"diffractllm/internal/providers/openai"
	"diffractllm/internal/transport"
)

// https://{your-resource-name}.openai.azure.com/openai/deployments/{your-deployment-name}/chat/completions?api-version={api-version}
func deploymentURL(cred *credential.Credential, alias *credential.Alias, path string) string {
	return fmt.Sprintf("%s/openai/deployments/%s%s?api-version=%s", strings.TrimRight(cred.Endpoint, "/"),
		neturl.PathEscape(alias.ModelID), strings.TrimPrefix(path, "/v1"), neturl.QueryEscape(alias.APIVersion))
}

func (ap *AzureProvider) openaichatConfig(rctx *reqctx.DiffractLLMContext, req *kinds.DiffractLLMChatCompletionRequest, cred *credential.Credential, alias *credential.Alias, stream bool) (*openai.ChatCompletionConfig, *errs.DiffractLLMError) {
	var requestURL string

	headers := openai.ProviderHeaders(stream)
	path, ok := openai.PathFor(kinds.ChatRequest)
	if !ok {
		return nil, errs.NewInternalError("azure-provider", fmt.Sprintf("unsupported request kind %s", kinds.ChatRequest), nil)
	}

	if alias.RouteStyle == credential.AzureRouteDeployment {
		requestURL = deploymentURL(cred, alias, path)
	} else {
		requestURL = fmt.Sprintf("%s/openai%s", strings.TrimRight(cred.Endpoint, "/"), path)
	}

	if err := ap.AuthInjection(rctx, cred, headers); err != nil {
		return nil, errs.NewUpstreamAuth("azure", transport.SanitizeBackendURL(requestURL), err.Error())
	}
	rctx.UpstreamModel = alias.ModelID
	return &openai.ChatCompletionConfig{
		Provider: kinds.ProviderAzure,
		URL:      requestURL,
		Model:    alias.ModelID,
		Request:  req,
		Headers:  headers,
	}, nil
}
