package azure_test

// End-to-end tests for every endpoint the Azure provider serves: each call goes through the real transport to a
// fake Azure that records the request, so a test checks both what goes on the wire (method, path, query, auth,
// body) and what the provider makes of Azure's answer (usage, tool calls, stream events, errors).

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
	"diffractllm/internal/providers/azure"
	"diffractllm/internal/providers/openai"
	"diffractllm/internal/transport"
)

// ---------- a fake Azure resource ----------

type azureCall struct {
	method, path, query, apiKey, auth, accept string
	body                                      map[string]any
}

type fakeAzure struct {
	t     *testing.T
	srv   *httptest.Server
	mu    sync.Mutex
	calls []azureCall
	// status overrides the answer for every call when set, with errBody as the body.
	status  int
	errBody string
}

const (
	azChat = `{"id":"chatcmpl-az","object":"chat.completion","created":1,"model":"gpt-4.1-mini-2025-04-14","choices":[{"index":0,` +
		`"message":{"role":"assistant","content":null,"tool_calls":[{"id":"call_az","type":"function","function":{"name":"get_weather","arguments":"{\"city\":\"Paris\"}"}}]},` +
		`"finish_reason":"tool_calls","content_filter_results":{}}],"usage":{"prompt_tokens":12,"completion_tokens":7,"total_tokens":19},"prompt_filter_results":[]}`
	azChatStream = `data: {"choices":[],"created":0,"id":"","model":"","object":"","prompt_filter_results":[]}` + "\n\n" +
		`data: {"id":"chatcmpl-azs","object":"chat.completion.chunk","created":1,"model":"gpt-4.1-mini","choices":[{"index":0,"delta":{"role":"assistant","content":"hi"}}],"usage":null}` + "\n\n" +
		`data: {"id":"chatcmpl-azs","object":"chat.completion.chunk","created":1,"model":"gpt-4.1-mini","choices":[{"index":0,"delta":{},"finish_reason":"stop"}],"usage":null}` + "\n\n" +
		`data: {"id":"chatcmpl-azs","object":"chat.completion.chunk","created":1,"model":"gpt-4.1-mini","choices":[],"usage":{"prompt_tokens":9,"completion_tokens":2,"total_tokens":11}}` + "\n\n" +
		"data: [DONE]\n\n"
	azResponse = `{"id":"resp_az1","object":"response","model":"gpt-6-luna","status":"completed","output":[` +
		`{"type":"function_call","id":"fc_1","status":"completed","call_id":"call_1","name":"get_weather","arguments":"{\"city\":\"Paris\"}"},` +
		`{"type":"message","id":"msg_1","role":"assistant","content":[{"type":"output_text","text":"Paris."}]}],` +
		`"usage":{"input_tokens":40,"input_tokens_details":{"cached_tokens":8},"output_tokens":20,"output_tokens_details":{"reasoning_tokens":6},"total_tokens":60},` +
		`"content_filters":[]}`
	azResponseStream = "event: response.created\n" +
		`data: {"type":"response.created","sequence_number":0,"response":{"id":"resp_azs","status":"in_progress"}}` + "\n\n" +
		"event: response.output_item.added\n" +
		`data: {"type":"response.output_item.added","sequence_number":1,"item":{"id":"fc_1","type":"function_call","status":"in_progress","call_id":"call_1","name":"get_weather"}}` + "\n\n" +
		"event: response.output_item.done\n" +
		`data: {"type":"response.output_item.done","sequence_number":2,"item":{"id":"fc_1","type":"function_call","status":"completed","call_id":"call_1","name":"get_weather","arguments":"{}"}}` + "\n\n" +
		"event: response.completed\n" +
		`data: {"type":"response.completed","sequence_number":3,"response":{"id":"resp_azs","status":"completed","usage":{"input_tokens":10,"output_tokens":5,"total_tokens":15}}}` + "\n\n"
	azCompact   = `{"id":"resp_cmp","object":"response.compaction","output":[{"type":"compaction","id":"cmp_1"}],"usage":{"input_tokens":30,"output_tokens":4,"total_tokens":34}}`
	azRetrieve  = `{"id":"resp_az1","object":"response","status":"completed"}`
	azDeleted   = `{"id":"resp_az1","object":"response.deleted","deleted":true}`
	azItems     = `{"object":"list","data":[{"id":"msg_0","type":"message","role":"user","content":[{"type":"input_text","text":"hi"}]}],"has_more":false}`
	unsupported = `{"error":{"message":"Model not supported","type":"invalid_request_error","param":"model","code":"unsupported_model"}}`
)

