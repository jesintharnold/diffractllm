package server

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"diffractllm/internal/core/kinds"
	"diffractllm/internal/credential"
)

// A credential is changed and deleted only through its own provider.
func TestCredentialOfAnotherProvider(t *testing.T) {
	h, _, store := catalogServer(t)
	row, err := store.CreateCredential(&credential.Credential{
		Provider: kinds.ProviderOpenAI, Name: "owner-check", APIKey: "sk-test-not-real",
		Enabled: true, Endpoint: "https://api.openai.com", AllowedModels: []string{"*"},
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = store.DeleteCredential(row.ID) })

	for _, method := range []string{http.MethodPut, http.MethodDelete} {
		code, raw := send(t, h, method, "/v1/admin/providers/azure/credentials/"+row.ID, map[string]string{"name": "taken"})
		assert.Equal(t, http.StatusNotFound, code, "%s %s", method, raw)
	}
	kept, err := store.GetCredential(row.ID)
	require.NoError(t, err)
	assert.Equal(t, "owner-check", kept.Name)
}
