package server

import (
	"bytes"
	"cmp"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bytedance/sonic"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"diffractllm/internal/catalog"
	"diffractllm/internal/config"
	"diffractllm/internal/core/errs"
	"diffractllm/internal/core/hooks"
	"diffractllm/internal/core/kinds"
	"diffractllm/internal/core/reqctx"
	"diffractllm/internal/credential"
	"diffractllm/internal/engine/providerplane"
	"diffractllm/internal/engine/selection"
	"diffractllm/internal/governance"
	"diffractllm/internal/governance/budget"
	govhooks "diffractllm/internal/governance/hooks"
	"diffractllm/internal/governance/sealedid"
	"diffractllm/internal/governance/vkey"
	"diffractllm/internal/providers"
	"diffractllm/internal/providers/azure"
	"diffractllm/internal/providers/openai"
	"diffractllm/internal/storage/sqlstore"
	"diffractllm/internal/transport"
)

// The store is a process-wide singleton and other tests count its catalog rows, so gpt-4o is testFeed's row as
// it is, and the rows this test adds are deleted at the end (responsesRows). gpt-4.1 has only a chat row, so a
// Responses call uses the chat price (D8); o3-pro has a chat and a responses row (the /models dedupe);
// container and gpt-image-2 price the built-in tools (D12).
const responsesFeed = `{
  "gpt-4o": {
    "mode": "chat", "provider": "openai",
    "max_tokens": 128000,
    "input_cost_per_token": 0.0000025, "output_cost_per_token": 0.00001
  },
  "gpt-4.1": {
    "mode": "chat", "provider": "openai",
    "input_cost_per_token": 0.0000025, "output_cost_per_token": 0.00001,
    "search_context_cost_per_query": {"search_context_size_low": 0.03, "search_context_size_medium": 0.035, "search_context_size_high": 0.05}
  },
  "o3-pro": {"mode": "chat", "provider": "openai", "input_cost_per_token": 0.00002, "output_cost_per_token": 0.00008},
  "azure/FW-Kimi-chat-only": {"mode": "chat", "provider": "azure", "supported_endpoints": ["/v1/chat/completions"], "input_cost_per_token": 0.0000025, "output_cost_per_token": 0.00001},
  "azure/gpt-4o": {"mode": "chat", "provider": "azure", "input_cost_per_token": 0.0000025, "output_cost_per_token": 0.00001},
  "openai/o3-pro": {"mode": "responses", "provider": "openai", "input_cost_per_token": 0.00002, "output_cost_per_token": 0.00008},
  "text-embedding-3-small": {"mode": "embedding", "provider": "openai", "input_cost_per_token": 0.00000002},
  "azure/text-embedding-3-small": {"mode": "embedding", "provider": "azure", "input_cost_per_token": 0.00000002},
  "azure/cohere-rerank-v4.0-pro": {"mode": "rerank", "provider": "azure", "input_cost_per_query": 0.0025, "input_cost_per_token": 0},
  "azure/cohere-rerank-v5-pro": {"mode": "rerank", "provider": "azure", "input_cost_per_token": 0.00000005},
  "gpt-rerank": {"mode": "rerank", "provider": "openai", "input_cost_per_query": 0.001},
  "omni-moderation-latest": {"mode": "moderation", "provider": "openai", "input_cost_per_token": 0},
  "azure/omni-moderation-latest": {"mode": "moderation", "provider": "azure", "input_cost_per_token": 0},
  "openai/container": {"mode": "chat", "provider": "openai", "code_interpreter_cost_per_session": 0.03},
  "gpt-image-2": {"mode": "image_generation", "provider": "openai", "input_cost_per_token": 0.000005, "output_cost_per_token": 0.00004}
}`

var responsesRows = []string{"gpt-4.1", "o3-pro", "text-embedding-3-small", "omni-moderation-latest", "gpt-rerank", "container", "gpt-image-2"}

const upstreamResponse = `{"id":"resp_1","object":"response","model":"gpt-4o","status":"completed","output":[` +
	`{"type":"web_search_call","id":"ws_1","status":"completed","action":{"type":"search","query":"paris"}},` +
	`{"type":"web_search_call","id":"ws_2","status":"completed"},` +
	`{"type":"code_interpreter_call","id":"ci_1","status":"completed","container_id":"cntr_1","code":"print(1)"},` +
	`{"type":"code_interpreter_call","id":"ci_2","status":"completed","container_id":"cntr_1"},` +
	`{"type":"image_generation_call","id":"ig_1","status":"completed","result":"QUJD"},` +
	`{"type":"function_call","id":"fc_1","status":"completed","call_id":"call_1","name":"get_weather","arguments":"{\"city\":\"Paris\"}"},` +
	`{"type":"message","id":"msg_1","role":"assistant","content":[{"type":"output_text","text":"Paris."}]}],` +
	`"usage":{"input_tokens":100,"input_tokens_details":{"cached_tokens":0},"output_tokens":50,"output_tokens_details":{"reasoning_tokens":0},"total_tokens":150},` +
	`"tool_usage":{"image_gen":{"input_tokens":10,"output_tokens":20,"total_tokens":30}}}`

const upstreamStream = "event: response.created\n" +
	`data: {"type":"response.created","sequence_number":0,"response":{"id":"resp_s","status":"in_progress"}}` + "\n\n" +
	"event: response.output_item.added\n" +
	`data: {"type":"response.output_item.added","sequence_number":1,"item":{"id":"fc_1","type":"function_call","status":"in_progress","call_id":"call_1","name":"get_weather"}}` + "\n\n" +
	"event: response.function_call_arguments.delta\n" +
	`data: {"type":"response.function_call_arguments.delta","sequence_number":2,"item_id":"fc_1","delta":"{}"}` + "\n\n" +
	"event: response.output_item.done\n" +
	`data: {"type":"response.output_item.done","sequence_number":3,"item":{"id":"fc_1","type":"function_call","status":"completed","call_id":"call_1","name":"get_weather","arguments":"{}"}}` + "\n\n" +
	"event: response.completed\n" +
	`data: {"type":"response.completed","sequence_number":4,"response":{"id":"resp_s","status":"completed","usage":{"input_tokens":10,"output_tokens":5,"total_tokens":15}}}` + "\n\n"