func newFakeAzure(t *testing.T) *fakeAzure {
	f := &fakeAzure{t: t}
	f.srv = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeAzure) serve(w http.ResponseWriter, r *http.Request) {
	raw, _ := io.ReadAll(r.Body)
	call := azureCall{method: r.Method, path: r.URL.Path, query: r.URL.RawQuery,
		apiKey: r.Header.Get("api-key"), auth: r.Header.Get("Authorization"), accept: r.Header.Get("Accept")}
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
	case strings.HasSuffix(p, "/chat/completions") && stream:
		answer("text/event-stream", azChatStream)
	case strings.HasSuffix(p, "/chat/completions"):
		answer("application/json", azChat)
	case strings.HasSuffix(p, "/embeddings"):
		answer("application/json", `{"object":"list","data":[],"usage":{"prompt_tokens":3,"total_tokens":3}}`)
	case p == "/openai/v1/responses" && stream:
		answer("text/event-stream", azResponseStream)
	case p == "/openai/v1/responses":
		answer("application/json", azResponse)
	case p == "/openai/v1/responses/compact":
		answer("application/json", azCompact)
	case strings.HasSuffix(p, "/input_items"):
		answer("application/json", azItems)
	case strings.HasPrefix(p, "/openai/v1/responses/") && r.Method == http.MethodDelete:
		answer("application/json", azDeleted)
	case strings.HasPrefix(p, "/openai/v1/responses/"):
		answer("application/json", azRetrieve)
	default:
		w.WriteHeader(http.StatusNotFound)
		_, _ = io.WriteString(w, `{"error":{"code":"404","message":"Resource not found"}}`)
	}
}

func (f *fakeAzure) last() azureCall {
	f.mu.Lock()
	defer f.mu.Unlock()
	require.NotEmpty(f.t, f.calls, "no call reached Azure")
	return f.calls[len(f.calls)-1]
}

func (f *fakeAzure) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.calls)
}

func (f *fakeAzure) fail(status int, body string) {
	f.mu.Lock()
	f.status, f.errBody = status, body
	f.mu.Unlock()
}

// ---------- the provider, a credential and a request context ----------

func newProvider(t *testing.T) *azure.AzureProvider {
	t.Helper()
	tr := transport.NewTransport(config.UpstreamConfig{
		MaxIdleConns: 10, MaxConnsPerHost: 10, MaxIdleConnsPerHost: 10,
		IdleConnTimeout: time.Second, DialTimeout: time.Second, KeepAlive: time.Second,
		TLSHandshakeTimeout: time.Second, ResponseHeaderTimeout: 2 * time.Second,
		RequestTimeout: 3 * time.Second, StreamIdleTimeout: 2 * time.Second,
		MaxResponseBytesKB: 256, WriteBufferSize: 4096, ReadBufferSize: 4096,
	}, map[kinds.Provider]*transport.Upstream{
		kinds.ProviderAzure: {Provider: kinds.ProviderAzure, Network: transport.NetworkConfig{AllowPrivateNetwork: true}},
	})
	return azure.New(tr)
}

// azureCred is an API-key credential; "luna" maps to the deployment "luna-prod", other models are their own deployment.
func azureCred(endpoint string) *credential.Credential {
	return &credential.Credential{
		ID: "cred-az", Provider: kinds.ProviderAzure, Name: "foundry", APIKey: "az-key", Enabled: true,
		Endpoint: endpoint + "/", AllowedModels: []string{"*"},
		Settings: credential.CredentialSettings{Azure: &credential.AzureSettings{AuthMode: credential.AzureAuthKeyMode}},
		Aliases:  map[string]credential.Alias{"luna": {ModelID: "luna-prod"}},
	}
}

