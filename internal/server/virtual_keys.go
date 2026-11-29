package server

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"diffractllm/internal/governance/vkey"
	"diffractllm/internal/storage/sqlstore"
)

// ----------- virtual key ----------------

func (ds *DiffractLLMServer) getVirtualKey(c *gin.Context) {
	row, err := ds.dbStore.GetVirtualKeyRedacted(c.Param("id"))
	if err != nil {
		adminErr(c, http.StatusNotFound, "virtual key not found")
		return
	}
	resp, err := row.ToResponse()
	if err != nil {
		adminErr(c, http.StatusInternalServerError, "rendering virtual key")
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (ds *DiffractLLMServer) createVirtualKey(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, adminMaxBody)

	var payload vkey.VirtualKeyRequest
	if err := c.ShouldBindJSON(&payload); err != nil {
		adminErr(c, http.StatusBadRequest, err.Error())
		return
	}

	result, apiKey, err := ds.dbStore.CreateVirtualKeyTx(&payload)
	if err != nil {
		adminErr(c, http.StatusBadRequest, err.Error())
		return
	}

	vk, err := result.VirtualKey.ToCore()
	if err != nil {
		ds.logger.Error("virtual key to core", zap.Error(err))
		adminErr(c, http.StatusInternalServerError, "stored, not yet live")
		return
	}
	ds.governance.KeyCache.UpsertVirtualKey(vk)
	resp, _ := result.VirtualKey.ToResponse()
	c.JSON(http.StatusCreated, gin.H{"key": apiKey, "virtual_key": resp})
}

func (ds *DiffractLLMServer) updateVirtualKeyRouting(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, adminMaxBody)

	var payload sqlstore.UpdateVirtualKeyRoutingRequest
	if err := c.ShouldBindJSON(&payload); err != nil {
		adminErr(c, http.StatusBadRequest, err.Error())
		return
	}
	row, err := ds.dbStore.UpdateVirtualKeyRouting(c.Param("id"), payload)
	if err != nil {
		adminErr(c, http.StatusBadRequest, err.Error())
		return
	}
	vk, err := row.ToCore()
	if err != nil {
		adminErr(c, http.StatusInternalServerError, "stored, not yet live")
		return
	}
	ds.governance.KeyCache.UpsertVirtualKey(vk)

	resp, _ := row.ToResponse()
	c.JSON(http.StatusOK, resp)
}

type setVirtualKeyStatusRequest struct {
	IsActive *bool `json:"is_active" binding:"required"`
}

func (ds *DiffractLLMServer) setVirtualKeyStatus(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, adminMaxBody)

	var payload setVirtualKeyStatusRequest
	if err := c.ShouldBindJSON(&payload); err != nil {
		adminErr(c, http.StatusBadRequest, err.Error())
		return
	}

	id := c.Param("id")
	row, err := ds.dbStore.SetVirtualKeyActive(id, *payload.IsActive)
	if err != nil {
		adminErr(c, http.StatusBadRequest, err.Error())
		return
	}

	if *payload.IsActive {
		vk, err := row.ToCore()
		if err != nil {
			adminErr(c, http.StatusInternalServerError, "stored, not yet live")
			return
		}
		ds.governance.KeyCache.UpsertVirtualKey(vk)
	} else {
		ds.governance.KeyCache.DeleteVirtualKeyByID(id)
	}

	resp, _ := row.ToResponse()
	c.JSON(http.StatusOK, resp)
}

// Removes the key for good and frees its budget. To pause one, set its status instead.
func (ds *DiffractLLMServer) deleteVirtualKey(c *gin.Context) {
	id := c.Param("id")
	if err := ds.dbStore.DeleteVirtualKey(id); err != nil {
		adminErr(c, http.StatusNotFound, "virtual key not found")
		return
	}
	ds.governance.KeyCache.DeleteVirtualKeyByID(id)
	c.Status(http.StatusNoContent)
}

type setVirtualKeyExpiryRequest struct {
	ExpiresAt   *time.Time `json:"expires_at"`
	ClearExpiry bool       `json:"clear_expiry"`
}

// Sets a new expiry, or removes it with clear_expiry. Exactly one of the two is required.
func (ds *DiffractLLMServer) setVirtualKeyExpiry(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, adminMaxBody)

	var payload setVirtualKeyExpiryRequest
	if err := c.ShouldBindJSON(&payload); err != nil {
		adminErr(c, http.StatusBadRequest, err.Error())
		return
	}
	if (payload.ExpiresAt != nil) == payload.ClearExpiry { // both set, or neither
		adminErr(c, http.StatusBadRequest, "send expires_at or clear_expiry")
		return
	}
	if payload.ExpiresAt != nil && !payload.ExpiresAt.After(time.Now()) {
		adminErr(c, http.StatusBadRequest, "expires_at must be in the future")
		return
	}

	id := c.Param("id")
	row, err := ds.dbStore.UpdateVirtualKeyExpiry(id, payload.ExpiresAt)
	if err != nil {
		adminErr(c, http.StatusNotFound, "virtual key not found")
		return
	}
	// A disabled key is not in the cache; enabling it later loads the new expiry.
	if row.IsActive {
		vk, err := row.ToCore()
		if err != nil {
			adminErr(c, http.StatusInternalServerError, "stored, not yet live")
			return
		}
		ds.governance.KeyCache.UpsertVirtualKey(vk)
	}
	resp, _ := row.ToResponse()
	c.JSON(http.StatusOK, resp)
}

func (ds *DiffractLLMServer) listVirtualKeys(c *gin.Context) {
	rows, err := ds.dbStore.ListVirtualKeysWithoutKeys()
	if err != nil {
		adminErr(c, http.StatusInternalServerError, "listing virtual keys")
		return
	}

	out := make([]vkey.VirtualKeyResponse, 0, len(rows))
	skipped := make([]string, 0)
	for i := range rows {
		resp, err := rows[i].ToResponse()
		if err != nil {
			ds.logger.Error("virtual key row unreadable",
				zap.String("virtual_key_id", rows[i].ID), zap.Error(err))
			skipped = append(skipped, rows[i].ID)
			continue
		}
		out = append(out, resp)
	}

	c.JSON(http.StatusOK, gin.H{
		"virtual_keys": out,
		"count":        len(out),
		"skipped":      len(skipped),
		"skipped_ids":  skipped,
	})
}

func (ds *DiffractLLMServer) rotateVirtualKey(c *gin.Context) {
	id := c.Param("id")
	row, apiKey, err := ds.dbStore.RotateVirtualKey(id)
	if err != nil {
		adminErr(c, http.StatusBadRequest, err.Error())
		return
	}
	vk, err := row.ToCore()
	if err != nil {
		adminErr(c, http.StatusInternalServerError, "stored, not yet live")
		return
	}
	ds.governance.KeyCache.DeleteVirtualKeyByID(id)
	ds.governance.KeyCache.UpsertVirtualKey(vk)
	resp, _ := row.ToResponse()
	c.JSON(http.StatusOK, gin.H{"key": apiKey, "virtual_key": resp})
}
