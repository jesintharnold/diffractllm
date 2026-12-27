//go:build e2e

package server

import (
	"context"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"diffractllm/internal/config"
	"diffractllm/internal/engine/metrics"
)

func TestE2ERequestContent(t *testing.T) {
	gw := newResponsesGateway(t)
	events := metrics.NewDuckDBStore(context.Background())
	require.NoError(t, events.Init(filepath.Join(t.TempDir(), "content.duckdb"), context.Background()))
	engine := metrics.NewMetricsEngine(events, &config.MetricsEngineConfig{
		BufferCapacity: 100, FlushInterval: 20 * time.Millisecond, PruneInterval: time.Hour, QueryTimeout: 5 * time.Second,
		EventsDays: 1, PayloadsDays: 1, MaxPage: 200, MaxWindow: 24 * time.Hour, PayloadMode: config.PayloadModeFull, PayloadMaxKB: 256,
	})
	require.NoError(t, metrics.RegisterHooks(gw.ds.HookEngine, engine))
	gw.ds.SetMetrics(engine)
	require.NoError(t, engine.Start(context.Background()))
	t.Cleanup(func() { _ = engine.Shutdown(context.Background()) })
	h, err := gw.ds.routeHandlers()
	require.NoError(t, err)

	sent := 0.0
	send := func(t *testing.T, path, stream, body string) (detail, payload map[string]any) {
		t.Helper()
		gw.up.setStream(stream)
		code, _, out := gw.do(t, http.MethodPost, path, gw.key, "", body)
		require.Equal(t, http.StatusOK, code, string(out))
		gw.hook.next(t)
		sent++
		now := time.Now().UTC()
		list := "/v1/admin/metrics/requests?from=" + now.Add(-time.Hour).Format(time.RFC3339) + "&to=" + now.Add(time.Minute).Format(time.RFC3339)
		var id string
		require.Eventually(t, func() bool {
			_, page := get(t, h, list)
			if page["total"] != sent {
				return false
			}
			id = page["rows"].([]any)[0].(map[string]any)["id"].(string)
			return true
		}, 5*time.Second, 20*time.Millisecond)
		_, detail = get(t, h, "/v1/admin/metrics/requests/"+id)
		_, payload = get(t, h, "/v1/admin/metrics/requests/"+id+"/payload")
		return detail, payload
	}
	call := func(d map[string]any, i int) map[string]any { return d["tool_calls"].([]any)[i].(map[string]any) }

	t.Run("chat", func(t *testing.T) {
		first, payload := send(t, chatPath, sse(chunkToolA, chunkToolB, strings.ReplaceAll(chunkFinish, "%s", "tool_calls"), chunkUsage),
			`{"model":"openai/gpt-4o","stream":true,"messages":[{"role":"user","content":"weather?"}]}`)
		message := payload["client_response"].(map[string]any)["choices"].([]any)[0].(map[string]any)["message"].(map[string]any)
		fn := message["tool_calls"].([]any)[0].(map[string]any)["function"]
		assert.Equal(t, map[string]any{"name": "get_weather", "arguments": `{"ci`}, fn)
		assert.NotContains(t, call(first, 0), "result_in", "no result yet")

		second, payload := send(t, chatPath, sse(chunkText, chunkStop, chunkUsage),
			`{"model":"openai/gpt-4o","stream":true,"messages":[{"role":"user","content":"weather?"},`+
				`{"role":"assistant","tool_calls":[{"id":"call_1","type":"function","function":{"name":"get_weather","arguments":"{}"}}]},{"role":"tool","tool_call_id":"call_1","content":"sunny"}]}`)
		message = payload["client_response"].(map[string]any)["choices"].([]any)[0].(map[string]any)["message"].(map[string]any)
		assert.Equal(t, "hi", message["content"])
		assert.Equal(t, []any{"get_weather", first["id"], second["id"]}, []any{call(second, 0)["name"], call(second, 0)["called_in"], call(second, 0)["result_in"]})
		assert.Positive(t, call(second, 0)["duration_us"])

		again, _ := get(t, h, "/v1/admin/metrics/requests/"+first["id"].(string))
		require.Equal(t, http.StatusOK, again)
	})

	t.Run("responses", func(t *testing.T) {
		const done = `"output":[{"id":"ws_1","type":"web_search_call","status":"completed","action":{"type":"search","query":"paris"}},{"id":"fc_7","type":"function_call","status":"completed","call_id":"call_7","name":"get_time","arguments":"{}"}]`
		stream := "event: response.created\n" + `data: {"type":"response.created","response":{"id":"resp_t","status":"in_progress"}}` + "\n\n" +
			"event: response.output_item.added\n" + `data: {"type":"response.output_item.added","item":{"id":"ws_1","type":"web_search_call","status":"in_progress"}}` + "\n\n" +
			"event: response.output_item.done\n" + `data: {"type":"response.output_item.done","item":{"id":"ws_1","type":"web_search_call","status":"completed"}}` + "\n\n" +
			"event: response.output_item.done\n" + `data: {"type":"response.output_item.done","item":{"id":"fc_7","type":"function_call","status":"completed","call_id":"call_7","name":"get_time"}}` + "\n\n" +
			"event: response.completed\n" + `data: {"type":"response.completed","response":{"id":"resp_t","status":"completed",` + done + `,"usage":{"input_tokens":1,"output_tokens":1,"total_tokens":2}}}` + "\n\n"
		first, payload := send(t, "/openai/v1/responses", stream, `{"model":"openai/gpt-4.1","stream":true,"input":"time in paris?"}`)
		answer := payload["client_response"].(map[string]any)
		assert.Len(t, answer["output"], 2)
		assert.NotEqual(t, "resp_t", answer["id"], "the client's id, not the provider's")
		assert.Positive(t, call(first, 0)["duration_us"], "the provider's tool is timed")
		assert.NotContains(t, call(first, 1), "duration_us")

		second, _ := send(t, "/openai/v1/responses", upstreamStream, `{"model":"openai/gpt-4.1","stream":true,"previous_response_id":"`+answer["id"].(string)+
			`","input":[{"type":"function_call_output","call_id":"call_7","output":"12:00"}]}`)
		assert.Len(t, second["tool_calls"], 3, "the two of the step before, and its own")
		assert.Equal(t, second["id"], call(second, 1)["result_in"])
	})
}