const upstreamRetrieve = `{"id":"resp_1","object":"response","status":"completed","usage":{"input_tokens":999,"output_tokens":999,"total_tokens":1998}}`

const upstreamChat = `{"id":"chatcmpl-1","object":"chat.completion","created":1,"model":"gpt-4o","choices":[{"index":0,` +
	`"message":{"role":"assistant","content":null,"tool_calls":[{"id":"call_9","type":"function","function":{"name":"get_weather","arguments":"{}"}}]},` +
	`"finish_reason":"tool_calls"}],"usage":{"prompt_tokens":5,"completion_tokens":3,"total_tokens":8}}`

// fakeOpenAI records the last call and answers each Responses route like OpenAI.
type fakeOpenAI struct {
	mu                        sync.Mutex
	method, path, query, auth string
	body                      []byte
	stream                    string
	embeddings                string // overrides upstreamEmbeddings
	failAuth                  string // calls with this Authorization answer failStatus
	failStatus                int
}

func (f *fakeOpenAI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	f.mu.Lock()
	f.method, f.path, f.query, f.auth, f.body = r.Method, r.URL.Path, r.URL.RawQuery, cmp.Or(r.Header.Get("Authorization"), r.Header.Get("api-key")), body
	embeddings := cmp.Or(f.embeddings, upstreamEmbeddings)
	stream, failed := f.stream, f.failAuth != "" && f.auth == f.failAuth
	status := f.failStatus
	f.mu.Unlock()
	if failed {
		w.WriteHeader(status)
		_, _ = io.WriteString(w, `{"error":{"message":"upstream refused"}}`)
		return
	}
	r.URL.Path = strings.TrimPrefix(r.URL.Path, "/openai") // Azure serves the same API under /openai

	w.Header().Set("Content-Type", "application/json")
	switch {
	case r.URL.Path == "/v1/responses" && bytes.Contains(body, []byte(`"stream":true`)):
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, stream)
	case r.URL.Path == "/v1/responses":
		_, _ = io.WriteString(w, upstreamResponse)
	case r.URL.Path == "/v1/responses/input_tokens":
		_, _ = io.WriteString(w, `{"object":"response.input_tokens","input_tokens":7}`)
	case r.URL.Path == "/v1/responses/compact":
		_, _ = io.WriteString(w, `{"id":"cmp_1","object":"response.compaction","output":[{"type":"function_call","id":"fc_9","call_id":"c9","name":"x"}],"usage":{"input_tokens":40,"output_tokens":10,"total_tokens":50}}`)
	case strings.HasSuffix(r.URL.Path, "/input_items"):
		_, _ = io.WriteString(w, `{"object":"list","data":[],"first_id":null,"last_id":null,"has_more":false}`)
	case r.Method == http.MethodDelete:
		_, _ = io.WriteString(w, `{"id":"resp_1","object":"response","deleted":true}`)
	case strings.HasPrefix(r.URL.Path, "/v1/responses/"):
		_, _ = io.WriteString(w, upstreamRetrieve)
	case r.URL.Path == "/v1/chat/completions" && bytes.Contains(body, []byte(`"stream":true`)):
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, stream)
	case strings.HasSuffix(r.URL.Path, "/embeddings"):
		_, _ = io.WriteString(w, embeddings)
	case r.URL.Path == "/providers/cohere/v2/rerank":
		serveRerank(w, body)
	case r.URL.Path == "/v1/moderations":
		_, _ = io.WriteString(w, upstreamModeration)
	case r.URL.Path == "/v1/chat/completions":
		_, _ = io.WriteString(w, upstreamChat)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func (f *fakeOpenAI) last() (method, path, query, auth string, body []byte) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.method, f.path, f.query, f.auth, f.body
}

func (f *fakeOpenAI) fail(auth string, status int) {
	f.mu.Lock()
	f.failAuth, f.failStatus = auth, status
	f.mu.Unlock()
}

func (f *fakeOpenAI) setStream(s string) {
	f.mu.Lock()
	f.stream = s
	f.mu.Unlock()
}

type captured struct {
	kind       kinds.RequestKind
	status     int
	cost       float64
	usage      *kinds.Usage
	pricing    *catalog.Pricing
	tools      []kinds.ToolInvocation
	finish     kinds.FinishReason
	errCode    errs.ErrorCode
	credential string
}

// captureHook copies what billing and metrics read, after the response is sent.
type captureHook struct{ ch chan captured }

func (h *captureHook) Name() string { return "capture" }

func (h *captureHook) Execute(rctx *reqctx.DiffractLLMContext) *errs.DiffractLLMError {
	if h.ch == nil { // a benchmark: capture nothing, so its numbers are the gateway's alone
		return nil
	}
	c := captured{kind: rctx.RequestKind, status: rctx.ResponseStatus, cost: rctx.Cost, tools: slices.Clone(rctx.ToolInvocations), finish: rctx.FinishReason}
	if rctx.Usage != nil {
		u := *rctx.Usage
		c.usage = &u
	}
	if rctx.Pricing != nil {
		p := *rctx.Pricing
		c.pricing = &p
	}
	if rctx.Error != nil {
		c.errCode = rctx.Error.Code
	}
	if rctx.SelectedCredential != nil {
		c.credential = rctx.SelectedCredential.ID
	}
	h.ch <- c
	return nil
}

func (h *captureHook) next(t *testing.T) captured {
	t.Helper()
	select {
	case c := <-h.ch:
		return c
	case <-time.After(5 * time.Second):
		t.Fatal("no request reached the post-call hooks")
		return captured{}
	}
}

type responsesGateway struct {
	srv      *httptest.Server
	handler  http.Handler
	up       *fakeOpenAI
	hook     *captureHook
	gov      *governance.Governance
	catalog  *catalog.ModelCatalog
	ds       *DiffractLLMServer
	key      string
	otherKey string // a second key on the same OpenAI credentials
	azureKey string
}

