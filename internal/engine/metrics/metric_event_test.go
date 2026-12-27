package metrics

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"diffractllm/internal/catalog"
	"diffractllm/internal/config"
	"diffractllm/internal/core/kinds"
	"diffractllm/internal/core/reqctx"
)

func TestStagesAreBackToBackAndSkipUnreachedSteps(t *testing.T) {
	var marks [reqctx.NumStages]time.Duration
	marks[reqctx.StageAuth] = 1 * time.Millisecond
	marks[reqctx.StageReadBody] = 3 * time.Millisecond
	marks[reqctx.StageParse] = 4 * time.Millisecond
	marks[reqctx.StageAdmission] = 6 * time.Millisecond
	marks[reqctx.StageRouting] = 7 * time.Millisecond
	marks[reqctx.StageUpstream] = 400 * time.Millisecond
	// unary request: no first token

	got := stages(marks, 900*time.Millisecond)
	require.Len(t, got, 7)
	assert.Equal(t, EventStage{Name: "auth", StartUS: 0, EndUS: 1000, DurationUS: 1000}, got[0])
	assert.Equal(t, EventStage{Name: "upstream", StartUS: 7000, EndUS: 400000, DurationUS: 393000}, got[5])
	assert.Equal(t, EventStage{Name: "response", StartUS: 400000, EndUS: 900000, DurationUS: 500000}, got[6])
	for i := 1; i < len(got); i++ {
		assert.Equal(t, got[i-1].EndUS, got[i].StartUS, "stage %s must start where %s ended", got[i].Name, got[i-1].Name)
	}
}

// A stage that is quicker than one step of the clock still ran.
func TestAStageBelowTheClockStepIsKept(t *testing.T) {
	rc := okContext()
	rc.StartedAt = time.Now().Add(time.Hour) // the clock has not moved yet
	for s := reqctx.StageAuth; s <= reqctx.StageUpstream; s++ {
		rc.Mark(s)
	}

	got := stages(rc.Marks, time.Second)
	require.Len(t, got, 7)
	assert.Equal(t, EventStage{Name: "auth"}, got[0])
	assert.Equal(t, "routing", got[4].Name)
}

func TestRejectedAtAuthHasOnlyTheAuthStage(t *testing.T) {
	assert.Nil(t, stages([reqctx.NumStages]time.Duration{}, time.Millisecond)) // auth failed: nothing marked

	var marks [reqctx.NumStages]time.Duration
	marks[reqctx.StageAuth] = time.Millisecond
	got := stages(marks, time.Millisecond)
	assert.Equal(t, []EventStage{{Name: "auth", StartUS: 0, EndUS: 1000, DurationUS: 1000}}, got)
}

// A streamed request's pipeline and TTFT reach the request detail screen.
func TestPipelineAndTTFTReachTheDetail(t *testing.T) {
	store := newTestStore(t)
	m := newTestEngine(store, 10)

	rc := okContext()
	rc.StartedAt = time.Now().Add(-time.Second)
	rc.Marks[reqctx.StageAuth] = 2 * time.Millisecond
	rc.Marks[reqctx.StageRouting] = 5 * time.Millisecond
	rc.Marks[reqctx.StageUpstream] = 300 * time.Millisecond
	rc.Marks[reqctx.StageFirstToken] = 450 * time.Millisecond
	m.AddMetricEvent(rc)
	_, err := m.flush(context.Background())
	require.NoError(t, err)

	var id string
	require.NoError(t, store.db.QueryRow(`SELECT id FROM events`).Scan(&id))
	d, err := store.GetRequestDetailByID(context.Background(), id)
	require.NoError(t, err)

	assert.Equal(t, 450.0, d.TTFTMS)
	require.Len(t, d.Pipeline, 5) // auth, routing, upstream, first_token, response
	assert.Equal(t, "first_token", d.Pipeline[3].Name)
	assert.Equal(t, int64(150000), d.Pipeline[3].DurationUS)
	assert.Equal(t, "response", d.Pipeline[4].Name)
}

