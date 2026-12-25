package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"diffractllm/internal/core/kinds"
	"diffractllm/internal/credential"
	"diffractllm/internal/storage/sqlstore"
)

// ----------- credentials ----------------

func (ds *DiffractLLMServer) createCredential(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, adminMaxBody)

	var payload credential.Credential
	if err := c.ShouldBindJSON(&payload); err != nil {
		adminErr(c, http.StatusBadRequest, err.Error())
		return
	}
	payload.Provider = kinds.Provider(c.Param("providername"))

	row, err := ds.dbStore.CreateCredential(&payload)
	if err != nil {
		adminErr(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := ds.CredentialPlane.UpsertCredential(row.ToCore()); err != nil {
		ds.logger.Error("credential stored but not published", zap.Error(err))
		adminErr(c, http.StatusInternalServerError, "stored, not yet live")
		return
	}

	safe, err := ds.dbStore.GetCredentialRedacted(row.ID)
	if err != nil {
		adminErr(c, http.StatusInternalServerError, "created, could not render")
		return
	}
	c.JSON(http.StatusCreated, safe.ToCore())
}

// ownedCredential answers 404 unless the credential in the address belongs to the provider in it.
func (ds *DiffractLLMServer) ownedCredential(c *gin.Context) (id string, provider kinds.Provider, ok bool) {
	id, provider = c.Param("id"), kinds.Provider(c.Param("providername"))
	row, err := ds.dbStore.GetCredential(id)
	if err != nil || row.ToCore().Provider != provider {
		adminErr(c, http.StatusNotFound, "credential not found")
		return id, provider, false
	}
	return id, provider, true
}

func (ds *DiffractLLMServer) updateCredential(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, adminMaxBody)

	var payload sqlstore.UpdateCredentialRequest
	if err := c.ShouldBindJSON(&payload); err != nil {
		adminErr(c, http.StatusBadRequest, err.Error())
		return
	}

	id, _, ok := ds.ownedCredential(c)
	if !ok {
		return
	}
	row, err := ds.dbStore.UpdateCredential(id, payload)
	if err != nil {
		adminErr(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := ds.CredentialPlane.UpsertCredential(row.ToCore()); err != nil {
		ds.logger.Error("credential stored but not published", zap.Error(err))
		adminErr(c, http.StatusInternalServerError, "stored, not yet live")
		return
	}

	safe, err := ds.dbStore.GetCredentialRedacted(id)
	if err != nil {
		adminErr(c, http.StatusInternalServerError, "updated, could not render")
		return
	}
	c.JSON(http.StatusOK, safe.ToCore())
}

func (ds *DiffractLLMServer) deleteCredential(c *gin.Context) {
	id, provider, ok := ds.ownedCredential(c)
	if !ok {
		return
	}
	if err := ds.dbStore.DeleteCredential(id); err != nil {
		adminErr(c, http.StatusNotFound, err.Error())
		return
	}
	if err := ds.CredentialPlane.RemoveCredential(provider, id); err != nil {
		ds.logger.Error("credential deleted but still live", zap.Error(err))
		adminErr(c, http.StatusInternalServerError, "deleted, still live")
		return
	}
	c.Status(http.StatusNoContent)
}

func (ds *DiffractLLMServer) listCredentials(c *gin.Context) {
	provider := kinds.Provider(c.Param("providername"))
	rows, err := ds.dbStore.ListCredentialsByProviderRedacted(provider)
	if err != nil {
		adminErr(c, http.StatusInternalServerError, "listing credentials")
		return
	}
	writeCredentials(c, rows)
}

func (ds *DiffractLLMServer) listAllCredentials(c *gin.Context) {
	rows, err := ds.dbStore.ListCredentialsRedacted()
	if err != nil {
		adminErr(c, http.StatusInternalServerError, "listing credentials")
		return
	}
	writeCredentials(c, rows)
}

func writeCredentials(c *gin.Context, rows []sqlstore.StoreCredential) {
	out := make([]*credential.Credential, len(rows))
	for i := range rows {
		out[i] = rows[i].ToCore()
	}
	c.JSON(http.StatusOK, out)
}