// newResponsesGateway is the full router, the real hooks (model access, budget, usage), selection and the OpenAI
// provider, over a fake OpenAI with two credentials (cred-a, cred-b) and one Azure credential.
func newResponsesGateway(t testing.TB) *responsesGateway {
	t.Helper()
	up := &fakeOpenAI{stream: upstreamStream}
	upstream := httptest.NewServer(up)
	t.Cleanup(upstream.Close)

	store := testStore(t)
	catalog := loadedCatalogFeed(t, responsesFeed)
	// A catalog left by an earlier test skips the boot sync, so sync once by hand.
	require.NoError(t, catalog.SyncNow())
	require.Eventually(t, func() bool { return catalog.HasModel(kinds.ProviderOpenAI, "gpt-4.1") }, 5*time.Second, 20*time.Millisecond)
	t.Cleanup(func() {
		require.NoError(t, store.DB.Where("model_name IN ?", responsesRows).Delete(&sqlstore.StoreModelPricing{}).Error)
		require.NoError(t, store.DB.Where("model_name IN ?", responsesRows).Delete(&sqlstore.StoreModelMetadata{}).Error)
	})
	g, err := governance.NewGovernance(store, governance.DefaultSettings())
	require.NoError(t, err)

	key, _, _, err := vkey.GenerateVirtualKey()
	require.NoError(t, err)
	azureKey, _, _, err := vkey.GenerateVirtualKey()
	require.NoError(t, err)
	otherKey, _, _, err := vkey.GenerateVirtualKey()
	require.NoError(t, err)
	openaiConfigs, err := vkey.CompileProviderConfigs(vkey.VKDirect, []vkey.ProviderConfig{{Provider: kinds.ProviderOpenAI, AllowedModels: []string{"*"}}})
	require.NoError(t, err)
	azureConfigs, err := vkey.CompileProviderConfigs(vkey.VKDirect, []vkey.ProviderConfig{{Provider: kinds.ProviderAzure, AllowedModels: []string{"*"}}})
	require.NoError(t, err)
	g.BudgetCache.LoadBudgets([]*budget.Budget{{ID: "b-resp", Name: "responses", BudgetLimit: kinds.ToNanoUSD(100)}})
	g.KeyCache.LoadVirtualKeys([]*vkey.VirtualKey{
		{ID: "vk-resp", Key: key, IsActive: true, ClientID: "acme", BudgetID: "b-resp", ProviderConfigs: openaiConfigs},
		{ID: "vk-azure", Key: azureKey, IsActive: true, ClientID: "acme", BudgetID: "b-resp", ProviderConfigs: azureConfigs},
		{ID: "vk-other", Key: otherKey, IsActive: true, ClientID: "globex", BudgetID: "b-resp", ProviderConfigs: openaiConfigs},
	})

	cred := func(id string, provider kinds.Provider) *credential.Credential {
		c := &credential.Credential{ID: id, Provider: provider, Name: id, APIKey: "sk-" + id, Enabled: true, Endpoint: upstream.URL, AllowedModels: []string{"*"}}
		if provider == kinds.ProviderAzure {
			c.Settings.Azure = &credential.AzureSettings{AuthMode: credential.AzureAuthKeyMode}
		}
		return c
	}
	plane := providerplane.NewProviderPlane([]*credential.Credential{cred("cred-a", kinds.ProviderOpenAI), cred("cred-b", kinds.ProviderOpenAI), cred("cred-az", kinds.ProviderAzure)})

	network := transport.NetworkConfig{AllowPrivateNetwork: true} // the fake upstream is on 127.0.0.1
	transport := transport.NewTransport(config.UpstreamConfig{
		MaxIdleConns: 10, MaxConnsPerHost: 10, MaxIdleConnsPerHost: 10,
		IdleConnTimeout: time.Second, DialTimeout: 2 * time.Second, KeepAlive: time.Second,
		TLSHandshakeTimeout: 2 * time.Second, ResponseHeaderTimeout: 2 * time.Second,
		RequestTimeout: 5 * time.Second, StreamIdleTimeout: 2 * time.Second,
		MaxResponseBytesKB: 1024, WriteBufferSize: 4096, ReadBufferSize: 4096,
	}, map[kinds.Provider]*transport.Upstream{
		kinds.ProviderOpenAI: {Provider: kinds.ProviderOpenAI, Network: network},
		kinds.ProviderAzure:  {Provider: kinds.ProviderAzure, Network: network},
	})
	registry := providers.NewProviderInstance()
	registry.Register(openai.New(transport))
	registry.Register(azure.New(transport))

	hook := &captureHook{ch: make(chan captured, 32)}
	engine := hooks.NewHookEngine(zap.NewNop())
	govhooks.RegisterHooks(engine, g, catalog)
	require.NoError(t, engine.AddPostCallHook(hook))

	ds := &DiffractLLMServer{
		logger: zap.NewNop(), config: &config.ServerConfig{MaxBodySize: 1024},
		governance: g, CtxPool: reqctx.NewDiffractLLMContextPool(), HookEngine: engine,
		ModelCatalog: catalog, CredentialPlane: plane, selectionEngine: selection.NewSelectionEngine(plane, nil),
		ProviderRegistry: registry,
		// Most tests here send provider ids with the pin, as before sealed ids; TestResponsesSealedIDs turns this off.
		responseIDs: responseIDPolicy{sealer: testSealer(t), allowUnmanaged: true},
	}
	h, err := ds.routeHandlers()
	require.NoError(t, err)
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return &responsesGateway{srv: srv, handler: h, up: up, hook: hook, gov: g, catalog: catalog, ds: ds, key: key, otherKey: otherKey, azureKey: azureKey}
}

