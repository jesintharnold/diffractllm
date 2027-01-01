package server

import (
	"net/http"

	"diffractllm/internal/core/kinds"
	"diffractllm/internal/core/reqctx"
	"diffractllm/internal/credential"
	"diffractllm/internal/providers"
)

func (ds *DiffractLLMServer) moderations(
	rctx *reqctx.DiffractLLMContext, desc *providers.RouteDescriptor,
	providerInstance providers.Provider, cred *credential.Credential,
	req *kinds.DiffractLLMModerationRequest) {

	provider, ok := providerInstance.(providers.ModerationsProvider)
	if !ok {
		writeErr(rctx, desc, providers.NewUnsupportedEndpoint(rctx.RequestKind, providerInstance.ProviderName()))
		return
	}
	res, err := provider.Moderations(rctx, req, cred)
	if err != nil {
		writeErr(rctx, desc, err)
		return
	}
	rctx.ResponseStatus = http.StatusOK
	writeJSON(rctx, http.StatusOK, desc.FromDiffract(res))
	rctx.RequestCompleted = true
}