func rctxFor(kind kinds.RequestKind, model string) *reqctx.DiffractLLMContext {
	rc := reqctx.NewDiffractLLMContextPool().Acquire(context.Background(), nil, nil)
	rc.RequestKind = kind
	rc.SDKProvider = kinds.ProviderOpenAI
	rc.Modelkey = kinds.CatalogKey{Provider: kinds.ProviderAzure, ModelName: model, ModelType: kind.ModelType()}
	return rc
}

// chatRequest decodes an OpenAI chat body the way the gateway does.
func chatRequest(t *testing.T, rc *reqctx.DiffractLLMContext, body string) *kinds.DiffractLLMChatCompletionRequest {
	t.Helper()
	var wire openai.OpenAIChatCompletionRequest
	require.NoError(t, sonic.Unmarshal([]byte(body), &wire))
	return wire.ToDMChatCompletionRequest(rc)
}

func responsesRequest(body string, stream bool) *kinds.DiffractLLMResponsesRequest {
	return &kinds.DiffractLLMResponsesRequest{Model: "luna", Stream: &stream, Raw: []byte(body)}
}

// ---------- Chat Completions ----------

func TestAzureChatCompletionUsesTheV1RouteAndTheDeployment(t *testing.T) {
	az, p := newFakeAzure(t), newProvider(t)
	rc := rctxFor(kinds.ChatRequest, "luna")
	req := chatRequest(t, rc, `{"model":"azure/luna","messages":[{"role":"user","content":"weather?"}],"tool_choice":"auto","max_tokens":20}`)

	res, derr := p.ChatCompletion(rc, req, azureCred(az.srv.URL))
	require.Nil(t, derr)

	call := az.last()
	assert.Equal(t, http.MethodPost, call.method)
	assert.Equal(t, "/openai/v1/chat/completions", call.path, "the v1 route, endpoint's trailing slash dropped")
	assert.Equal(t, "az-key", call.apiKey)
	assert.Empty(t, call.auth, "api-key auth sends no bearer token")
	assert.Equal(t, "luna-prod", call.body["model"], "the alias's deployment")
	assert.Equal(t, "auto", call.body["tool_choice"], "the string form reaches Azure")
	assert.EqualValues(t, 20, call.body["max_completion_tokens"])

	assert.Equal(t, "luna-prod", rc.UpstreamModel)
	require.NotNil(t, res.Usage)
	assert.EqualValues(t, 12, res.Usage.InputTokens)
	assert.EqualValues(t, 7, res.Usage.OutputTokens)
	require.Len(t, kinds.ToolInvocationsFromChat(res), 1)
	assert.Contains(t, string(res.Raw), "prompt_filter_results", "an OpenAI client gets Azure's own bytes")
}

func TestAzureChatCompletionDeploymentRouteStyle(t *testing.T) {
	az, p := newFakeAzure(t), newProvider(t)
	cred := azureCred(az.srv.URL)
	cred.Aliases["legacy"] = credential.Alias{ModelID: "legacy-dep", RouteStyle: credential.AzureRouteDeployment, APIVersion: "2024-10-21"}
	rc := rctxFor(kinds.ChatRequest, "legacy")

	_, derr := p.ChatCompletion(rc, chatRequest(t, rc, `{"model":"azure/legacy","messages":[{"role":"user","content":"hi"}]}`), cred)
	require.Nil(t, derr)
	call := az.last()
	assert.Equal(t, "/openai/deployments/legacy-dep/chat/completions", call.path)
	assert.Equal(t, "api-version=2024-10-21", call.query)
}

func TestAzureEmbeddingsDeploymentRouteStyle(t *testing.T) {
	az, p := newFakeAzure(t), newProvider(t)
	cred := azureCred(az.srv.URL)
	cred.Aliases["legacy"] = credential.Alias{ModelID: "legacy-dep", RouteStyle: credential.AzureRouteDeployment, APIVersion: "2024-10-21"}

	res, derr := p.Embeddings(rctxFor(kinds.EmbeddingRequest, "legacy"), &kinds.DiffractLLMEmbeddingRequest{Raw: []byte(`{"model":"azure/legacy","input":"hi"}`)}, cred)
	require.Nil(t, derr)
	call := az.last()
	assert.Equal(t, "/openai/deployments/legacy-dep/embeddings", call.path)
	assert.Equal(t, "api-version=2024-10-21", call.query)
	assert.EqualValues(t, 3, res.Usage.InputTokens)
}