func (gw *responsesGateway) do(t *testing.T, method, path, key, credential, body string) (int, http.Header, []byte) {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req, err := http.NewRequest(method, gw.srv.URL+path, reader)
	require.NoError(t, err)
	req.Header.Set("Authorization", "Bearer "+key)
	if credential != "" {
		req.Header.Set(reqctx.HeaderCredentialID, credential)
	}
	res, err := gw.srv.Client().Do(req)
	require.NoError(t, err)
	defer res.Body.Close()
	out, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	return res.StatusCode, res.Header, out
}

func costLinesTotal(t *testing.T, p *catalog.Pricing, u *kinds.Usage) float64 {
	t.Helper()
	// The metrics row stores both as JSON; the request detail reads them back.
	pj, err := sonic.Marshal(p)
	require.NoError(t, err)
	uj, err := sonic.Marshal(u)
	require.NoError(t, err)
	var rp catalog.Pricing
	var ru kinds.Usage
	require.NoError(t, sonic.Unmarshal(pj, &rp))
	require.NoError(t, sonic.Unmarshal(uj, &ru))
	var total float64
	for _, line := range catalog.CostBreakdown(rp, ru) {
		total += line.CostUSD
	}
	return total
}

const createBody = `{"model":"openai/gpt-4.1","input":[{"role":"user","content":"weather in paris?"}],"custom_field":{"keep":[1,2]},` +
	`"tools":[{"type":"web_search"},{"type":"code_interpreter","container":{"type":"auto"}},{"type":"image_generation"},` +
	`{"type":"function","name":"get_weather","parameters":{"type":"object","properties":{"city":{"type":"string"}}}}]}`

