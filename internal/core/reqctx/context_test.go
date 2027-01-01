package reqctx

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"diffractllm/internal/core/kinds"
)

func TestRecordToolInvocationUpserts(t *testing.T) {
	rc := NewDiffractLLMContextPool().Acquire(t.Context(), nil, nil)
	item := &kinds.ResponsesItem{Type: "function_call", ID: "fc_1", Status: "in_progress", ToolCall: &kinds.ResponsesToolCallItem{CallID: "call_1", Name: "f"}}
	added, ok := kinds.ToolInvocationFromItem("resp_1", item)
	require.True(t, ok)
	rc.RecordToolInvocation(added)
	item.Status = "completed"
	done, _ := kinds.ToolInvocationFromItem("resp_1", item)
	rc.RecordToolInvocation(done)
	require.Len(t, rc.ToolInvocations, 1)
	assert.Equal(t, "completed", rc.ToolInvocations[0].Status)

	ws, _ := kinds.ToolInvocationFromItem("resp_1", &kinds.ResponsesItem{Type: "web_search_call", ID: "ws_1", ToolCall: &kinds.ResponsesToolCallItem{}})
	assert.Equal(t, "ws_1", ws.CallID, "a provider tool has only an item id")
	_, ok = kinds.ToolInvocationFromItem("resp_1", &kinds.ResponsesItem{Type: "message", ID: "msg_1"})
	assert.False(t, ok)

	rc.StartedAt = time.Now().Add(time.Hour) // the clock has not moved since the request began
	ws.Executor = kinds.ToolExecutorProvider
	rc.RecordToolInvocation(ws)
	rc.RecordToolInvocation(ws)
	assert.EqualValues(t, 1, rc.ToolInvocations[1].DurationUS, "a provider tool is timed even when it starts at 0")
	assert.Zero(t, rc.ToolInvocations[0].DurationUS, "the client runs a function call, so it has no time here")
}

func TestWriteSSEFrames(t *testing.T) {
	rec := httptest.NewRecorder()
	rc := NewDiffractLLMContextPool().Acquire(context.Background(), nil, rec)

	require.NoError(t, rc.WriteSSE("", []byte(`{"a":1}`)))
	require.NoError(t, rc.WriteSSE("error", []byte(`{"b":2}`)))

	want := "data: {\"a\":1}\n\nevent: error\ndata: {\"b\":2}\n\n"
	assert.Equal(t, want, rec.Body.String())
	assert.Equal(t, len(want), rc.ResponseBytes)
	assert.True(t, rec.Flushed)
}

// discardWriter stands in for net/http's buffered writer without allocating.
type discardWriter struct{ h http.Header }

func (d discardWriter) Header() http.Header             { return d.h }
func (discardWriter) Write(p []byte) (int, error)       { return len(p), nil }
func (discardWriter) WriteString(s string) (int, error) { return len(s), nil }
func (discardWriter) WriteHeader(int)                   {}
func (discardWriter) Flush()                            {}

func TestWriteSSEDoesNotAllocate(t *testing.T) {
	rc := NewDiffractLLMContextPool().Acquire(context.Background(), nil, discardWriter{h: http.Header{}})
	body := []byte(`{"id":"c1","object":"chat.completion.chunk","choices":[{"delta":{"content":"hi"}}]}`)

	allocs := testing.AllocsPerRun(100, func() { _ = rc.WriteSSE("", body) })
	assert.Zero(t, allocs, "a frame is written straight into the response writer")
}
