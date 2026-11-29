package server

import (
	"net/http"
	"strings"

	"diffractllm/internal/core/errs"
	"diffractllm/internal/core/kinds"
	"diffractllm/internal/core/reqctx"
	"diffractllm/internal/providers"
	"diffractllm/internal/providers/openai"
)

func (ds *DiffractLLMServer) listSDKModels(rctx *reqctx.DiffractLLMContext, desc *providers.RouteDescriptor) {
	provider := kinds.Provider(rctx.Request.URL.Query().Get("provider"))
	if provider != "" && !kinds.IsKnownProvider(string(provider)) {
		writeErr(rctx, desc, errs.NewInvalidParameter("provider", "unknown provider"))
		return
	}

	created := ds.ModelCatalog.LastSyncAt().Unix()
	models := []kinds.DiffractLLMModel{}
	seen := make(map[kinds.CatalogKey]struct{})
	for _, m := range ds.ModelCatalog.Models(provider) {
		id := kinds.CatalogKey{Provider: m.Provider, ModelName: m.ModelName}
		if _, dup := seen[id]; dup || !openai.ServesModelType(m.ModelType) || !rctx.VirtualKeyPolicy.IsModelKeyAllowed(m.CatalogKey()) {
			continue
		}
		seen[id] = struct{}{}
		models = append(models, kinds.DiffractLLMModel{Provider: m.Provider, Name: m.ModelName, Created: created})
	}
	rctx.ResponseStatus = http.StatusOK
	rctx.JSON(http.StatusOK, desc.FromDiffract(models))
}

func (ds *DiffractLLMServer) retrieveSDKModel(rctx *reqctx.DiffractLLMContext, desc *providers.RouteDescriptor) {
	_, id, _ := strings.Cut(rctx.Request.URL.Path, "/models/")
	provider, name := kinds.ParseModelString(id)
	if provider != "" {
		for _, m := range ds.ModelCatalog.Models(provider) {
			if m.ModelName == name && openai.ServesModelType(m.ModelType) && rctx.VirtualKeyPolicy.IsModelKeyAllowed(m.CatalogKey()) {
				rctx.ResponseStatus = http.StatusOK
				rctx.JSON(http.StatusOK, desc.FromDiffract(kinds.DiffractLLMModel{Provider: provider, Name: name, Created: ds.ModelCatalog.LastSyncAt().Unix()}))
				return
			}
		}
	}
	writeErr(rctx, desc, errs.NewModelNotFound(id))
}
