package server

import (
	"diffractllm/internal/catalog"
	"diffractllm/internal/core/kinds"
	"diffractllm/internal/core/reqctx"
)

// price stores the pricing it bills with in rctx.Pricing, so the cost breakdown of the metrics row matches rctx.Cost.
func (ds *DiffractLLMServer) price(rctx *reqctx.DiffractLLMContext, pricing *catalog.Pricing) {
	if rctx.Usage == nil || pricing == nil {
		return
	}
	pricing = ds.ModelCatalog.WithToolPricing(rctx.VirtualKeyID, rctx.Modelkey.Provider, pricing, rctx.Usage)
	rctx.Pricing = pricing
	rctx.Cost = kinds.FromNanoUSD(kinds.ToNanoUSD(catalog.CalculateCost(*pricing, *rctx.Usage)))
}