func TestAzureChatCompletionStream(t *testing.T) {
	az, p := newFakeAzure(t), newProvider(t)
	rc := rctxFor(kinds.ChatRequest, "luna")
	req := chatRequest(t, rc, `{"model":"azure/luna","messages":[{"role":"user","content":"hi"}],"stream":true}`)

	ch, derr := p.ChatCompletionStream(rc, req, azureCred(az.srv.URL))
	require.Nil(t, derr)
	var text string
	var usage *kinds.Usage
	for chunk := range ch {
		require.NotEqual(t, kinds.StreamEventError, chunk.Type, "%v", chunk.Error)
		for _, c := range chunk.Choices {
			if c.Delta.Content != nil {
				text += *c.Delta.Content
			}
		}
		if chunk.Usage != nil {
			usage = chunk.Usage
		}
	}
	assert.Equal(t, "hi", text, "Azure's empty prompt-filter frame is skipped")
	require.NotNil(t, usage)
	assert.EqualValues(t, 2, usage.OutputTokens)

	call := az.last()
	assert.Equal(t, "text/event-stream", call.accept)
	opts, _ := call.body["stream_options"].(map[string]any)
	assert.Equal(t, true, opts["include_usage"], "billing needs the usage chunk")
	assert.False(t, req.IncludeUsage(), "the client's own request is unchanged")
}

// A Claude model on Azure speaks the Anthropic protocol, which the provider does not serve yet: a 400, not a 500.
func TestAzureAnthropicProtocolIsAClientError(t *testing.T) {
	az, p := newFakeAzure(t), newProvider(t)
	cred := azureCred(az.srv.URL)

	rc := rctxFor(kinds.ChatRequest, "claude-sonnet-5-5")
	_, derr := p.ChatCompletion(rc, chatRequest(t, rc, `{"model":"azure/claude-sonnet-5-5","messages":[{"role":"user","content":"hi"}]}`), cred)
	require.NotNil(t, derr)
	assert.Equal(t, http.StatusBadRequest, derr.StatusCode, "chat")

	rc = rctxFor(kinds.ResponsesRequest, "claude-sonnet-5-5")
	_, derr = p.Responses(rc, responsesRequest(`{"model":"azure/claude-sonnet-5-5","input":"hi"}`, false), cred)
	require.NotNil(t, derr)
	assert.Equal(t, http.StatusBadRequest, derr.StatusCode, "responses")
	assert.Zero(t, az.count(), "nothing reached Azure")
}

// ---------- Responses ----------

func TestAzureResponsesCreate(t *testing.T) {
	az, p := newFakeAzure(t), newProvider(t)
	rc := rctxFor(kinds.ResponsesRequest, "luna")

	res, derr := p.Responses(rc, responsesRequest(`{"model":"azure/luna","input":"weather?","max_output_tokens":64,"store":true}`, false), azureCred(az.srv.URL))
	require.Nil(t, derr)

	call := az.last()
	assert.Equal(t, http.MethodPost, call.method)
	assert.Equal(t, "/openai/v1/responses", call.path)
	assert.Empty(t, call.query, "no api-version on the v1 route")
	assert.Equal(t, "az-key", call.apiKey)
	assert.Equal(t, "luna-prod", call.body["model"], "the deployment replaces the client's model")
	assert.EqualValues(t, 64, call.body["max_output_tokens"], "the rest of the body is the client's")
	assert.Equal(t, true, call.body["store"])

	assert.Equal(t, "resp_az1", res.ID)
	assert.Equal(t, "luna-prod", rc.UpstreamModel)
	require.NotNil(t, res.Usage)
	assert.EqualValues(t, 40, res.Usage.InputTokens)
	assert.EqualValues(t, 8, res.Usage.CachedInputTokens)
	assert.EqualValues(t, 6, res.Usage.ReasoningTokens)
	calls := kinds.ToolInvocationsFromItems(res.ID, res.Output)
	require.Len(t, calls, 1)
	assert.Equal(t, "get_weather", calls[0].Name)
	assert.Contains(t, string(res.Raw), "content_filters", "Azure's extension field reaches the client")
}

