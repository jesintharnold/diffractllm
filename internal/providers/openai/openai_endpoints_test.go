package openai_test

// End-to-end tests for every endpoint the OpenAI provider serves: each call goes through the real transport to a
// fake OpenAI that records the request, so a test checks both what goes on the wire (method, path, query, auth,
// body) and what the provider makes of OpenAI's answer (usage, tool calls, stream events, errors).

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bytedance/sonic"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"diffractllm/internal/config"
	"diffractllm/internal/core/errs"
	"diffractllm/internal/core/kinds"
	"diffractllm/internal/core/reqctx"
	"diffractllm/internal/credential"
	"diffractllm/internal/providers/openai"
	"diffractllm/internal/transport"
)

// ---------- a fake OpenAI ----------

type openAICall struct {
	method, path, query, auth, accept string
	body                              map[string]any
}

type fakeOpenAI struct {
	t       *testing.T
	srv     *httptest.Server
	mu      sync.Mutex
	calls   []openAICall
	status  int
	errBody string
}

const (
	oaChat = `{"id":"chatcmpl-oa","object":"chat.completion","created":1,"model":"gpt-4o-2024-08-06","choices":[{"index":0,` +
		`"message":{"role":"assistant","content":null,"tool_calls":[{"id":"call_a","type":"function","function":{"name":"get_weather","arguments":"{\"city\":\"Paris\"}"}},` +
		`{"id":"call_b","type":"function","function":{"name":"get_weather","arguments":"{\"city\":\"Tokyo\"}"}}]},"finish_reason":"tool_calls"}],` +
		`"usage":{"prompt_tokens":20,"completion_tokens":11,"total_tokens":31,"prompt_tokens_details":{"cached_tokens":4},"completion_tokens_details":{"reasoning_tokens":3}}}`
	oaChatStream = `data: {"id":"chatcmpl-s","object":"chat.completion.chunk","created":1,"model":"gpt-4o","choices":[{"index":0,"delta":{"role":"assistant","tool_calls":[{"index":0,"id":"call_s","type":"function","function":{"name":"get_weather","arguments":""}}]}}]}` + "\n\n" +
		`data: {"id":"chatcmpl-s","object":"chat.completion.chunk","created":1,"model":"gpt-4o","choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"function":{"arguments":"{\"city\":\"Rome\"}"}}]}}]}` + "\n\n" +
		`data: {"id":"chatcmpl-s","object":"chat.completion.chunk","created":1,"model":"gpt-4o","choices":[{"index":0,"delta":{},"finish_reason":"tool_calls"}]}` + "\n\n" +
		`data: {"id":"chatcmpl-s","object":"chat.completion.chunk","created":1,"model":"gpt-4o","choices":[],"usage":{"prompt_tokens":9,"completion_tokens":6,"total_tokens":15}}` + "\n\n" +
		"data: [DONE]\n\n"
	oaResponse = `{"id":"resp_oa1","object":"response","model":"gpt-4o","status":"completed","output":[` +
		`{"type":"web_search_call","id":"ws_1","status":"completed","action":{"type":"search","query":"paris"}},` +
		`{"type":"function_call","id":"fc_1","status":"completed","call_id":"call_1","name":"get_weather","arguments":"{}"},` +
		`{"type":"message","id":"msg_1","role":"assistant","content":[{"type":"output_text","text":"Paris."}]}],` +
		`"usage":{"input_tokens":100,"input_tokens_details":{"cached_tokens":10},"output_tokens":50,"output_tokens_details":{"reasoning_tokens":5},"total_tokens":150}}`
	oaResponseStream = "event: response.created\n" +
		`data: {"type":"response.created","sequence_number":0,"response":{"id":"resp_s","status":"in_progress"}}` + "\n\n" +
		"event: response.output_text.delta\n" +
		`data: {"type":"response.output_text.delta","sequence_number":1,"item_id":"msg_1","delta":"Hi"}` + "\n\n" +
		"event: response.completed\n" +
		`data: {"type":"response.completed","sequence_number":2,"response":{"id":"resp_s","status":"completed","usage":{"input_tokens":7,"output_tokens":3,"total_tokens":10}}}` + "\n\n"
	oaInputTokens = `{"object":"response.input_tokens","input_tokens":7}`
	oaCompact     = `{"id":"resp_cmp","object":"response.compaction","output":[],"usage":{"input_tokens":30,"output_tokens":4,"total_tokens":34}}`
	oaRetrieve    = `{"id":"resp_oa1","object":"response","status":"completed"}`
	oaDeleted     = `{"id":"resp_oa1","object":"response","deleted":true}`
	oaItems       = `{"object":"list","data":[],"has_more":false}`
)