// The tool rates travel in the stored pricing, so the detail's cost lines add up to the cost; the tool calls
// are a copy, taken before the context goes back to its pool.
func TestResponsesToolCostAndInvocationsReachTheDetail(t *testing.T) {
	store := newTestStore(t)
	m := newTestEngine(store, 10)

	in, out, session, imgIn, imgOut, search := 2.5e-6, 10e-6, 0.03, 5e-6, 40e-6, 0.035
	rc := okContext()
	rc.RequestKind = kinds.ResponsesRequest
	rc.Pricing = &catalog.Pricing{InputCostPerToken: &in, OutputCostPerToken: &out, CodeInterpreterCostPerSession: &session,
		SearchContextCostPerQueryMedium: &search, ImageGenTool: &catalog.Pricing{InputCostPerToken: &imgIn, OutputCostPerToken: &imgOut}}
	rc.Usage = &kinds.Usage{InputTokens: 100, OutputTokens: 50, TotalTokens: 150, SearchQueries: 2, SearchContextSize: "medium",
		CodeSessions: 1, ImageGenModel: "gpt-image-2", ImageGenTool: &kinds.Usage{InputTokens: 10, OutputTokens: 20, TotalTokens: 30}}
	rc.Cost = catalog.CalculateCost(*rc.Pricing, *rc.Usage)
	rc.ToolInvocations = []kinds.ToolInvocation{{API: kinds.ToolAPIResponses, ResponseID: "resp_1", ItemID: "ws_1", Type: "web_search", Executor: kinds.ToolExecutorProvider}}

	m.AddMetricEvent(rc)
	rc.ToolInvocations[0].Type = "changed after the request"
	_, err := m.flush(context.Background())
	require.NoError(t, err)

	var id, calls string
	require.NoError(t, store.db.QueryRow(`SELECT id, llm_tool_calls::VARCHAR FROM events`).Scan(&id, &calls))
	assert.JSONEq(t, `[{"api":"responses","response_id":"resp_1","item_id":"ws_1","type":"web_search","executor":"provider"}]`, calls)

	d, err := store.GetRequestDetailByID(context.Background(), id)
	require.NoError(t, err)
	var sum float64
	items := map[string]bool{}
	for _, line := range d.Cost.Lines {
		sum += line.CostUSD
		items[line.Item] = true
	}
	assert.InDelta(t, d.Cost.TotalUSD, sum, 1e-9)
	assert.InDelta(t, 0.1016, sum, 1e-9)
	assert.True(t, items["code_interpreter"] && items["search_query"] && items["image_gen_tool_output"], "%v", items)
}

func payloadEngine(t *testing.T, mode string, maxKB int) (*MetricsEngine, *DuckDBStore) {
	store := newTestStore(t)
	return NewMetricsEngine(store, &config.MetricsEngineConfig{
		BufferCapacity: 10, FlushInterval: time.Hour, QueryTimeout: 5 * time.Second,
		MaxPage: 200, MaxWindow: 90 * 24 * time.Hour, PayloadMode: mode, PayloadMaxKB: maxKB,
	}), store
}

// record sends one context through the engine and returns its event id.
func record(t *testing.T, m *MetricsEngine, store *DuckDBStore, rc *reqctx.DiffractLLMContext) string {
	t.Helper()
	m.AddMetricEvent(rc)
	_, err := m.flush(context.Background())
	require.NoError(t, err)
	var id string
	require.NoError(t, store.db.QueryRow(`SELECT id FROM events ORDER BY started_at DESC LIMIT 1`).Scan(&id))
	return id
}

func withBodies(rc *reqctx.DiffractLLMContext, req, res string) *reqctx.DiffractLLMContext {
	rc.BodyBytes = []byte(req)
	rc.ResponseBody = []byte(res)
	return rc
}

func TestPayloadModeNoneKeepsNothing(t *testing.T) {
	m, store := payloadEngine(t, config.PayloadModeNone, 64)
	id := record(t, m, store, withBodies(okContext(), `{"model":"gpt-4o"}`, `{"id":"r1"}`))

	_, err := m.GetPayloadByID(context.Background(), id)
	assert.ErrorIs(t, err, ErrNotFound)
	d, err := m.GetRequestDetailByID(context.Background(), id)
	require.NoError(t, err)
	assert.Equal(t, "none", d.PayloadState)
}

func TestPayloadModeErrorsOnlySkipsSuccesses(t *testing.T) {
	m, store := payloadEngine(t, config.PayloadModeErrorsOnly, 64)

	okID := record(t, m, store, withBodies(okContext(), `{"model":"gpt-4o"}`, `{"id":"r1"}`))
	_, err := m.GetPayloadByID(context.Background(), okID)
	assert.ErrorIs(t, err, ErrNotFound)

	rc := withBodies(rejectedContext(), "", `{"error":{"message":"invalid key"}}`)
	rejID := record(t, m, store, rc)
	p, err := m.GetPayloadByID(context.Background(), rejID)
	require.NoError(t, err)
	assert.Nil(t, p.ClientRequest) // rejected before the body was read
	assert.JSONEq(t, `{"error":{"message":"invalid key"}}`, string(p.ClientResponse))
}

