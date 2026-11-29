package server

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"diffractllm/internal/worker"
)

func (ds *DiffractLLMServer) runGovernanceJob(c *gin.Context) {
	job := c.Param("name")
	switch err := ds.governance.RunNow(job); {
	case err == nil:
		c.JSON(http.StatusAccepted, gin.H{"job": job, "status": "triggered"})
	case errors.Is(err, worker.ErrUnknownJob):
		adminErr(c, http.StatusNotFound, "unknown governance job "+job)
	default:
		adminErr(c, http.StatusServiceUnavailable, err.Error())
	}
}