func newFakeOpenAI(t *testing.T) *fakeOpenAI {
	f := &fakeOpenAI{t: t}
	f.srv = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeOpenAI) serve(w http.ResponseWriter, r *http.Request) {
	raw, _ := io.ReadAll(r.Body)
	call := openAICall{method: r.Method, path: r.URL.Path, query: r.URL.RawQuery, auth: r.Header.Get("Authorization"), accept: r.Header.Get("Accept")}
	if len(raw) > 0 {
		require.NoError(f.t, sonic.Unmarshal(raw, &call.body), "the provider sent invalid JSON")
	}
	f.mu.Lock()
	f.calls = append(f.calls, call)
	status, errBody := f.status, f.errBody
	f.mu.Unlock()

	if status != 0 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, errBody)
		return
	}
	stream := call.body["stream"] == true
	answer := func(contentType, body string) {
		w.Header().Set("Content-Type", contentType)
		_, _ = io.WriteString(w, body)
	}
	switch p := r.URL.Path; {
	case p == "/v1/chat/completions" && stream:
		answer("text/event-stream", oaChatStream)
	case p == "/v1/chat/completions":
		answer("application/json", oaChat)
	case p == "/v1/responses" && stream:
		answer("text/event-stream", oaResponseStream)
	case p == "/v1/responses":
		answer("application/json", oaResponse)
	case p == "/v1/responses/input_tokens":
		answer("application/json", oaInputTokens)
	case p == "/v1/responses/compact":
		answer("application/json", oaCompact)
	case strings.HasSuffix(p, "/input_items"):
		answer("application/json", oaItems)
	case strings.HasPrefix(p, "/v1/responses/") && r.Method == http.MethodDelete:
		answer("application/json", oaDeleted)
	case strings.HasPrefix(p, "/v1/responses/"):
		answer("application/json", oaRetrieve)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func (f *fakeOpenAI) last() openAICall {
	f.mu.Lock()
	defer f.mu.Unlock()
	require.NotEmpty(f.t, f.calls, "no call reached OpenAI")
	return f.calls[len(f.calls)-1]
}

func (f *fakeOpenAI) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.calls)
}

func (f *fakeOpenAI) fail(status int, body string) {
	f.mu.Lock()
	f.status, f.errBody = status, body
	f.mu.Unlock()
}

// ---------- the provider, a credential and a request context ----------

func newProvider(t *testing.T) *openai.OpenAIProvider {
	t.Helper()
	tr := transport.NewTransport(config.UpstreamConfig{
		MaxIdleConns: 10, MaxConnsPerHost: 10, MaxIdleConnsPerHost: 10,
		IdleConnTimeout: time.Second, DialTimeout: time.Second, KeepAlive: time.Second,
		TLSHandshakeTimeout: time.Second, ResponseHeaderTimeout: 2 * time.Second,
		RequestTimeout: 3 * time.Second, StreamIdleTimeout: 2 * time.Second,
		MaxResponseBytesKB: 256, WriteBufferSize: 4096, ReadBufferSize: 4096,
	}, map[kinds.Provider]*transport.Upstream{
		kinds.ProviderOpenAI: {Provider: kinds.ProviderOpenAI, Network: transport.NetworkConfig{AllowPrivateNetwork: true}},
	})
	return openai.New(tr)
}

// openAICred maps the model "fast" to "gpt-4o-mini"; other models are sent as named.
func openAICred(endpoint string) *credential.Credential {
	return &credential.Credential{
		ID: "cred-oa", Provider: kinds.ProviderOpenAI, Name: "openai", APIKey: "sk-test", Enabled: true,
		Endpoint: endpoint + "/", AllowedModels: []string{"*"},
		Aliases: map[string]credential.Alias{"fast": {ModelID: "gpt-4o-mini"}},
	}
}

