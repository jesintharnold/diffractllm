package server

import (
	"net/http"
	"strings"

	"diffractllm/internal/core"
	"diffractllm/internal/providers"
)

func (ds *DiffractLLMServer) listSDKModels(rctx *core.DiffractLLMContext, desc *providers.RouteDescriptor) {
	provider := core.Provider(rctx.Request.URL.Query().Get("provider"))
	if provider != "" && !core.IsKnownProvider(string(provider)) {
		writeErr(rctx, desc, core.NewInvalidParameter("provider", "unknown provider"))
		return
	}

	created := ds.ModelCatalog.LastSyncAt().Unix()
	models := []core.DiffractLLMModel{}
	seen := make(map[core.CatalogKey]struct{})
	for _, m := range ds.ModelCatalog.Models(provider) {
		id := core.CatalogKey{Provider: m.Provider, ModelName: m.ModelName}
		if _, dup := seen[id]; dup || !providers.ServesModelType(m.ModelType) || !rctx.VirtualKeyPolicy.IsModelKeyAllowed(m.CatalogKey()) {
			continue
		}
		seen[id] = struct{}{}
		models = append(models, core.DiffractLLMModel{Provider: m.Provider, Name: m.ModelName, Created: created})
	}
	rctx.ResponseStatus = http.StatusOK
	rctx.JSON(http.StatusOK, desc.FromDiffract(models))
}

func (ds *DiffractLLMServer) retrieveSDKModel(rctx *core.DiffractLLMContext, desc *providers.RouteDescriptor) {
	_, id, _ := strings.Cut(rctx.Request.URL.Path, "/models/")
	provider, name := core.ParseModelString(id)
	if provider != "" {
		for _, m := range ds.ModelCatalog.Models(provider) {
			if m.ModelName == name && providers.ServesModelType(m.ModelType) && rctx.VirtualKeyPolicy.IsModelKeyAllowed(m.CatalogKey()) {
				rctx.ResponseStatus = http.StatusOK
				rctx.JSON(http.StatusOK, desc.FromDiffract(core.DiffractLLMModel{Provider: provider, Name: name, Created: ds.ModelCatalog.LastSyncAt().Unix()}))
				return
			}
		}
	}
	writeErr(rctx, desc, core.NewModelNotFound(id))
}
