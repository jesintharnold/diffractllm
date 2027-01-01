package server

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"diffractllm/internal/core/errs"
	"diffractllm/internal/core/kinds"
	"diffractllm/internal/governance/vkey"
)

const upstreamModeration = `{"id":"modr-1","model":"omni-moderation-latest","results":[{"flagged":true,"categories":{"violence":true}},{"flagged":false}]}`

func TestModerations(t *testing.T) {
	gw := newResponsesGateway(t)
	key, _, _, err := vkey.GenerateVirtualKey()
	require.NoError(t, err)
	configs, err := vkey.CompileProviderConfigs(vkey.VKWeighted, []vkey.ProviderConfig{
		{Provider: kinds.ProviderAzure, AllowedModels: []string{"*"}, Weight: 0.99}, {Provider: kinds.ProviderOpenAI, AllowedModels: []string{"*"}, Weight: 0.01}})
	require.NoError(t, err)
	gw.gov.KeyCache.UpsertVirtualKey(&vkey.VirtualKey{ID: "vk-mixed", Key: key, IsActive: true, ClientID: "acme", BudgetID: "b-resp", ProviderConfigs: configs})

	t.Run("a key with Azure and OpenAI always reaches OpenAI", func(t *testing.T) {
		for _, model := range []string{"", `"model":null,`, `"model":"omni-moderation-latest",`, `"model":"openai/omni-moderation-latest",`} {
			for range 5 {
				status, _, body := gw.do(t, http.MethodPost, "/openai/v1/moderations", key, "", "{"+model+`"input":["a","b"]}`)
				require.Equal(t, http.StatusOK, status, string(body))
				assert.Equal(t, upstreamModeration, string(body))
				_, path, _, _, sent := gw.up.last()
				assert.Equal(t, "/v1/moderations", path)
				assert.JSONEq(t, `{"model":"omni-moderation-latest","input":["a","b"]}`, string(sent))
				c := gw.hook.next(t)
				assert.Equal(t, kinds.ModerationRequest, c.kind)
				assert.Zero(t, c.cost)
			}
		}
	})

	t.Run("azure does not serve it", func(t *testing.T) {
		status, _, body := gw.do(t, http.MethodPost, "/openai/v1/moderations", key, "", `{"model":"azure/omni-moderation-latest","input":"a"}`)
		assert.Equal(t, http.StatusBadRequest, status)
		assert.Contains(t, string(body), "moderation is not supported for provider azure")
		assert.Equal(t, errs.CodeInvalidParameter, gw.hook.next(t).errCode)
	})

	t.Run("a key without OpenAI", func(t *testing.T) {
		status, _, _ := gw.do(t, http.MethodPost, "/openai/v1/moderations", gw.azureKey, "", `{"input":"a"}`)
		assert.Equal(t, http.StatusForbidden, status)
	})
}