func rctxFor(kind kinds.RequestKind, model string) *reqctx.DiffractLLMContext {
	rc := reqctx.NewDiffractLLMContextPool().Acquire(context.Background(), nil, nil)
	rc.RequestKind = kind
	rc.SDKProvider = kinds.ProviderOpenAI
	rc.Modelkey = kinds.CatalogKey{Provider: kinds.ProviderOpenAI, ModelName: model, ModelType: kind.ModelType()}
	return rc
}

func chatRequest(t *testing.T, rc *reqctx.DiffractLLMContext, body string) *kinds.DiffractLLMChatCompletionRequest {
	t.Helper()
	var wire openai.OpenAIChatCompletionRequest
	require.NoError(t, sonic.Unmarshal([]byte(body), &wire))
	return wire.ToDMChatCompletionRequest(rc)
}

func responsesRequest(body string, stream bool) *kinds.DiffractLLMResponsesRequest {
	return &kinds.DiffractLLMResponsesRequest{Model: "gpt-4o", Stream: &stream, Raw: []byte(body)}
}

// ---------- Chat Completions ----------

func TestOpenAIChatCompletion(t *testing.T) {
	up, p := newFakeOpenAI(t), newProvider(t)
	rc := rctxFor(kinds.ChatRequest, "fast")
	req := chatRequest(t, rc, `{"model":"openai/fast","messages":[{"role":"system","content":"be brief"},{"role":"user","content":"weather?"}],`+
		`"tools":[{"type":"function","function":{"name":"get_weather","parameters":{"type":"object"}}}],"tool_choice":"required",`+
		`"parallel_tool_calls":true,"stop":"END","max_tokens":30,"temperature":0.2,"seed":7}`)

	res, derr := p.ChatCompletion(rc, req, openAICred(up.srv.URL))
	require.Nil(t, derr)

	call := up.last()
	assert.Equal(t, http.MethodPost, call.method)
	assert.Equal(t, "/v1/chat/completions", call.path)
	assert.Equal(t, "Bearer sk-test", call.auth)
	assert.Equal(t, "gpt-4o-mini", call.body["model"], "the alias's model")
	assert.Equal(t, "required", call.body["tool_choice"], "the string form reaches OpenAI")
	assert.EqualValues(t, 30, call.body["max_completion_tokens"])
	assert.NotContains(t, call.body, "max_tokens", "reasoning models reject max_tokens")
	assert.Equal(t, []any{"END"}, call.body["stop"])
	assert.Equal(t, true, call.body["parallel_tool_calls"])
	assert.EqualValues(t, 7, call.body["seed"])

	require.NotNil(t, res.Usage)
	assert.EqualValues(t, 20, res.Usage.InputTokens)
	assert.EqualValues(t, 4, res.Usage.CachedInputTokens)
	assert.EqualValues(t, 3, res.Usage.ReasoningTokens)
	calls := kinds.ToolInvocationsFromChat(res)
	require.Len(t, calls, 2, "parallel tool calls")
	assert.Equal(t, kinds.ToolStatusCompleted, calls[1].Status)
	assert.Equal(t, oaChat, string(res.Raw), "an OpenAI client gets OpenAI's bytes")
}