func TestResponses(t *testing.T) {
	gw := newResponsesGateway(t)

	t.Run("create passes bytes through and bills tokens and built-in tools", func(t *testing.T) {
		for _, path := range []string{"/openai/v1/responses", "/openai/responses"} {
			code, _, body := gw.do(t, http.MethodPost, path, gw.key, "", createBody)
			require.Equal(t, http.StatusOK, code, path)
			assert.Equal(t, upstreamResponse, providerIDs(t, body), "the client gets OpenAI's bytes, with the id sealed")

			method, upPath, _, auth, upBody := gw.up.last()
			assert.Equal(t, http.MethodPost, method)
			assert.Equal(t, "/v1/responses", upPath)
			assert.Equal(t, "Bearer sk-cred-", auth[:len("Bearer sk-cred-")])
			var sent, want map[string]any
			require.NoError(t, sonic.Unmarshal(upBody, &sent))
			require.NoError(t, sonic.Unmarshal([]byte(createBody), &want))
			want["model"] = "gpt-4.1"
			assert.Equal(t, want, sent, "only model changes upstream")

			c := gw.hook.next(t)
			assert.Equal(t, kinds.ResponsesRequest, c.kind)
			require.NotNil(t, c.usage)
			assert.Equal(t, int64(2), c.usage.SearchQueries, "no num_requests: count the web_search_call items")
			assert.Equal(t, "medium", c.usage.SearchContextSize)
			assert.Equal(t, int64(1), c.usage.CodeSessions, "two calls in one container are one session")
			assert.Equal(t, "gpt-image-2", c.usage.ImageGenModel)
			// tokens 0.00075 + 2 searches 0.07 + 1 session 0.03 + image tool 0.00085
			assert.InDelta(t, 0.1016, c.cost, 1e-9)
			assert.InDelta(t, c.cost, costLinesTotal(t, c.pricing, c.usage), 1e-9, "the cost lines add up to the cost (B2)")

			require.Len(t, c.tools, 6)
			byID := map[string]kinds.ToolInvocation{}
			for _, inv := range c.tools {
				byID[inv.ItemID] = inv
			}
			assert.Equal(t, kinds.ToolInvocation{API: kinds.ToolAPIResponses, ResponseID: "resp_1", ItemID: "fc_1", Type: "function",
				Executor: kinds.ToolExecutorClient, Name: "get_weather", CallID: "call_1", Status: "completed"}, byID["fc_1"])
			assert.Equal(t, kinds.ToolExecutorProvider, byID["ws_1"].Executor)
			assert.Equal(t, "cntr_1", byID["ci_2"].ContainerID)
			assert.Equal(t, "image_generation", byID["ig_1"].Type)
		}

		row := gw.catalog.ResolvePrice("vk-resp", kinds.CatalogKey{Provider: kinds.ProviderOpenAI, ModelName: "gpt-4.1", ModelType: kinds.ModelTypeChat}, catalog.EmptySelectorKey)
		require.NotNil(t, row)
		assert.Nil(t, row.CodeInterpreterCostPerSession, "the catalog row is not changed")
		assert.Nil(t, row.ImageGenTool)
	})

	t.Run("stream forwards every frame and bills at the terminal event", func(t *testing.T) {
		code, header, body := gw.do(t, http.MethodPost, "/openai/v1/responses", gw.key, "", `{"model":"openai/gpt-4o","input":"hi","stream":true}`)
		require.Equal(t, http.StatusOK, code)
		assert.Equal(t, "text/event-stream", header.Get("Content-Type"))
		assert.Equal(t, upstreamStream, providerIDs(t, body))
		assert.NotContains(t, string(body), "[DONE]")

		c := gw.hook.next(t)
		assert.InDelta(t, 10*0.0000025+5*0.00001, c.cost, 1e-12)
		require.Len(t, c.tools, 1, "added and done are one call")
		assert.Equal(t, "completed", c.tools[0].Status)
		assert.Equal(t, "resp_s", c.tools[0].ResponseID)
	})

	t.Run("a cut stream sends an error frame and bills nothing", func(t *testing.T) {
		gw.up.setStream("event: response.created\n" + `data: {"type":"response.created","response":{"id":"resp_c","status":"in_progress"}}` + "\n\n")
		defer gw.up.setStream(upstreamStream)

		code, _, body := gw.do(t, http.MethodPost, "/openai/v1/responses", gw.key, "", `{"model":"openai/gpt-4o","input":"hi","stream":true}`)
		require.Equal(t, http.StatusOK, code)
		assert.Contains(t, string(body), "event: error\ndata: {\"type\":\"error\",\"code\":\"upstream_unavailable\"")
		c := gw.hook.next(t)
		assert.Zero(t, c.cost)
		assert.Equal(t, errs.CodeUpstreamUnavailable, c.errCode)
	})

	t.Run("calls on a stored response need the pin and are not billed", func(t *testing.T) {
		code, _, body := gw.do(t, http.MethodGet, "/openai/v1/responses/resp_1", gw.key, "", "")
		assert.Equal(t, http.StatusBadRequest, code)
		assert.Contains(t, string(body), `"param":"x-diffract-credential-id"`)
		gw.hook.next(t)

		code, _, body = gw.do(t, http.MethodGet, "/openai/v1/responses/resp_1?include%5B%5D=message.output_text.logprobs", gw.key, "cred-b", "")
		require.Equal(t, http.StatusOK, code)
		assert.Equal(t, upstreamRetrieve, string(body))
		method, path, query, auth, _ := gw.up.last()
		assert.Equal(t, http.MethodGet, method)
		assert.Equal(t, "/v1/responses/resp_1", path)
		assert.Equal(t, "include%5B%5D=message.output_text.logprobs", query)
		assert.Equal(t, "Bearer sk-cred-b", auth, "the pinned credential serves it")
		c := gw.hook.next(t)
		assert.Equal(t, "cred-b", c.credential)
		assert.Zero(t, c.cost)
		assert.Nil(t, c.usage, "a stored response is never billed twice")
		assert.Empty(t, c.tools)

		code, _, body = gw.do(t, http.MethodDelete, "/openai/responses/resp_1", gw.key, "cred-a", "")
		require.Equal(t, http.StatusOK, code)
		assert.JSONEq(t, `{"id":"resp_1","object":"response","deleted":true}`, string(body))
		method, path, _, _, _ = gw.up.last()
		assert.Equal(t, http.MethodDelete, method)
		assert.Equal(t, "/v1/responses/resp_1", path)
		gw.hook.next(t)

		code, _, _ = gw.do(t, http.MethodGet, "/openai/v1/responses/resp_1/input_items?limit=2", gw.key, "cred-a", "")
		require.Equal(t, http.StatusOK, code)
		_, path, query, _, _ = gw.up.last()
		assert.Equal(t, "/v1/responses/resp_1/input_items", path)
		assert.Equal(t, "limit=2", query)
		gw.hook.next(t)
	})

	t.Run("stored state on create needs the pin", func(t *testing.T) {
		for name, body := range map[string]string{
			"previous_response_id": `{"model":"openai/gpt-4o","previous_response_id":"resp_1","input":"and tomorrow?"}`,
			"conversation":         `{"model":"openai/gpt-4o","conversation":"conv_1","input":"hi"}`,
			"encrypted reasoning":  `{"model":"openai/gpt-4o","input":[{"type":"reasoning","id":"rs_1","encrypted_content":"gAAA"}]}`,
		} {
			code, _, out := gw.do(t, http.MethodPost, "/openai/v1/responses", gw.key, "", body)
			assert.Equal(t, http.StatusBadRequest, code, name)
			assert.Contains(t, string(out), `"param":"x-diffract-credential-id"`, name)
			gw.hook.next(t)
		}

		code, _, _ := gw.do(t, http.MethodPost, "/openai/v1/responses", gw.key, "", `{"model":"openai/gpt-4o","input":"say \"encrypted_content\""}`)
		assert.Equal(t, http.StatusOK, code, "the key text inside a string is not stored state")
		gw.hook.next(t)

		code, _, _ = gw.do(t, http.MethodPost, "/openai/v1/responses", gw.key, "cred-b", `{"model":"openai/gpt-4o","previous_response_id":"resp_1","input":"and tomorrow?"}`)
		require.Equal(t, http.StatusOK, code)
		_, _, _, auth, _ := gw.up.last()
		assert.Equal(t, "Bearer sk-cred-b", auth)
		assert.Equal(t, "cred-b", gw.hook.next(t).credential)
	})

	t.Run("rejections", func(t *testing.T) {
		for name, tc := range map[string]struct {
			method, path, credential, body, param string
		}{
			"unknown pin":          {http.MethodGet, "/openai/v1/responses/resp_1", "nope", "", "x-diffract-credential-id"},
			"unknown pin on model": {http.MethodPost, "/openai/v1/responses", "nope", `{"model":"openai/gpt-4o","input":"hi"}`, "x-diffract-credential-id"},
			"stream resume":        {http.MethodGet, "/openai/v1/responses/resp_1?stream=true", "cred-a", "", "stream"},
			"background":           {http.MethodPost, "/openai/v1/responses", "", `{"model":"openai/gpt-4o","input":"hi","background":true}`, "background"},
		} {
			code, _, out := gw.do(t, tc.method, tc.path, gw.key, tc.credential, tc.body)
			assert.Equal(t, http.StatusBadRequest, code, name)
			assert.Contains(t, string(out), `"param":"`+tc.param+`"`, name)
			gw.hook.next(t)
		}

		// A model the feed lists as chat-only (a Fireworks-hosted Foundry model) is refused before any upstream call.
		_, before, _, _, _ := gw.up.last()
		code, _, out := gw.do(t, http.MethodPost, "/openai/v1/responses", gw.azureKey, "", `{"model":"azure/FW-Kimi-chat-only","input":"hi"}`)
		assert.Equal(t, http.StatusBadRequest, code)
		assert.Contains(t, string(out), "does not support /v1/responses; use /v1/chat/completions")
		_, after, _, _, _ := gw.up.last()
		assert.Equal(t, before, after, "no upstream call")
		gw.hook.next(t)

		// Azure serves the stored-response calls through its /openai/v1 route (the Azure provider's tests cover the rest).
		code, _, out = gw.do(t, http.MethodGet, "/openai/v1/responses/resp_1", gw.azureKey, "cred-az", "")
		assert.Equal(t, http.StatusOK, code, string(out))
		_, path, _, auth, _ := gw.up.last()
		assert.Equal(t, "/openai/v1/responses/resp_1", path)
		assert.Equal(t, "sk-cred-az", auth, "the api-key header")
		gw.hook.next(t)
	})

	t.Run("input_tokens is free and compact is billed without tool calls", func(t *testing.T) {
		code, _, body := gw.do(t, http.MethodPost, "/openai/v1/responses/input_tokens", gw.key, "", `{"model":"openai/gpt-4o","input":"hi"}`)
		require.Equal(t, http.StatusOK, code)
		assert.JSONEq(t, `{"object":"response.input_tokens","input_tokens":7}`, string(body))
		_, path, _, _, upBody := gw.up.last()
		assert.Equal(t, "/v1/responses/input_tokens", path)
		assert.Contains(t, string(upBody), `"model":"gpt-4o"`)
		assert.Zero(t, gw.hook.next(t).cost)

		code, _, _ = gw.do(t, http.MethodPost, "/openai/v1/responses/compact", gw.key, "", `{"model":"openai/gpt-4o","input":"hi"}`)
		require.Equal(t, http.StatusOK, code)
		c := gw.hook.next(t)
		assert.InDelta(t, 40*0.0000025+10*0.00001, c.cost, 1e-12)
		assert.Empty(t, c.tools, "compacted output is history")
	})

	t.Run("a key over budget can still read and count, but not create", func(t *testing.T) {
		budget, ok := gw.gov.BudgetCache.LookupBudget("b-resp")
		require.True(t, ok)
		budget.RecordUsage(kinds.ToNanoUSD(1000))
		defer budget.WindowCost.Store(0)

		code, _, out := gw.do(t, http.MethodPost, "/openai/v1/responses", gw.key, "", `{"model":"openai/gpt-4o","input":"hi"}`)
		assert.Equal(t, http.StatusBadRequest, code)
		assert.Contains(t, string(out), "budget_exceeded")
		gw.hook.next(t)

		code, _, _ = gw.do(t, http.MethodGet, "/openai/v1/responses/resp_1", gw.key, "cred-a", "")
		assert.Equal(t, http.StatusOK, code)
		gw.hook.next(t)
		code, _, _ = gw.do(t, http.MethodPost, "/openai/v1/responses/input_tokens", gw.key, "", `{"model":"openai/gpt-4o","input":"hi"}`)
		assert.Equal(t, http.StatusOK, code)
		gw.hook.next(t)
	})

	t.Run("models lists a model with a chat and a responses row once", func(t *testing.T) {
		code, _, body := gw.do(t, http.MethodGet, "/openai/v1/models", gw.key, "", "")
		require.Equal(t, http.StatusOK, code)
		assert.Equal(t, 1, strings.Count(string(body), `"id":"openai/o3-pro"`))
		code, _, _ = gw.do(t, http.MethodGet, "/openai/v1/models/openai/gpt-4o", gw.key, "", "")
		assert.Equal(t, http.StatusOK, code)
	})

	t.Run("chat records its tool calls", func(t *testing.T) {
		code, _, _ := gw.do(t, http.MethodPost, "/openai/v1/chat/completions", gw.key, "", `{"model":"openai/gpt-4o","messages":[{"role":"user","content":"weather?"}]}`)
		require.Equal(t, http.StatusOK, code)
		c := gw.hook.next(t)
		assert.Equal(t, []kinds.ToolInvocation{{API: kinds.ToolAPIChat, ResponseID: "chatcmpl-1", Type: "function",
			Executor: kinds.ToolExecutorClient, Name: "get_weather", CallID: "call_9", Status: "completed"}}, c.tools)
		assert.Equal(t, int64(0), c.usage.SearchQueries)
	})
}

