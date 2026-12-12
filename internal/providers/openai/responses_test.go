package openai

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/bytedance/sonic"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"diffractllm/internal/core/kinds"
	"diffractllm/internal/core/reqctx"
)

func TestBuildResponsesPayloadChangesOnlyTheModel(t *testing.T) {
	raw := []byte(`{"model":"openai/gpt-4o","input":[{"role":"user","content":"hi"}],"z_unknown":{"keep":[1,2]},"tools":[{"type":"image_generation","model":"gpt-image-1"}]}`)
	body, derr := BuildResponsesPayload(raw, "gpt-4o", "")
	require.Nil(t, derr)
	var got, want map[string]any
	require.NoError(t, sonic.Unmarshal(body, &got))
	require.NoError(t, sonic.Unmarshal(raw, &want))
	want["model"] = "gpt-4o"
	assert.Equal(t, want, got, "the tool's own model and unknown fields stay")

	same, derr := BuildResponsesPayload(body, "gpt-4o", "")
	require.Nil(t, derr)
	assert.Equal(t, &body[0], &same[0], "an unchanged model sends the same bytes, no copy")

	_, derr = BuildResponsesPayload(nil, "gpt-4o", "")
	assert.NotNil(t, derr)
	_, derr = BuildResponsesPayload([]byte(`{"model":`), "gpt-4o", "")
	assert.NotNil(t, derr)
}

func TestBuildResponsesPayloadSetsTheOpenedPreviousResponseID(t *testing.T) {
	raw := []byte(`{"model":"gpt-4o","previous_response_id":"resp_dx1sealed","input":"say resp_dx1sealed"}`)
	body, derr := BuildResponsesPayload(raw, "gpt-4o", "resp_1")
	require.Nil(t, derr)
	assert.JSONEq(t, `{"model":"gpt-4o","previous_response_id":"resp_1","input":"say resp_dx1sealed"}`, string(body),
		"only the field changes, even when the model is the same")
}

func TestParseResponsesResponseNeverFails(t *testing.T) {
	res := parseResponsesResponse([]byte(`not json`))
	assert.Equal(t, `not json`, string(res.Raw))
	assert.Nil(t, res.Usage)

	res = parseResponsesResponse([]byte(`{"id":"resp_1","status":"completed","output":[{"type":"mcp_call","id":"mcp_1","server_label":"docs","name":"search"},{"type":"message","id":"m"}],"usage":{"input_tokens":3,"output_tokens":2,"input_tokens_details":{"cached_tokens":1,"cache_write_tokens":2},"output_tokens_details":{"reasoning_tokens":1}}}`))
	require.Len(t, res.Output, 2)
	require.NotNil(t, res.Output[0].ToolCall)
	assert.Equal(t, "docs", res.Output[0].ToolCall.ServerLabel)
	assert.Equal(t, kinds.ToolExecutorProvider, res.Output[0].ToolCall.Executor)
	assert.Nil(t, res.Output[1].ToolCall)
	assert.Equal(t, &kinds.Usage{InputTokens: 3, OutputTokens: 2, TotalTokens: 5, CachedInputTokens: 1, CacheCreationTokens: 2, ReasoningTokens: 1}, res.Usage)
}

func TestParseResponsesFrame(t *testing.T) {
	ev := parseResponsesFrame(kinds.ProviderOpenAI, "u", "response.output_text.delta", []byte(`{"type":"response.output_text.delta","delta":"x"}`))
	assert.Nil(t, ev.Item)
	assert.Nil(t, ev.Response)
	assert.Nil(t, ev.Error)

	ev = parseResponsesFrame(kinds.ProviderOpenAI, "u", "", []byte(`{"type":"response.completed","response":{"id":"r","status":"completed","usage":{"input_tokens":1,"output_tokens":1},"tool_usage":{"web_search":{"num_requests":2}}}}`))
	assert.Equal(t, kinds.ResponsesStreamEventCompleted, ev.Type, "no event: line: the type comes from the data")
	require.NotNil(t, ev.Response)
	assert.Equal(t, int64(2), ev.Response.ToolUsage.WebSearchRequests)

	ev = parseResponsesFrame(kinds.ProviderOpenAI, "u", "response.failed", []byte(`{"type":"response.failed","response":{"id":"r","status":"failed","error":{"code":"server_error","message":"boom"}}}`))
	require.NotNil(t, ev.Error)
	assert.Equal(t, "server_error", ev.Error.ProviderErrorCode)
	assert.Equal(t, "boom", ev.Error.Message)

	ev = parseResponsesFrame(kinds.ProviderOpenAI, "u", "error", []byte(`{"type":"error","code":"rate_limit_exceeded","message":"slow down","param":null}`))
	require.NotNil(t, ev.Error)
	assert.Equal(t, "rate_limit_exceeded", ev.Error.ProviderErrorCode)

	ev = parseResponsesFrame(kinds.ProviderOpenAI, "u", "response.output_item.done", []byte(`{broken`))
	assert.Nil(t, ev.Item, "a frame the IR cannot read is still forwarded")
	assert.Equal(t, `{broken`, string(ev.Raw))
}