func TestOpenAIChatCompletionStream(t *testing.T) {
	up, p := newFakeOpenAI(t), newProvider(t)
	rc := rctxFor(kinds.ChatRequest, "gpt-4o")
	req := chatRequest(t, rc, `{"model":"openai/gpt-4o","messages":[{"role":"user","content":"weather in Rome?"}],"stream":true,"stream_options":{}}`)

	ch, derr := p.ChatCompletionStream(rc, req, openAICred(up.srv.URL))
	require.Nil(t, derr)
	var collector kinds.ChatToolInvocationCollector
	var usage *kinds.Usage
	var args string
	for chunk := range ch {
		require.NotEqual(t, kinds.StreamEventError, chunk.Type, "%v", chunk.Error)
		assert.NotEmpty(t, chunk.Raw, "each chunk keeps OpenAI's bytes")
		for _, c := range chunk.Choices {
			collector.Add(chunk.ID, c.Index, c.Delta.ToolCalls)
			for _, d := range c.Delta.ToolCalls {
				if d.Function != nil {
					args += d.Function.Arguments
				}
			}
			if c.FinishReason != nil {
				collector.Finish(c.Index, *c.FinishReason)
			}
		}
		if chunk.Usage != nil {
			usage = chunk.Usage
		}
	}
	assert.JSONEq(t, `{"city":"Rome"}`, args, "the arguments, across deltas")
	require.Len(t, collector.Invocations(), 1)
	assert.Equal(t, kinds.ToolStatusCompleted, collector.Invocations()[0].Status)
	require.NotNil(t, usage)
	assert.EqualValues(t, 6, usage.OutputTokens)

	call := up.last()
	assert.Equal(t, "text/event-stream", call.accept)
	opts, _ := call.body["stream_options"].(map[string]any)
	assert.Equal(t, true, opts["include_usage"], "billing needs the usage chunk")
	assert.False(t, req.IncludeUsage(), "the client's own stream_options is unchanged")
}

// ---------- Responses ----------

func TestOpenAIResponsesCreate(t *testing.T) {
	up, p := newFakeOpenAI(t), newProvider(t)
	rc := rctxFor(kinds.ResponsesRequest, "fast")

	res, derr := p.Responses(rc, responsesRequest(`{"model":"openai/fast","input":"weather?","tools":[{"type":"web_search"}],"store":true}`, false), openAICred(up.srv.URL))
	require.Nil(t, derr)

	call := up.last()
	assert.Equal(t, "/v1/responses", call.path)
	assert.Equal(t, "Bearer sk-test", call.auth)
	assert.Equal(t, "gpt-4o-mini", call.body["model"])
	assert.NotNil(t, call.body["tools"], "the rest of the body is the client's")

	assert.Equal(t, "resp_oa1", res.ID)
	require.NotNil(t, res.Usage)
	assert.EqualValues(t, 100, res.Usage.InputTokens)
	assert.EqualValues(t, 10, res.Usage.CachedInputTokens)
	assert.EqualValues(t, 5, res.Usage.ReasoningTokens)
	calls := kinds.ToolInvocationsFromItems(res.ID, res.Output)
	require.Len(t, calls, 2)
	assert.Equal(t, kinds.ToolExecutorProvider, calls[0].Executor, "web_search runs on OpenAI")
	assert.Equal(t, kinds.ToolExecutorClient, calls[1].Executor, "a function runs on the client")
}

func TestOpenAIResponsesStream(t *testing.T) {
	up, p := newFakeOpenAI(t), newProvider(t)
	rc := rctxFor(kinds.ResponsesRequest, "gpt-4o")

	events, derr := p.ResponsesStream(rc, responsesRequest(`{"model":"openai/gpt-4o","input":"hi","stream":true}`, true), openAICred(up.srv.URL))
	require.Nil(t, derr)
	var last *kinds.DiffractLLMResponsesStreamResponse
	frames := 0
	for ev := range events {
		require.Nil(t, ev.Error)
		frames++
		last = ev
	}
	assert.Equal(t, 3, frames, "every frame, deltas included, is forwarded")
	require.NotNil(t, last)
	assert.Equal(t, kinds.ResponsesStreamEventCompleted, last.Type)
	require.NotNil(t, last.Response.Usage)
	assert.EqualValues(t, 3, last.Response.Usage.OutputTokens)
	assert.Equal(t, "text/event-stream", up.last().accept)
}

func TestOpenAIResponsesInputTokensAndCompact(t *testing.T) {
	up, p := newFakeOpenAI(t), newProvider(t)
	cred := openAICred(up.srv.URL)
	body := &kinds.DiffractLLMResponsesModelRequest{Model: "fast", Raw: []byte(`{"model":"openai/fast","input":"hi"}`)}

	tokens, derr := p.ResponsesInputTokens(rctxFor(kinds.ResponsesInputTokensRequest, "fast"), body, cred)
	require.Nil(t, derr)
	assert.JSONEq(t, oaInputTokens, string(tokens.Raw))
	assert.Equal(t, "/v1/responses/input_tokens", up.last().path)
	assert.Equal(t, "gpt-4o-mini", up.last().body["model"])

	compact, derr := p.ResponsesCompact(rctxFor(kinds.ResponsesCompactRequest, "fast"), body, cred)
	require.Nil(t, derr)
	assert.Equal(t, "/v1/responses/compact", up.last().path)
	require.NotNil(t, compact.Usage)
	assert.EqualValues(t, 30, compact.Usage.InputTokens)
}