// The per-request work this change adds to a chat call: the pin header read, the ToDiffract error check, the
// billable check, the tool-pricing check in price(), and the tool-call scan of a reply with no tool calls.
func BenchmarkChatHotPathAdditions(b *testing.B) {
	req := httptest.NewRequest(http.MethodPost, "/openai/v1/chat/completions", nil)
	in, out := 2.5e-6, 10e-6
	pricing := &catalog.Pricing{InputCostPerToken: &in, OutputCostPerToken: &out}
	catalog := &catalog.ModelCatalog{}
	rctx := reqctx.NewDiffractLLMContextPool().Acquire(b.Context(), req, httptest.NewRecorder())
	rctx.RequestKind = kinds.ChatRequest
	rctx.Usage = &kinds.Usage{InputTokens: 100, OutputTokens: 50}
	var dfRequest any = &kinds.DiffractLLMChatCompletionRequest{}
	res := &kinds.DiffractLLMChatCompletionResponse{Choices: []kinds.ChatResponseChoice{{}}}

	b.ReportAllocs()
	for b.Loop() {
		rctx.RequestedCredentialID = strings.TrimSpace(req.Header.Get(headerCredentialKey))
		_, _ = dfRequest.(*errs.DiffractLLMError)
		_ = rctx.RequestKind.IsBillable()
		_ = catalog.WithToolPricing(rctx.VirtualKeyID, rctx.Modelkey.Provider, pricing, rctx.Usage)
		_ = kinds.ToolInvocationsFromChat(res)
	}
}

