package server

import (
	"bytes"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"diffractllm/internal/core/errs"
	"diffractllm/internal/core/kinds"
)

const (
	upstreamRerankV4 = `{"results":[{"index":1,"relevance_score":0.9}],"id":"r1","meta":{"api_version":{"version":"2"},"billed_units":{"search_units":2}}}`
	upstreamRerankV5 = `{"results":[{"index":0,"relevance_score":0.7}],"id":"r2","meta":{"billed_units":{"input_tokens":1000}}}`
	upstreamNoUnits  = `{"results":[],"id":"r3"}`
)

func serveRerank(w http.ResponseWriter, body []byte) {
	switch {
	case bytes.Contains(body, []byte(`"documents":[]`)):
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, `{"id":"e1","message":"documents must not be empty"}`)
	case bytes.Contains(body, []byte("no units")):
		_, _ = io.WriteString(w, upstreamNoUnits)
	case bytes.Contains(body, []byte("rerank-v5")):
		_, _ = io.WriteString(w, upstreamRerankV5)
	default:
		_, _ = io.WriteString(w, upstreamRerankV4)
	}
}

func TestRerank(t *testing.T) {
	gw := newResponsesGateway(t)
	post := func(key, path, body string) (int, string, captured) {
		status, _, out := gw.do(t, http.MethodPost, path, key, "", body)
		return status, string(out), gw.hook.next(t)
	}

	t.Run("per query", func(t *testing.T) {
		for _, path := range []string{"/openai/v1/rerank", "/openai/rerank"} {
			status, body, c := post(gw.azureKey, path, `{"model":"azure/cohere-rerank-v4.0-pro","query":"q","documents":["a","b"],"top_n":1}`)
			require.Equal(t, http.StatusOK, status, body)
			assert.Equal(t, upstreamRerankV4, body, "the client gets the provider's bytes")
			_, upPath, _, auth, sent := gw.up.last()
			assert.Equal(t, "/providers/cohere/v2/rerank", upPath)
			assert.Equal(t, "sk-cred-az", auth)
			assert.JSONEq(t, `{"model":"cohere-rerank-v4.0-pro","query":"q","documents":["a","b"],"top_n":1}`, string(sent))
			assert.Equal(t, kinds.RerankRequest, c.kind)
			assert.InDelta(t, 2*0.0025, c.cost, 1e-12)
			assert.InDelta(t, c.cost, costLinesTotal(t, c.pricing, c.usage), 1e-12)
		}
	})

	t.Run("per token", func(t *testing.T) {
		status, body, c := post(gw.azureKey, "/openai/v1/rerank", `{"model":"azure/cohere-rerank-v5-pro","query":"q","documents":["a"]}`)
		require.Equal(t, http.StatusOK, status, body)
		assert.EqualValues(t, 1000, c.usage.InputTokens)
		assert.InDelta(t, 0.00005, c.cost, 1e-12)
	})

	t.Run("no billed units", func(t *testing.T) {
		status, body, c := post(gw.azureKey, "/openai/v1/rerank", `{"model":"azure/cohere-rerank-v4.0-pro","query":"no units","documents":["a"]}`)
		assert.Equal(t, http.StatusOK, status)
		assert.Equal(t, upstreamNoUnits, body)
		assert.Nil(t, c.usage)
		assert.Zero(t, c.cost)
	})

	t.Run("errors", func(t *testing.T) {
		status, body, c := post(gw.azureKey, "/openai/v1/rerank", `{"model":"azure/cohere-rerank-v4.0-pro","query":"q","documents":[]}`)
		assert.Equal(t, http.StatusBadRequest, status)
		assert.Contains(t, body, `"message":"documents must not be empty"`, "Cohere's own text, not its JSON")
		assert.Zero(t, c.cost)

		status, _, c = post(gw.azureKey, "/openai/v1/rerank", `{"query":"q","documents":["a"]}`)
		assert.Equal(t, http.StatusBadRequest, status)
		assert.Equal(t, errs.CodeMissingParameter, c.errCode)

		status, body, _ = post(gw.key, "/openai/v1/rerank", `{"model":"openai/gpt-rerank","query":"q","documents":["a"]}`)
		assert.Equal(t, http.StatusBadRequest, status)
		assert.Contains(t, body, "rerank is not supported for provider openai")
	})
}
