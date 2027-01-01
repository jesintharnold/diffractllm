package server

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"diffractllm/internal/core/errs"
	"diffractllm/internal/core/kinds"
)

const upstreamEmbeddings = `{"object":"list","data":[{"object":"embedding","index":0,"embedding":[0.1,-0.2]}],"model":"text-embedding-3-small","usage":{"prompt_tokens":1000,"total_tokens":1000}}`

func TestEmbeddings(t *testing.T) {
	gw := newResponsesGateway(t)
	post := func(path, key, body string) (int, string, captured) {
		status, _, out := gw.do(t, http.MethodPost, path, key, "", body)
		return status, string(out), gw.hook.next(t)
	}

	t.Run("openai", func(t *testing.T) {
		for _, path := range []string{"/openai/v1/embeddings", "/openai/embeddings"} {
			status, body, c := post(path, gw.key, `{"model":"openai/text-embedding-3-small","input":["encrypted_content","b"],"dimensions":2,"encoding_format":"base64"}`)
			require.Equal(t, http.StatusOK, status, body)
			assert.Equal(t, upstreamEmbeddings, body, "the client gets the provider's bytes")
			_, upPath, _, auth, sent := gw.up.last()
			assert.Equal(t, "/v1/embeddings", upPath)
			assert.Contains(t, auth, "Bearer sk-cred-")
			assert.JSONEq(t, `{"model":"text-embedding-3-small","input":["encrypted_content","b"],"dimensions":2,"encoding_format":"base64"}`, string(sent))
			assert.Equal(t, kinds.EmbeddingRequest, c.kind)
			assert.EqualValues(t, 1000, c.usage.InputTokens)
			assert.InDelta(t, 0.00002, c.cost, 1e-12)
			assert.InDelta(t, c.cost, costLinesTotal(t, c.pricing, c.usage), 1e-12)
		}
	})

	t.Run("azure", func(t *testing.T) {
		const body = `{"model":"azure/text-embedding-3-small","input":"a"}`
		status, out, c := post("/openai/v1/embeddings", gw.azureKey, body)
		require.Equal(t, http.StatusOK, status, out)
		_, path, _, auth, _ := gw.up.last()
		assert.Equal(t, "/openai/v1/embeddings", path)
		assert.Equal(t, "sk-cred-az", auth)
		assert.InDelta(t, 0.00002, c.cost, 1e-12)
	})

	t.Run("errors", func(t *testing.T) {
		for body, want := range map[string]errs.ErrorCode{
			`{"model":"openai/no-such-model","input":"a"}`: errs.CodeInvalidParameter,
			`{"input":"a"}`: errs.CodeMissingParameter,
		} {
			status, _, c := post("/openai/v1/embeddings", gw.key, body)
			assert.Equal(t, http.StatusBadRequest, status, body)
			assert.Equal(t, want, c.errCode, body)
		}
		gw.up.fail("sk-cred-az", http.StatusTooManyRequests)
		defer gw.up.fail("", 0)
		status, body, c := post("/openai/v1/embeddings", gw.azureKey, `{"model":"azure/text-embedding-3-small","input":"a"}`)
		assert.Equal(t, http.StatusTooManyRequests, status)
		assert.Contains(t, body, "upstream refused")
		assert.Zero(t, c.cost)
	})

	t.Run("no usage", func(t *testing.T) {
		const noUsage = `{"object":"list","data":[]}`
		gw.up.mu.Lock()
		gw.up.embeddings = noUsage
		gw.up.mu.Unlock()
		status, body, c := post("/openai/v1/embeddings", gw.key, `{"model":"openai/text-embedding-3-small","input":"a"}`)
		assert.Equal(t, http.StatusOK, status)
		assert.Equal(t, noUsage, body)
		assert.Nil(t, c.usage)
		assert.Zero(t, c.cost)
	})
}