// One whole request through the router, the real hooks (auth, model access, budget, usage), selection, pricing and
// the OpenAI provider, against a local fake OpenAI. ns/op includes the local upstream round trip; B/op and
// allocs/op are the gateway's per-request cost (the metrics engine is not wired here).
func BenchmarkGatewayRequest(b *testing.B) {
	gw := newResponsesGateway(b)
	gw.hook.ch = nil
	// Thousands of iterations spend far past the fixture's $100 budget, so the later cases would get
	// budget_exceeded; give the benchmark a budget it cannot reach.
	gw.gov.BudgetCache.LoadBudgets([]*budget.Budget{{ID: "b-resp", Name: "responses", BudgetLimit: kinds.ToNanoUSD(1e9)}})

	// The baseline: the same request straight to the fake upstream, so gateway overhead = a case minus this.
	b.Run("upstream_only", func(b *testing.B) {
		upstream := httptest.NewServer(gw.up)
		defer upstream.Close()
		client := upstream.Client()
		b.ReportAllocs()
		for b.Loop() {
			res, err := client.Post(upstream.URL+"/v1/chat/completions", "application/json", strings.NewReader(`{"model":"gpt-4o"}`))
			if err != nil {
				b.Fatal(err)
			}
			_, _ = io.Copy(io.Discard, res.Body)
			res.Body.Close()
		}
	})

	for _, tc := range []struct{ name, key, path, body string }{
		{"chat", gw.key, "/openai/v1/chat/completions", `{"model":"openai/gpt-4o","messages":[{"role":"user","content":"weather in paris?"}]}`},
		{"responses", gw.key, "/openai/v1/responses", `{"model":"openai/gpt-4o","input":"weather in paris?"}`},
		{"responses_stream", gw.key, "/openai/v1/responses", `{"model":"openai/gpt-4o","input":"weather in paris?","stream":true}`},
		{"azure_chat", gw.azureKey, "/openai/v1/chat/completions", `{"model":"azure/gpt-4o","messages":[{"role":"user","content":"weather in paris?"}]}`},
		{"azure_responses", gw.azureKey, "/openai/v1/responses", `{"model":"azure/gpt-4o","input":"weather in paris?"}`},
		{"azure_responses_stream", gw.azureKey, "/openai/v1/responses", `{"model":"azure/gpt-4o","input":"weather in paris?","stream":true}`},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				req := httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(tc.body))
				req.Header.Set("Authorization", "Bearer "+tc.key)
				rec := httptest.NewRecorder()
				gw.handler.ServeHTTP(rec, req)
				if rec.Code != http.StatusOK {
					b.Fatalf("%s: %d %s", tc.name, rec.Code, rec.Body.String())
				}
			}
		})
	}
}

func TestResponsesReturnTheServedCredential(t *testing.T) {
	gw := newResponsesGateway(t)

	code, header, _ := gw.do(t, http.MethodPost, "/openai/v1/responses", gw.key, "", `{"model":"openai/gpt-4o","input":"hi","stream":true}`)
	require.Equal(t, http.StatusOK, code)
	assert.Contains(t, []string{"cred-a", "cred-b"}, header.Get(reqctx.HeaderCredentialID), "stream")
	gw.hook.next(t)

	// A provider error after selection still names the credential.
	code, header, _ = gw.do(t, http.MethodPost, "/openai/v1/responses/input_tokens", gw.azureKey, "", `{"model":"azure/gpt-4o","input":"hi"}`)
	require.Equal(t, http.StatusBadRequest, code)
	assert.Equal(t, "cred-az", header.Get(reqctx.HeaderCredentialID), "error after selection")
	gw.hook.next(t)

	// An error before selection has no credential to name.
	code, header, _ = gw.do(t, http.MethodPost, "/openai/v1/responses", gw.key, "", `{"model":"openai/no-such-model","input":"hi"}`)
	require.Equal(t, http.StatusBadRequest, code)
	assert.Empty(t, header.Get(reqctx.HeaderCredentialID), "error before selection")
	gw.hook.next(t)
}

func testSealer(t testing.TB) *sealedid.Sealer {
	t.Helper()
	s, err := sealedid.New([]byte("12345678901234567890123456789012"))
	require.NoError(t, err)
	return s
}

// providerIDs puts the provider's id back in place of each sealed id.
func providerIDs(t *testing.T, body []byte) string {
	t.Helper()
	s := testSealer(t)
	return regexp.MustCompile(`resp_dx1[A-Za-z0-9_-]+`).ReplaceAllStringFunc(string(body), func(id string) string {
		ref, err := s.Open(sealedid.Response, id)
		require.NoError(t, err)
		return ref.ObjectID
	})
}