func TestAzureResponsesStream(t *testing.T) {
	az, p := newFakeAzure(t), newProvider(t)
	rc := rctxFor(kinds.ResponsesRequest, "luna")

	events, derr := p.ResponsesStream(rc, responsesRequest(`{"model":"azure/luna","input":"hi","stream":true}`, true), azureCred(az.srv.URL))
	require.Nil(t, derr)
	var types []kinds.ResponsesStreamEventType
	var done *kinds.DiffractLLMResponsesResponse
	for ev := range events {
		require.Nil(t, ev.Error)
		types = append(types, ev.Type)
		assert.NotEmpty(t, ev.Raw, "each frame is forwarded as Azure sent it")
		if ev.Type == kinds.ResponsesStreamEventCompleted {
			done = ev.Response
		}
	}
	assert.Equal(t, []kinds.ResponsesStreamEventType{kinds.ResponsesStreamEventCreated, kinds.ResponsesStreamEventOutputItemAdded,
		kinds.ResponsesStreamEventOutputItemDone, kinds.ResponsesStreamEventCompleted}, types)
	require.NotNil(t, done)
	require.NotNil(t, done.Usage)
	assert.EqualValues(t, 5, done.Usage.OutputTokens)

	call := az.last()
	assert.Equal(t, "/openai/v1/responses", call.path)
	assert.Equal(t, "text/event-stream", call.accept)
}

func TestAzureResponsesCompact(t *testing.T) {
	az, p := newFakeAzure(t), newProvider(t)
	rc := rctxFor(kinds.ResponsesCompactRequest, "luna")

	res, derr := p.ResponsesCompact(rc, &kinds.DiffractLLMResponsesModelRequest{Model: "luna", Raw: []byte(`{"model":"azure/luna","input":[{"role":"user","content":"hi"}]}`)}, azureCred(az.srv.URL))
	require.Nil(t, derr)
	assert.Equal(t, "/openai/v1/responses/compact", az.last().path)
	assert.Equal(t, "luna-prod", az.last().body["model"])
	require.NotNil(t, res.Usage)
	assert.EqualValues(t, 30, res.Usage.InputTokens)
}

// Retrieve, delete and input items carry no body: the response id and the client's query go into the URL.
func TestAzureStoredResponseCalls(t *testing.T) {
	az, p := newFakeAzure(t), newProvider(t)
	cred := azureCred(az.srv.URL)
	obj := &kinds.DiffractLLMObjectRequest{UpstreamPathParams: map[string]string{"response_id": "resp_az1"}, RawQuery: "include%5B%5D=reasoning.encrypted_content"}

	for _, tc := range []struct {
		name, method, path, query, want string
		call                            func(*reqctx.DiffractLLMContext) (*kinds.DiffractLLMResponsesPassthrough, *errs.DiffractLLMError)
		kind                            kinds.RequestKind
	}{
		{"retrieve", http.MethodGet, "/openai/v1/responses/resp_az1", obj.RawQuery, azRetrieve,
			func(rc *reqctx.DiffractLLMContext) (*kinds.DiffractLLMResponsesPassthrough, *errs.DiffractLLMError) {
				return p.ResponsesRetrieve(rc, obj, cred)
			}, kinds.ResponsesRetrieveRequest},
		{"input items", http.MethodGet, "/openai/v1/responses/resp_az1/input_items", obj.RawQuery, azItems,
			func(rc *reqctx.DiffractLLMContext) (*kinds.DiffractLLMResponsesPassthrough, *errs.DiffractLLMError) {
				return p.ResponsesInputItems(rc, obj, cred)
			}, kinds.ResponsesInputItemsRequest},
		{"delete", http.MethodDelete, "/openai/v1/responses/resp_az1", "", azDeleted,
			func(rc *reqctx.DiffractLLMContext) (*kinds.DiffractLLMResponsesPassthrough, *errs.DiffractLLMError) {
				return p.ResponsesDelete(rc, obj, cred)
			}, kinds.ResponsesDeleteRequest},
	} {
		res, derr := tc.call(rctxFor(tc.kind, ""))
		require.Nil(t, derr, tc.name)
		call := az.last()
		assert.Equal(t, tc.method, call.method, tc.name)
		assert.Equal(t, tc.path, call.path, tc.name)
		assert.Equal(t, tc.query, call.query, tc.name)
		assert.Equal(t, "az-key", call.apiKey, tc.name)
		assert.Nil(t, call.body, "%s sends no body", tc.name)
		assert.JSONEq(t, tc.want, string(res.Raw), "%s: the client gets Azure's bytes", tc.name)
	}
}

