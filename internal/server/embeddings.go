package server

import (
	"net/http"

	"diffractllm/internal/catalog"
	"diffractllm/internal/core/kinds"
	"diffractllm/internal/core/reqctx"
	"diffractllm/internal/credential"
	"diffractllm/internal/providers"
)

func (ds *DiffractLLMServer) embeddings(
	rctx *reqctx.DiffractLLMContext, desc *providers.RouteDescriptor,
	providerInstance providers.Provider, cred *credential.Credential,
	pricing *catalog.Pricing, req *kinds.DiffractLLMEmbeddingRequest) {

	provider, ok := providerInstance.(providers.EmbeddingsProvider)
	if !ok {
		writeErr(rctx, desc, providers.NewUnsupportedEndpoint(rctx.RequestKind, providerInstance.ProviderName()))
		return
	}
	res, err := provider.Embeddings(rctx, req, cred)
	if err != nil {
		writeErr(rctx, desc, err)
		return
	}
	rctx.Usage = res.Usage
	ds.price(rctx, pricing)
	rctx.ResponseStatus = http.StatusOK
	writeJSON(rctx, http.StatusOK, desc.FromDiffract(res))
	rctx.RequestCompleted = true
}
