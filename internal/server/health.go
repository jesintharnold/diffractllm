package server

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"diffractllm/internal/buildinfo"
)

// ---------- simple extra utils -------

func (ds *DiffractLLMServer) handleStats(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"ready":      ds.Status(),
		"governance": ds.governance.Stats(),
		"catalog":    ds.ModelCatalog.Stats(),
		"metrics":    ds.metrics.Stats(),
	})
}

func (ds *DiffractLLMServer) handleHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// handleInfo is public like /ready: build version and edition, nothing operational.
func (ds *DiffractLLMServer) handleInfo(c *gin.Context) {
	c.JSON(http.StatusOK, buildinfo.Get())
}

func (ds *DiffractLLMServer) handleReady(c *gin.Context) {
	checks := gin.H{
		"listening":  ds.Status(),
		"catalog":    ds.ModelCatalog.Ready(),
		"adapters":   ds.ProviderRegistry.Len() > 0,
		"governance": ds.governance.Ready(),
		"hooks":      ds.HookEngine.Registered() > 0,
	}

	for _, ok := range checks {
		if ok != true {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "not ready", "checks": checks})
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"status": "ready", "checks": checks})
}
