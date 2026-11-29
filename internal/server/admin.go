package server

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"diffractllm/internal/core/kinds"
	"diffractllm/internal/storage/sqlstore"
)

const adminMaxBody = 1 << 20

func adminErr(c *gin.Context, code int, msg string) {
	c.AbortWithStatusJSON(code, gin.H{"error": msg})
}

func (ds *DiffractLLMServer) annotate(row *sqlstore.StoreProvider) {
	provider := kinds.Provider(row.Name)
	row.AdapterEnabled = ds.ProviderRegistry.Has(provider)
	row.ModelCount = ds.ModelCatalog.ModelCount(provider)
}

func pageParams(c *gin.Context, def, max int) (limit, offset int) {
	limit = def
	if n, err := strconv.Atoi(c.Query("limit")); err == nil && n > 0 {
		limit = n
	}
	if limit > max {
		limit = max
	}
	if n, err := strconv.Atoi(c.Query("offset")); err == nil && n > 0 {
		offset = n
	}
	return limit, offset
}