func TestPayloadModeFullKeepsBothBodies(t *testing.T) {
	m, store := payloadEngine(t, config.PayloadModeFull, 64)
	id := record(t, m, store, withBodies(okContext(), `{"model":"gpt-4o"}`, `{"id":"r1"}`))

	p, err := m.GetPayloadByID(context.Background(), id)
	require.NoError(t, err)
	assert.JSONEq(t, `{"model":"gpt-4o"}`, string(p.ClientRequest))
	assert.JSONEq(t, `{"id":"r1"}`, string(p.ClientResponse))

	d, err := m.GetRequestDetailByID(context.Background(), id)
	require.NoError(t, err)
	assert.Equal(t, "ready", d.PayloadState)
}

// A body over the cap loses the middle of its long strings and stays JSON.
func TestOversizedBodyIsClippedNotDropped(t *testing.T) {
	m, store := payloadEngine(t, config.PayloadModeFull, 1)
	big := `{"messages":"` + strings.Repeat("x", 4096) + `"}`
	id := record(t, m, store, withBodies(okContext(), big, `{"id":"r1"}`))

	p, err := m.GetPayloadByID(context.Background(), id)
	require.NoError(t, err)
	var clipped struct{ Messages string }
	require.NoError(t, json.Unmarshal(p.ClientRequest, &clipped))
	assert.Contains(t, clipped.Messages, "xxx ... 3584 bytes cut ... xxx")

	d, err := m.GetRequestDetailByID(context.Background(), id)
	require.NoError(t, err)
	assert.Equal(t, "truncated", d.PayloadState)
}

// A client that sent something other than JSON must not fail the whole batch.
func TestMalformedBodyIsStoredAsAString(t *testing.T) {
	m, store := payloadEngine(t, config.PayloadModeFull, 64)
	id := record(t, m, store, withBodies(rejectedContext(), `{"model": oops`, `{"error":{}}`))

	p, err := m.GetPayloadByID(context.Background(), id)
	require.NoError(t, err)
	assert.Equal(t, `"{\"model\": oops"`, string(p.ClientRequest))
}

// The captured copy must not share memory with the request buffer the pool reuses.
func TestCapturedBodyIsACopy(t *testing.T) {
	m, _ := payloadEngine(t, config.PayloadModeFull, 64)
	rc := withBodies(okContext(), `{"a":1}`, `{"b":2}`)
	e := acquireMetricEvent()
	e.fill(rc)
	m.capturePayload(e, rc)

	rc.BodyBytes[2] = 'Z'
	assert.Equal(t, `{"a":1}`, string(e.Payload.ClientRequest))
}

func TestClipKeepsTheShape(t *testing.T) {
	long := strings.Repeat(`é\n\u00e9\"`, 5000)
	body := `{"messages":[{"role":"user","content":"first"},{"role":"tool","content":"` + long + `"},{"role":"user","content":"last"}]}`
	out, cut := clip([]byte(body), 16<<10)
	assert.True(t, cut)
	assert.LessOrEqual(t, len(out), 16<<10)
	var got struct{ Messages []struct{ Content string } }
	require.NoError(t, json.Unmarshal(out, &got))
	require.Len(t, got.Messages, 3)
	assert.Equal(t, "last", got.Messages[2].Content)
	assert.Regexp(t, `^é\\né".* \.\.\. \d+ bytes cut \.\.\. .*é"$`, strings.ReplaceAll(got.Messages[1].Content, "\n", `\n`))
	assert.NotContains(t, got.Messages[1].Content, "\uFFFD")

	for _, broken := range []string{`{"a":"` + long, strings.Repeat("[1],", 9000), `"\u` + strings.Repeat("x", 20000), strings.Repeat(`\`, 20001)} {
		out, cut = clip([]byte(broken), 16<<10)
		assert.True(t, cut)
		assert.Len(t, out, 16<<10)
	}
}

func TestBodiesOverTheMemoryLimitAreDropped(t *testing.T) {
	b := NewMetricEventBuffer(100)
	event := func(size int) *MetricEvent {
		return &MetricEvent{PayloadState: PayloadReady, Payload: &EventPayload{ClientRequest: make([]byte, size)}}
	}
	n, _ := b.Append(event(1))
	assert.Equal(t, 1, n)
	b.Append(event(maxPayloadBytes - 1))
	over := event(1)
	_, ok := b.Append(over)
	assert.True(t, ok, "the event stays")
	assert.Nil(t, over.Payload)
	assert.Equal(t, PayloadDropped, over.PayloadState)
	b.Drain()
	n, _ = b.Append(event(1))
	assert.Equal(t, 1, n)
}
