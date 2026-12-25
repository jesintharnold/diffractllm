package server

import (
	"bytes"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"diffractllm/internal/core/kinds"
	"diffractllm/internal/core/reqctx"
)

// sse joins data frames the way an OpenAI stream sends them, ending with [DONE].
func sse(frames ...string) string {
	var b strings.Builder
	for _, f := range frames {
		b.WriteString("data: " + f + "\n\n")
	}
	b.WriteString("data: [DONE]\n\n")
	return b.String()
}

const (
	chunkText   = `{"id":"chatcmpl-s","object":"chat.completion.chunk","created":1,"model":"gpt-4o","choices":[{"index":0,"delta":{"role":"assistant","content":"hi"}}]}`
	chunkStop   = `{"id":"chatcmpl-s","object":"chat.completion.chunk","created":1,"model":"gpt-4o","choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}`
	chunkUsage  = `{"id":"chatcmpl-s","object":"chat.completion.chunk","created":1,"model":"gpt-4o","choices":[],"usage":{"prompt_tokens":5,"completion_tokens":3,"total_tokens":8}}`
	chunkToolA  = `{"id":"chatcmpl-s","object":"chat.completion.chunk","created":1,"model":"gpt-4o","choices":[{"index":0,"delta":{"role":"assistant","tool_calls":[{"index":0,"id":"call_1","type":"function","function":{"name":"get_weather","arguments":""}}]}}]}`
	chunkToolB  = `{"id":"chatcmpl-s","object":"chat.completion.chunk","created":1,"model":"gpt-4o","choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"function":{"arguments":"{\"ci"}}]}}]}`
	chunkFinish = `{"id":"chatcmpl-s","object":"chat.completion.chunk","created":1,"model":"gpt-4o","choices":[{"index":0,"delta":{},"finish_reason":"%s"}]}`
)

const chatPath = "/openai/v1/chat/completions"

// OpenAI allows tool_choice as a string; the gateway must accept it and send the provider the same form.
func TestChatToolChoiceStringReachesTheUpstream(t *testing.T) {
	gw := newResponsesGateway(t)

	for _, mode := range []string{"auto", "none", "required"} {
		code, _, body := gw.do(t, http.MethodPost, chatPath, gw.key, "",
			`{"model":"openai/gpt-4o","messages":[{"role":"user","content":"weather?"}],"tool_choice":"`+mode+`"}`)
		require.Equal(t, http.StatusOK, code, "%s: %s", mode, body)
		_, _, _, _, sent := gw.up.last()
		assert.Contains(t, string(sent), `"tool_choice":"`+mode+`"`, "the provider gets the string form")
		gw.hook.next(t)
	}

	code, _, body := gw.do(t, http.MethodPost, chatPath, gw.key, "",
		`{"model":"openai/gpt-4o","messages":[{"role":"user","content":"hi"}],"tool_choice":"sometimes"}`)
	assert.Equal(t, http.StatusBadRequest, code, string(body))
}

// The gateway always asks the provider for usage, to bill; the client gets the usage chunk only when it asked.
func TestChatStreamSendsTheUsageChunkOnlyWhenTheClientAsked(t *testing.T) {
	gw := newResponsesGateway(t)
	gw.up.setStream(sse(chunkText, chunkStop, chunkUsage))

	for _, tc := range []struct {
		name, options string
		wantUsage     bool
	}{
		{"not asked", ``, false},
		{"asked", `,"stream_options":{"include_usage":true}`, true},
	} {
		code, _, body := gw.do(t, http.MethodPost, chatPath, gw.key, "",
			`{"model":"openai/gpt-4o","messages":[{"role":"user","content":"hi"}],"stream":true`+tc.options+`}`)
		require.Equal(t, http.StatusOK, code, tc.name)
		assert.Equal(t, tc.wantUsage, bytes.Contains(body, []byte(`"choices":[]`)), "%s: %s", tc.name, body)
		assert.Contains(t, string(body), "data: [DONE]", tc.name)

		got := gw.hook.next(t)
		require.NotNil(t, got.usage, "%s: usage is read for billing either way", tc.name)
		assert.EqualValues(t, 3, got.usage.OutputTokens, tc.name)
		assert.Positive(t, got.cost, "%s: the call is billed either way", tc.name)
	}
}

// A streamed tool call is complete only when its choice finishes normally.
func TestChatStreamToolCallStatusFollowsTheFinishReason(t *testing.T) {
	gw := newResponsesGateway(t)

	for _, tc := range []struct {
		finish, want string
	}{
		{"tool_calls", kinds.ToolStatusCompleted},
		{"length", kinds.ToolStatusIncomplete},
	} {
		gw.up.setStream(sse(chunkToolA, chunkToolB, strings.Replace(chunkFinish, "%s", tc.finish, 1), chunkUsage))
		code, _, body := gw.do(t, http.MethodPost, chatPath, gw.key, "",
			`{"model":"openai/gpt-4o","messages":[{"role":"user","content":"weather?"}],"stream":true}`)
		require.Equal(t, http.StatusOK, code, string(body))

		got := gw.hook.next(t)
		require.Len(t, got.tools, 1, tc.finish)
		assert.Equal(t, "get_weather", got.tools[0].Name)
		assert.Equal(t, "call_1", got.tools[0].CallID)
		assert.Equal(t, tc.want, got.tools[0].Status, "finish_reason %s", tc.finish)
	}
}

// Streamed or not, the answer names its credential and the request records why the model stopped.
func TestChatReturnsTheServedCredential(t *testing.T) {
	gw := newResponsesGateway(t)
	gw.up.setStream(sse(chunkText, chunkStop, chunkUsage))

	for body, finish := range map[string]kinds.FinishReason{
		`{"model":"openai/gpt-4o","messages":[{"role":"user","content":"hi"}]}`:               kinds.FinishToolCalls,
		`{"model":"openai/gpt-4o","messages":[{"role":"user","content":"hi"}],"stream":true}`: kinds.FinishStop,
	} {
		code, header, out := gw.do(t, http.MethodPost, chatPath, gw.key, "", body)
		require.Equal(t, http.StatusOK, code, string(out))
		assert.Contains(t, []string{"cred-a", "cred-b"}, header.Get(reqctx.HeaderCredentialID), body)
		assert.Equal(t, finish, gw.hook.next(t).finish, body)
	}
}