func TestPumpResponsesStreamEnds(t *testing.T) {
	run := func(body string) []*kinds.DiffractLLMResponsesStreamResponse {
		rc := reqctx.NewDiffractLLMContextPool().Acquire(context.Background(), nil, nil)
		out := make(chan *kinds.DiffractLLMResponsesStreamResponse, 16)
		pumpResponsesStream(rc, kinds.ProviderOpenAI, "u", strings.NewReader(body), out)
		var evs []*kinds.DiffractLLMResponsesStreamResponse
		for ev := range out {
			evs = append(evs, ev)
		}
		return evs
	}

	evs := run("event: response.created\ndata: {\"type\":\"response.created\",\"response\":{\"id\":\"r\"}}\n\n: keep-alive\n\nevent: response.completed\ndata: {\"type\":\"response.completed\",\"response\":{\"id\":\"r\",\"status\":\"completed\"}}\n\nevent: after\ndata: {}\n\n")
	require.Len(t, evs, 2, "the terminal event ends the stream; nothing after it is read")
	assert.Equal(t, kinds.ResponsesStreamEventCompleted, evs[1].Type)

	evs = run("event: response.created\ndata: {\"type\":\"response.created\"}\n\n")
	require.Len(t, evs, 2)
	require.NotNil(t, evs[1].Error, "a stream without a terminal event ends with a gateway error")
	assert.Empty(t, evs[1].Raw)

	evs = run("data: " + strings.Repeat("x", maxResponsesFrameBytes+1) + "\n\n")
	require.Len(t, evs, 1)
	require.NotNil(t, evs[0].Error, "a frame over 10 MB ends the stream")
	assert.Equal(t, http.StatusBadGateway, evs[0].Error.StatusCode)
}

// A 1 MB input: only the model value changes, nothing in input is decoded.
func BenchmarkBuildResponsesPayload(b *testing.B) {
	raw := []byte(`{"model":"openai/gpt-4o","input":"` + strings.Repeat("x", 1<<20) + `"}`)
	b.SetBytes(int64(len(raw)))
	b.ReportAllocs()
	for b.Loop() {
		if _, derr := BuildResponsesPayload(raw, "gpt-4o", ""); derr != nil {
			b.Fatal(derr)
		}
	}
}

// A reply with a 512 KB base64 image item: output decodes into item headers only.
func BenchmarkParseResponsesResponse(b *testing.B) {
	body := []byte(`{"id":"resp_1","status":"completed","output":[{"type":"image_generation_call","id":"ig_1","status":"completed","result":"` +
		strings.Repeat("A", 512<<10) + `"},{"type":"function_call","id":"fc_1","call_id":"c","name":"f","arguments":"{}"}],` +
		`"usage":{"input_tokens":10,"output_tokens":5,"total_tokens":15}}`)
	b.SetBytes(int64(len(body)))
	b.ReportAllocs()
	for b.Loop() {
		_ = parseResponsesResponse(body)
	}
}

// One delta frame, the most common event in a stream: copied once, never decoded.
func BenchmarkParseResponsesDeltaFrame(b *testing.B) {
	data := []byte(`{"type":"response.output_text.delta","sequence_number":4,"item_id":"msg_1","output_index":0,"content_index":0,"delta":"Paris"}`)
	b.ReportAllocs()
	for b.Loop() {
		_ = parseResponsesFrame(kinds.ProviderOpenAI, "u", "response.output_text.delta", data)
	}
}
