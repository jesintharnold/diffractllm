package server

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"diffractllm/internal/core/kinds"
	"diffractllm/internal/storage/sqlstore"
)

const adminMaxBody = 1 << 20

func adminErr(c *gin.Context, code int, msg string) {
	c.AbortWithStatusJSON(code, gin.H{"error": msg})
}

// refuseCrossOrigin stops a web page on another site from changing the gateway through an admin's
// browser. Clients that are not browsers (curl, scripts) send no Sec-Fetch-Site or Origin and pass.
func refuseCrossOrigin(protection *http.CrossOriginProtection) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := protection.Check(c.Request); err != nil {
			adminErr(c, http.StatusForbidden, "cross-origin request refused")
		}
	}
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
