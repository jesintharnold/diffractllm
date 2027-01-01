package providers

import (
	"fmt"
	"sort"

	"diffractllm/internal/core/errs"
	"diffractllm/internal/core/kinds"
	"diffractllm/internal/core/reqctx"
	"diffractllm/internal/credential"
)

type Provider interface {
	ProviderName() kinds.Provider
	ChatCompletion(rctx *reqctx.DiffractLLMContext, req *kinds.DiffractLLMChatCompletionRequest, cred *credential.Credential) (*kinds.DiffractLLMChatCompletionResponse, *errs.DiffractLLMError)
	ChatCompletionStream(rctx *reqctx.DiffractLLMContext, req *kinds.DiffractLLMChatCompletionRequest, cred *credential.Credential) (<-chan *kinds.DiffractLLMChatCompletionStreamResponse, *errs.DiffractLLMError)
}

// ResponsesProvider serves the Responses calls that run a model. A provider without it gets a 400 (D7).
type ResponsesProvider interface {
	Responses(rctx *reqctx.DiffractLLMContext, req *kinds.DiffractLLMResponsesRequest, cred *credential.Credential) (*kinds.DiffractLLMResponsesResponse, *errs.DiffractLLMError)
	ResponsesStream(rctx *reqctx.DiffractLLMContext, req *kinds.DiffractLLMResponsesRequest, cred *credential.Credential) (<-chan *kinds.DiffractLLMResponsesStreamResponse, *errs.DiffractLLMError)
	ResponsesInputTokens(rctx *reqctx.DiffractLLMContext, req *kinds.DiffractLLMResponsesModelRequest, cred *credential.Credential) (*kinds.DiffractLLMResponsesPassthrough, *errs.DiffractLLMError)
	ResponsesCompact(rctx *reqctx.DiffractLLMContext, req *kinds.DiffractLLMResponsesModelRequest, cred *credential.Credential) (*kinds.DiffractLLMResponsesCompactResponse, *errs.DiffractLLMError)
}

// ResponsesLifecycleProvider serves calls on a stored response; only a provider that stores responses has it.
type ResponsesLifecycleProvider interface {
	ResponsesRetrieve(rctx *reqctx.DiffractLLMContext, req *kinds.DiffractLLMObjectRequest, cred *credential.Credential) (*kinds.DiffractLLMResponsesPassthrough, *errs.DiffractLLMError)
	ResponsesDelete(rctx *reqctx.DiffractLLMContext, req *kinds.DiffractLLMObjectRequest, cred *credential.Credential) (*kinds.DiffractLLMResponsesPassthrough, *errs.DiffractLLMError)
	ResponsesInputItems(rctx *reqctx.DiffractLLMContext, req *kinds.DiffractLLMObjectRequest, cred *credential.Credential) (*kinds.DiffractLLMResponsesPassthrough, *errs.DiffractLLMError)
}

type EmbeddingsProvider interface {
	Embeddings(rctx *reqctx.DiffractLLMContext, req *kinds.DiffractLLMEmbeddingRequest, cred *credential.Credential) (*kinds.DiffractLLMEmbeddingResponse, *errs.DiffractLLMError)
}

type RerankProvider interface {
	Rerank(rctx *reqctx.DiffractLLMContext, req *kinds.DiffractLLMRerankRequest, cred *credential.Credential) (*kinds.DiffractLLMRerankResponse, *errs.DiffractLLMError)
}

type ModerationsProvider interface {
	Moderations(rctx *reqctx.DiffractLLMContext, req *kinds.DiffractLLMModerationRequest, cred *credential.Credential) (*kinds.DiffractLLMModerationResponse, *errs.DiffractLLMError)
}

func NewUnsupportedEndpoint(kind kinds.RequestKind, provider kinds.Provider) *errs.DiffractLLMError {
	return errs.NewInvalidParameter("model", fmt.Sprintf("%s is not supported for provider %s", kind, provider))
}

type ProviderInstance struct {
	providers map[kinds.Provider]Provider
}

func NewUnsupportedOperation(kind kinds.RequestKind, provider kinds.Provider) *errs.DiffractLLMError {
	return errs.NewInternalError("provider", fmt.Sprintf("%s does not support %s", provider, kind), nil)
}

func NewProviderInstance() *ProviderInstance {
	p := ProviderInstance{
		providers: make(map[kinds.Provider]Provider),
	}
	return &p
}

func (pi *ProviderInstance) Register(p Provider) {
	pi.providers[p.ProviderName()] = p
}

func (pi *ProviderInstance) Has(provider kinds.Provider) bool {
	_, ok := pi.providers[provider]
	return ok
}

func (pi *ProviderInstance) Providers() []kinds.Provider {
	out := make([]kinds.Provider, 0, len(pi.providers))
	for provider := range pi.providers {
		out = append(out, provider)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

func (pi *ProviderInstance) Len() int { return len(pi.providers) }

func (pi *ProviderInstance) Get(provider kinds.Provider) (Provider, *errs.DiffractLLMError) {
	p, ok := pi.providers[provider]
	if !ok {
		return nil, errs.NewInternalError("provider", fmt.Sprintf("provider %s is not registered", string(provider)), nil)
	}
	return p, nil
}
