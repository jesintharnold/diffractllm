package server

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"diffractllm/internal/core/kinds"
	"diffractllm/internal/logging"
	"diffractllm/internal/providers"
	"diffractllm/internal/providers/openai"
	"diffractllm/internal/ui"
)

func (ds *DiffractLLMServer) routeHandlers() (http.Handler, error) {

	descriptors := []providers.RouteDescriptor{}
	descriptors = append(descriptors, openai.OpenAIDescriptors...)

	// Router configs alone
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	if err := router.SetTrustedProxies(ds.config.TrustedProxies); err != nil {
		return nil, fmt.Errorf("trusted proxies: %w", err)
	}

	router.HandleMethodNotAllowed = true
	router.RedirectTrailingSlash = false
	router.Use(RequestIDMiddleware(), AccessLogMiddleware(logging.For("http")), gin.CustomRecoveryWithWriter(nil, HandleRecovery(ds.logger)))

	// Route Descriptors
	groups := make(map[kinds.Provider]*gin.RouterGroup)
	for index := range descriptors {
		if !descriptors[index].AddToRoute {
			continue
		}

		descriptor := descriptors[index]
		sdkPath, exists := groups[descriptor.SDK]
		if !exists {
			sdkPath = router.Group("/" + string(descriptor.SDK))
			groups[descriptor.SDK] = sdkPath
		}
		handle := func(ctx *gin.Context) {
			ctx.Set(logQuietKey, true)
			for _, param := range ctx.Params {
				ctx.Request.SetPathValue(param.Key, param.Value)
			}
			ds.GenericRequestHandler(ctx.Writer, ctx.Request, &descriptor)
		}
		sdkPath.Handle(descriptor.Method, descriptor.Path, handle)
		if short, ok := strings.CutPrefix(descriptor.Path, "/v1"); ok && descriptor.SDK == kinds.ProviderOpenAI {
			sdkPath.Handle(descriptor.Method, short, handle)
		}
	}

	router.GET("/health", ds.handleHealth)
	router.GET("/ready", ds.handleReady)
	router.GET("/v1/info", ds.handleInfo)

	// ---- START OF ADMIN HANDLERS ----
	admin := router.Group("/v1/admin", refuseCrossOrigin(http.NewCrossOriginProtection()))

	admin.GET("/stats", ds.handleStats)
	admin.POST("/sync/catalog", ds.handleModelCatalog)
	admin.GET("/catalog/summary", ds.getCatalogSummary)
	admin.GET("/catalog/settings", ds.getCatalogSettings)
	admin.PUT("/catalog/settings", ds.putCatalogSettings)
	admin.GET("/credentials", ds.listAllCredentials)
	admin.POST("/governance/jobs/:name/run", ds.runGovernanceJob)
	ds.registerSettings(admin)

	budgets := admin.Group("/budgets")
	{
		budgets.GET("", ds.listBudgets)
		budgets.POST("", ds.createBudget)
		budgets.GET("/:id", ds.getBudget)
		budgets.PUT("/:id", ds.updateBudget)
		budgets.DELETE("/:id", ds.deleteBudget)
	}

	keys := admin.Group("/virtual-keys")
	{
		keys.GET("", ds.listVirtualKeys)
		keys.POST("", ds.createVirtualKey)
		keys.GET("/:id", ds.getVirtualKey)
		keys.PUT("/:id/routing", ds.updateVirtualKeyRouting)
		keys.POST("/:id/rotate", ds.rotateVirtualKey)
		keys.PUT("/:id/status", ds.setVirtualKeyStatus)
		keys.PUT("/:id/expiry", ds.setVirtualKeyExpiry)
		keys.DELETE("/:id", ds.deleteVirtualKey)
	}

	providers := admin.Group("/providers")
	{
		providers.GET("", ds.listProviders)
		providers.GET("/:providername", ds.getProvider)
		providers.GET("/:providername/settings", ds.getProviderSettings)
		providers.PUT("/:providername/settings", ds.updateProvider)

		providers.GET("/:providername/credentials", ds.listCredentials)
		providers.POST("/:providername/credentials", ds.createCredential)
		providers.PUT("/:providername/credentials/:id", ds.updateCredential)
		providers.DELETE("/:providername/credentials/:id", ds.deleteCredential)
	}

	models := admin.Group("/models")
	{
		models.GET("", ds.listModels)
		models.GET("/catalog", ds.listModelCatalog)
	}

	pricing := admin.Group("/pricing/custom")
	{
		pricing.GET("", ds.listCustomPricing)
		pricing.POST("", ds.createCustomPricing)
		pricing.PUT("/:id", ds.updateCustomPricing)
		pricing.DELETE("/:id", ds.deleteCustomPricing)
	}

	metrics := admin.Group("/metrics", ds.requireMetrics)
	{
		metrics.GET("/stats", ds.getMetricsStats)
		metrics.GET("/requests", ds.listMetricsRequests)
		metrics.GET("/requests/summary", ds.getMetricsRequestSummary)
		metrics.GET("/requests/filters", ds.listMetricsRequestFilters)
		metrics.GET("/requests/:id", ds.getMetricsRequest)
		metrics.GET("/requests/:id/payload", ds.getMetricsRequestPayload)
		metrics.GET("/virtual-keys/top", ds.getMetricsTopVirtualKeys)
		metrics.GET("/virtual-keys/usage", ds.getMetricsVirtualKeyUsage)
		metrics.GET("/providers", ds.getMetricsProviders)
		metrics.GET("/credentials", ds.getMetricsCredentials)
		metrics.GET("/budgets/:id", ds.getMetricsBudgetSpend)
	}

	// ----- END OF ADMIN HANDLERS ------

	if ds.config.UI {
		if console, ok := ui.Handler(); ok {
			mountConsole(router, console)
		} else {
			ds.logger.Warn("console not in this binary; run npm run build in internal/ui/web, then build again")
		}
	}

	router.NoRoute(func(ctx *gin.Context) {
		ctx.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "unknown or unsupported endpoint"})
	})

	router.NoMethod(func(ctx *gin.Context) {
		ctx.AbortWithStatusJSON(http.StatusMethodNotAllowed, gin.H{"error": "method not allowed"})
	})

	return router, nil
}

// mountConsole serves the console at its one address and sends the base URL there.
func mountConsole(router *gin.Engine, console http.Handler) {
	open := func(ctx *gin.Context) { ctx.Redirect(http.StatusFound, ui.Path) }
	serve := func(ctx *gin.Context) {
		ctx.Set(logQuietKey, true)
		console.ServeHTTP(ctx.Writer, ctx.Request)
	}
	for _, method := range []string{http.MethodGet, http.MethodHead} {
		router.Handle(method, "/", open)
		router.Handle(method, "/ui", open)
		router.Handle(method, ui.Path+"*path", serve)
	}
}