// TestResponsesSealedIDs: a response id is sealed with its credential and its creator; only the creator can use
// it, with no pin header.
func TestResponsesSealedIDs(t *testing.T) {
	gw := newResponsesGateway(t)
	gw.ds.responseIDs.allowUnmanaged = false // the default

	code, header, body := gw.do(t, http.MethodPost, "/openai/v1/responses", gw.key, "", `{"model":"openai/gpt-4o","input":"hi"}`)
	require.Equal(t, http.StatusOK, code)
	node, err := sonic.Get(body, "id")
	require.NoError(t, err)
	sealed, err := node.String()
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(sealed, "resp_dx1"), sealed)
	assert.NotContains(t, string(body), `"resp_1"`)
	cred := header.Get(reqctx.HeaderCredentialID)
	assert.Equal(t, "resp_1", gw.hook.next(t).tools[0].ResponseID, "the request log keeps the provider's id")

	t.Run("the creator uses it without a pin", func(t *testing.T) {
		code, _, body := gw.do(t, http.MethodGet, "/openai/v1/responses/"+sealed, gw.key, "", "")
		require.Equal(t, http.StatusOK, code)
		_, path, _, auth, _ := gw.up.last()
		assert.Equal(t, "/v1/responses/resp_1", path)
		assert.Equal(t, "Bearer sk-"+cred, auth, "the credential inside the id serves it")
		assert.Contains(t, string(body), `"id":"`+sealed+`"`)
		assert.Equal(t, cred, gw.hook.next(t).credential)

		code, _, body = gw.do(t, http.MethodDelete, "/openai/v1/responses/"+sealed, gw.key, "", "")
		require.Equal(t, http.StatusOK, code)
		assert.JSONEq(t, `{"id":"`+sealed+`","object":"response","deleted":true}`, string(body))
		gw.hook.next(t)

		code, _, _ = gw.do(t, http.MethodGet, "/openai/v1/responses/"+sealed+"/input_items", gw.key, "", "")
		require.Equal(t, http.StatusOK, code)
		_, path, _, _, _ = gw.up.last()
		assert.Equal(t, "/v1/responses/resp_1/input_items", path)
		gw.hook.next(t)
	})

	t.Run("previous_response_id reaches the provider as its own id", func(t *testing.T) {
		code, _, body := gw.do(t, http.MethodPost, "/openai/v1/responses", gw.key, "", `{"model":"openai/gpt-4o","previous_response_id":"`+sealed+`","input":"and tomorrow?"}`)
		require.Equal(t, http.StatusOK, code, string(body))
		_, _, _, auth, sent := gw.up.last()
		assert.Contains(t, string(sent), `"previous_response_id":"resp_1"`)
		assert.NotContains(t, string(sent), sealed)
		assert.Equal(t, "Bearer sk-"+cred, auth)
		gw.hook.next(t)

		code, _, _ = gw.do(t, http.MethodPost, "/openai/v1/responses/compact", gw.key, "", `{"model":"openai/gpt-4o","previous_response_id":"`+sealed+`"}`)
		require.Equal(t, http.StatusOK, code)
		_, _, _, _, sent = gw.up.last()
		assert.Contains(t, string(sent), `"previous_response_id":"resp_1"`)
		gw.hook.next(t)
	})

	t.Run("another key gets 404", func(t *testing.T) {
		for name, tc := range map[string]struct{ method, path, body string }{
			"retrieve":             {http.MethodGet, "/openai/v1/responses/" + sealed, ""},
			"delete":               {http.MethodDelete, "/openai/v1/responses/" + sealed, ""},
			"previous_response_id": {http.MethodPost, "/openai/v1/responses", `{"model":"openai/gpt-4o","previous_response_id":"` + sealed + `","input":"x"}`},
		} {
			code, _, out := gw.do(t, tc.method, tc.path, gw.otherKey, "", tc.body)
			assert.Equal(t, http.StatusNotFound, code, name)
			assert.Contains(t, string(out), "not found", name)
			assert.Equal(t, errs.CodeObjectNotFound, gw.hook.next(t).errCode, name)
		}
	})

	t.Run("refusals", func(t *testing.T) {
		otherCred := map[string]string{"cred-a": "cred-b", "cred-b": "cred-a"}[cred]
		for name, tc := range map[string]struct {
			path, pin string
			status    int
			param     string
		}{
			"a provider id":   {"/openai/v1/responses/resp_1", "cred-a", http.StatusForbidden, "response_id"},
			"a damaged id":    {"/openai/v1/responses/" + sealed[:len(sealed)-4] + "AAAA", "", http.StatusNotFound, ""},
			"a different pin": {"/openai/v1/responses/" + sealed, otherCred, http.StatusBadRequest, reqctx.HeaderCredentialID},
		} {
			code, _, out := gw.do(t, http.MethodGet, tc.path, gw.key, tc.pin, "")
			assert.Equal(t, tc.status, code, name)
			if tc.param != "" {
				assert.Contains(t, string(out), `"param":"`+tc.param+`"`, name)
			}
			gw.hook.next(t)
		}
		code, _, _ := gw.do(t, http.MethodPost, "/openai/v1/responses", gw.key, "cred-a", `{"model":"openai/gpt-4o","previous_response_id":"resp_1","input":"x"}`)
		assert.Equal(t, http.StatusForbidden, code, "a provider id in previous_response_id")
		gw.hook.next(t)
	})

	t.Run("a stream carries one sealed id", func(t *testing.T) {
		code, _, body := gw.do(t, http.MethodPost, "/openai/v1/responses", gw.key, "", `{"model":"openai/gpt-4o","input":"hi","stream":true}`)
		require.Equal(t, http.StatusOK, code)
		assert.NotContains(t, string(body), `"resp_s"`)
		ids := regexp.MustCompile(`"id":"(resp_dx1[^"]+)"`).FindAllStringSubmatch(string(body), -1)
		require.Len(t, ids, 2, "response.created and response.completed")
		assert.Equal(t, ids[0][1], ids[1][1])
		assert.Equal(t, "resp_s", gw.hook.next(t).tools[0].ResponseID)
	})
}

// TestSetResponseIDs: ids are set by name, so the same text elsewhere in the answer is left alone.
func TestSetResponseIDs(t *testing.T) {
	for name, tc := range map[string]struct{ raw, at, id, previous, want string }{
		"answer":                 {`{"id":"resp_1","previous_response_id":"resp_0","output":[{"text":"resp_1"}]}`, "", "S1", "S0", `{"id":"S1","previous_response_id":"S0","output":[{"text":"resp_1"}]}`},
		"no previous field":      {`{"id":"resp_1"}`, "", "S1", "S0", `{"id":"S1"}`},
		"only the previous id":   {`{"id":"resp_1","previous_response_id":"resp_0"}`, "", "", "S0", `{"id":"resp_1","previous_response_id":"S0"}`},
		"stream event":           {`{"type":"response.created","response":{"id":"resp_1","previous_response_id":"resp_0"}}`, "response", "S1", "S0", `{"type":"response.created","response":{"id":"S1","previous_response_id":"S0"}}`},
		"event without response": {`{"type":"response.output_text.delta","delta":"resp_1"}`, "response", "S1", "", `{"type":"response.output_text.delta","delta":"resp_1"}`},
		"nothing to set":         {`{"id":"resp_1"}`, "", "", "", `{"id":"resp_1"}`},
		"not json":               {`not json`, "", "S1", "", `not json`},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, string(setResponseIDs([]byte(tc.raw), tc.at, tc.id, tc.previous)))
		})
	}
}

func BenchmarkSetResponseIDs(b *testing.B) {
	raw := []byte(`{"id":"resp_0cbf836efd701c1b016b1da8667b7c87d19617c01166943dc9","object":"response","status":"completed",` +
		`"previous_response_id":"resp_0cbf836efd701c1b016b1da8667b7c87d19617c01166943dc8","output":[{"type":"message","content":` +
		`[{"type":"output_text","text":"` + strings.Repeat("lorem ipsum ", 700) + `"}]}],"usage":{"input_tokens":12,"output_tokens":1400}}`)
	b.ReportAllocs()
	for b.Loop() {
		setResponseIDs(raw, "", "resp_dx1-sealed", "resp_dx1-previous")
	}
}