func TestOpenAIStoredResponseCalls(t *testing.T) {
	up, p := newFakeOpenAI(t), newProvider(t)
	cred := openAICred(up.srv.URL)
	obj := &kinds.DiffractLLMObjectRequest{UpstreamPathParams: map[string]string{"response_id": "resp_oa1"}, RawQuery: "include%5B%5D=file_search_call.results"}

	res, derr := p.ResponsesRetrieve(rctxFor(kinds.ResponsesRetrieveRequest, ""), obj, cred)
	require.Nil(t, derr)
	assert.Equal(t, http.MethodGet, up.last().method)
	assert.Equal(t, "/v1/responses/resp_oa1", up.last().path)
	assert.Equal(t, obj.RawQuery, up.last().query, "the client's query is forwarded as sent")
	assert.JSONEq(t, oaRetrieve, string(res.Raw))

	res, derr = p.ResponsesInputItems(rctxFor(kinds.ResponsesInputItemsRequest, ""), obj, cred)
	require.Nil(t, derr)
	assert.Equal(t, "/v1/responses/resp_oa1/input_items", up.last().path)
	assert.JSONEq(t, oaItems, string(res.Raw))

	res, derr = p.ResponsesDelete(rctxFor(kinds.ResponsesDeleteRequest, ""), obj, cred)
	require.Nil(t, derr)
	assert.Equal(t, http.MethodDelete, up.last().method)
	assert.Empty(t, up.last().query, "delete takes no query")
	assert.Nil(t, up.last().body)
	assert.JSONEq(t, oaDeleted, string(res.Raw))

	// An id with characters that need escaping stays one path segment.
	_, derr = p.ResponsesRetrieve(rctxFor(kinds.ResponsesRetrieveRequest, ""), &kinds.DiffractLLMObjectRequest{UpstreamPathParams: map[string]string{"response_id": "resp/../x"}}, cred)
	require.Nil(t, derr)
	assert.Equal(t, "/v1/responses/resp/../x", up.last().path, "the server sees the decoded id, sent escaped as one segment")
}

func TestOpenAIUpstreamErrorsPassThrough(t *testing.T) {
	up, p := newFakeOpenAI(t), newProvider(t)
	cred := openAICred(up.srv.URL)

	up.fail(http.StatusBadRequest, `{"error":{"message":"Unsupported value: 'temperature'","type":"invalid_request_error","param":"temperature","code":"unsupported_value"}}`)
	rc := rctxFor(kinds.ChatRequest, "gpt-4o")
	_, derr := p.ChatCompletion(rc, chatRequest(t, rc, `{"model":"openai/gpt-4o","messages":[{"role":"user","content":"hi"}],"temperature":0.2}`), cred)
	require.NotNil(t, derr)
	assert.Equal(t, http.StatusBadRequest, derr.StatusCode)
	assert.Contains(t, derr.Message, "temperature")

	_, derr = p.Responses(rctxFor(kinds.ResponsesRequest, "gpt-4o"), responsesRequest(`{"model":"openai/gpt-4o","input":"hi"}`, false), cred)
	require.NotNil(t, derr)
	assert.Equal(t, http.StatusBadRequest, derr.StatusCode)

	noKey := openAICred(up.srv.URL)
	noKey.APIKey = ""
	before := up.count()
	_, derr = p.Responses(rctxFor(kinds.ResponsesRequest, "gpt-4o"), responsesRequest(`{"model":"openai/gpt-4o","input":"hi"}`, false), noKey)
	require.NotNil(t, derr)
	assert.Equal(t, errs.ErrorCategoryProvider, derr.ErrorCategory)
	assert.Equal(t, before, up.count(), "no call without a key")
}
