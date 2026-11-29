package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"diffractllm/internal/catalog"
	"diffractllm/internal/storage/sqlstore"
)

// ----------- custom pricing ----------------

func (ds *DiffractLLMServer) createCustomPricing(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, adminMaxBody)

	var payload catalog.CustomPricingRequest
	if err := c.ShouldBindJSON(&payload); err != nil {
		adminErr(c, http.StatusBadRequest, err.Error())
		return
	}

	row, err := ds.dbStore.CreateCustomPricing(payload)
	if err != nil {
		adminErr(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := ds.ModelCatalog.ReloadCustomPricing(); err != nil {
		ds.logger.Error("custom pricing reload", zap.Error(err))
		adminErr(c, http.StatusInternalServerError, "stored, not yet live")
		return
	}
	c.JSON(http.StatusCreated, row.ToCore())
}

func (ds *DiffractLLMServer) updateCustomPricing(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, adminMaxBody)

	var payload catalog.Pricing
	if err := c.ShouldBindJSON(&payload); err != nil {
		adminErr(c, http.StatusBadRequest, err.Error())
		return
	}

	row, err := ds.dbStore.UpdateCustomPricing(c.Param("id"), payload)
	if err != nil {
		adminErr(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := ds.ModelCatalog.ReloadCustomPricing(); err != nil {
		ds.logger.Error("custom pricing reload", zap.Error(err))
		adminErr(c, http.StatusInternalServerError, "stored, not yet live")
		return
	}
	c.JSON(http.StatusOK, row.ToCore())
}

func (ds *DiffractLLMServer) deleteCustomPricing(c *gin.Context) {
	if err := ds.dbStore.DeleteCustomPricing(c.Param("id")); err != nil {
		adminErr(c, http.StatusNotFound, err.Error())
		return
	}

	if err := ds.ModelCatalog.ReloadCustomPricing(); err != nil {
		ds.logger.Error("custom pricing reload", zap.Error(err))
		adminErr(c, http.StatusInternalServerError, "deleted, still live")
		return
	}
	c.Status(http.StatusNoContent)
}

func (ds *DiffractLLMServer) listCustomPricing(c *gin.Context) {
	rows, err := ds.dbStore.ListCustomPricingFiltered(sqlstore.CustomPricingFilters{
		ScopeType:    c.Query("scope_type"),
		VirtualKeyID: c.Query("virtual_key_id"),
		Provider:     c.Query("provider"),
		ModelName:    c.Query("model_name"),
	})
	if err != nil {
		adminErr(c, http.StatusInternalServerError, "listing custom pricing")
		return
	}

	out := make([]*catalog.CustomPricing, len(rows))
	for i := range rows {
		out[i] = rows[i].ToCore()
	}
	c.JSON(http.StatusOK, out)
}