// Azure answers input_tokens with "This model is not supported by Responses API" for models whose create works,
// so the gateway refuses it itself.
func TestAzureResponsesInputTokensIsRefused(t *testing.T) {
	az, p := newFakeAzure(t), newProvider(t)
	rc := rctxFor(kinds.ResponsesInputTokensRequest, "luna")

	_, derr := p.ResponsesInputTokens(rc, &kinds.DiffractLLMResponsesModelRequest{Model: "luna", Raw: []byte(`{"model":"azure/luna","input":"hi"}`)}, azureCred(az.srv.URL))
	require.NotNil(t, derr)
	assert.Equal(t, http.StatusBadRequest, derr.StatusCode)
	assert.Contains(t, derr.Message, "not supported for provider azure")
	assert.Zero(t, az.count(), "nothing reached Azure")
}

// Azure's own refusal (a deployment without Responses, a bad key) reaches the caller with Azure's status and message.
func TestAzureResponsesUpstreamErrorsPassThrough(t *testing.T) {
	az, p := newFakeAzure(t), newProvider(t)
	cred := azureCred(az.srv.URL)

	az.fail(http.StatusBadRequest, unsupported)
	_, derr := p.Responses(rctxFor(kinds.ResponsesRequest, "luna"), responsesRequest(`{"model":"azure/luna","input":"hi"}`, false), cred)
	require.NotNil(t, derr)
	assert.Equal(t, http.StatusBadRequest, derr.StatusCode)
	assert.Contains(t, derr.Message, "Model not supported")

	az.fail(http.StatusUnauthorized, `{"error":{"code":"401","message":"Access denied due to invalid subscription key."}}`)
	_, derr = p.Responses(rctxFor(kinds.ResponsesRequest, "luna"), responsesRequest(`{"model":"azure/luna","input":"hi"}`, false), cred)
	require.NotNil(t, derr)
	assert.NotEqual(t, http.StatusOK, derr.StatusCode)
	assert.Equal(t, errs.ErrorCategoryProvider, derr.ErrorCategory, "a key problem upstream is not the client's 400")
}

func TestAzureResponsesNeedAzureSettingsAndAnEndpoint(t *testing.T) {
	p := newProvider(t)
	rc := rctxFor(kinds.ResponsesRequest, "luna")
	req := responsesRequest(`{"model":"azure/luna","input":"hi"}`, false)

	noSettings := azureCred("http://127.0.0.1:1")
	noSettings.Settings.Azure = nil
	_, derr := p.Responses(rc, req, noSettings)
	require.NotNil(t, derr)
	assert.Equal(t, http.StatusInternalServerError, derr.StatusCode)

	noEndpoint := azureCred("")
	noEndpoint.Endpoint = ""
	_, derr = p.Responses(rc, req, noEndpoint)
	require.NotNil(t, derr)
	assert.Equal(t, http.StatusInternalServerError, derr.StatusCode)

	noKey := azureCred("http://127.0.0.1:1")
	noKey.APIKey = ""
	_, derr = p.Responses(rc, req, noKey)
	require.NotNil(t, derr)
	assert.Equal(t, errs.ErrorCategoryProvider, derr.ErrorCategory, "a missing key is an upstream auth error")
}
