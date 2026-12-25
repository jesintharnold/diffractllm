package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"diffractllm/internal/config"
	"diffractllm/internal/core/kinds"
	"diffractllm/internal/engine/metrics"
)

var mt0 = time.Date(2026, 10, 1, 10, 0, 0, 0, time.UTC)

// metricsServer is the real route tree over a real DuckDB holding two events; nil engine = disabled.
func metricsServer(t *testing.T, enabled bool) http.Handler {
	t.Helper()
	gin.SetMode(gin.TestMode)
	ds := &DiffractLLMServer{logger: zap.NewNop(), config: &config.ServerConfig{}}

	if enabled {
		store := metrics.NewDuckDBStore(context.Background())
		require.NoError(t, store.Init(filepath.Join(t.TempDir(), "m.duckdb"), context.Background()))
		t.Cleanup(func() { _ = store.Close() })
		event := func(id string, at time.Duration, result metrics.EventResult, status int) *metrics.MetricEvent {
			return &metrics.MetricEvent{
				SchemaVersion: metrics.SchemaVersion, ID: id, Kind: metrics.KindLLM,
				RequestID:   "request-" + id,
				RequestKind: kinds.ChatRequest, RequestEndpoint: "/openai/v1/chat/completions",
				Outcome:      metrics.EventOutcome{Result: result, HTTPStatus: status},
				Timing:       metrics.EventTiming{Start: mt0.Add(at), TotalUS: 1000},
				PayloadState: metrics.PayloadNone,
			}
		}
		inSession := event("ses-1", -2*time.Hour, metrics.ResultOK, 200) // outside the range of the other tests
		inSession.GatewayPod = "pod-1"
		inSession.Routing = &metrics.EventRouting{CredentialName: "prod-1", SessionID: "s-1", Affinity: "new"}
		require.NoError(t, store.Write(context.Background(), []*metrics.MetricEvent{
			event("ok-1", time.Minute, metrics.ResultOK, 200),
			event("rej-1", 2*time.Minute, metrics.ResultRejected, 401),
			inSession,
		}))
		ds.SetMetrics(metrics.NewMetricsEngine(store, &config.MetricsEngineConfig{
			BufferCapacity: 10, FlushInterval: time.Hour, QueryTimeout: 5 * time.Second,
			MaxPage: 200, MaxWindow: 90 * 24 * time.Hour,
		}))
	}

	h, err := ds.routeHandlers()
	require.NoError(t, err)
	return h
}

func get(t *testing.T, h http.Handler, url string) (int, map[string]any) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, url, nil))
	var body map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body), rec.Body.String())
	return rec.Code, body
}

const hour = "from=2026-10-01T10:00:00Z&to=2026-10-01T11:00:00Z"

func TestMetricsEndpoints(t *testing.T) {
	h := metricsServer(t, true)

	code, body := get(t, h, "/v1/admin/metrics/stats?"+hour)
	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, 2.0, body["requests"])
	assert.Equal(t, 1.0, body["errors"])

	code, body = get(t, h, "/v1/admin/metrics/requests/summary?"+hour)
	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, 60.0, body["bucket_seconds"])
	assert.Len(t, body["points"], 60)

	code, body = get(t, h, "/v1/admin/metrics/requests?"+hour+"&limit=1")
	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, 2.0, body["total"])
	assert.Len(t, body["rows"], 1)

	code, body = get(t, h, "/v1/admin/metrics/requests?"+hour+"&status=error")
	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, 1.0, body["total"])
	assert.Equal(t, "rej-1", body["rows"].([]any)[0].(map[string]any)["id"])

	code, body = get(t, h, "/v1/admin/metrics/requests?"+hour+"&status=4xx")
	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, 1.0, body["total"])

	code, body = get(t, h, "/v1/admin/metrics/requests?"+hour+"&q=REQUEST-OK")
	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, 1.0, body["total"])

	code, body = get(t, h, "/v1/admin/metrics/requests/filters?"+hour)
	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, []any{}, body["providers"]) // seeded events were not routed: [] not null
	assert.Equal(t, []any{}, body["models"])
	assert.Equal(t, []any{}, body["clients"])

	code, body = get(t, h, "/v1/admin/metrics/requests/ok-1")
	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, "ok-1", body["id"])
	assert.Equal(t, "request-ok-1", body["request_id"])

	code, body = get(t, h, "/v1/admin/metrics/requests/request-ok-1")
	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, "ok-1", body["id"])

	code, _ = get(t, h, "/v1/admin/metrics/requests/missing")
	assert.Equal(t, http.StatusNotFound, code)

	code, _ = get(t, h, "/v1/admin/metrics/requests/ok-1/payload") // no body was kept
	assert.Equal(t, http.StatusNotFound, code)

	code, body = get(t, h, "/v1/admin/metrics/requests/ses-1")
	assert.Equal(t, http.StatusOK, code)
	session := body["session"].(map[string]any)
	assert.Equal(t, []any{"s-1", "new"}, []any{session["id"], session["affinity"]})

	code, body = get(t, h, "/v1/admin/metrics/requests?from=2026-10-01T07:30:00Z&to=2026-10-01T11:00:00Z&session=ses-1")
	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, 1.0, body["total"])
	assert.Equal(t, "s-1", body["rows"].([]any)[0].(map[string]any)["session_id"])

	code, body = get(t, h, "/v1/admin/metrics/virtual-keys/top?"+hour)
	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, []any{}, body["rows"]) // seeded events carry no key: [] not null

	code, body = get(t, h, "/v1/admin/metrics/virtual-keys/usage")
	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, []any{}, body["rows"]) // seeded events carry no key: [] not null

	code, body = get(t, h, "/v1/admin/metrics/credentials?provider=openai")
	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, []any{}, body["rows"]) // seeded events were not routed: [] not null

	code, body = get(t, h, "/v1/admin/metrics/budgets/b1?"+hour)
	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, "b1", body["budget_id"])
	assert.Equal(t, 60.0, body["bucket_seconds"])
	assert.Len(t, body["points"], 60)
	assert.Equal(t, []any{}, body["breakdown"]) // no spend for b1: [] not null
	point := body["points"].([]any)[0].(map[string]any)
	assert.Contains(t, point, "requests", "each bucket reports its request count")

	code, body = get(t, h, "/v1/admin/metrics/budgets/b1?from=2026-10-01T10:00:00Z&to=2026-10-04T10:00:00Z&bucket=86400&tz=Asia/Kolkata")
	assert.Equal(t, http.StatusOK, code, body)
	assert.Equal(t, 86400.0, body["bucket_seconds"])
	first := body["points"].([]any)[0].(map[string]any)
	assert.Equal(t, "2026-09-30T18:30:00Z", first["t"])

	for name, query := range map[string]string{
		"a bucket that is not a number": "bucket=day",
		"a bucket of zero":              "bucket=0",
		"a bucket that is not offered":  "bucket=90",
		"a zone that does not exist":    "bucket=3600&tz=Mars/Olympus",
	} {
		code, body = get(t, h, "/v1/admin/metrics/budgets/b1?from=2026-10-01T10:00:00Z&to=2026-10-02T10:00:00Z&"+query)
		assert.Equal(t, http.StatusBadRequest, code, name)
		assert.NotEmpty(t, body["error"], name)
	}
}

func TestMetricsEndpointsRejectBadParams(t *testing.T) {
	h := metricsServer(t, true)
	for _, url := range []string{
		"/v1/admin/metrics/stats", // no range
		"/v1/admin/metrics/stats?from=yesterday&to=2026-10-01T11:00:00Z",            // not RFC3339
		"/v1/admin/metrics/stats?from=2026-10-01T10:00:00Z&to=2026-10-01T10:30:00Z", // under 1h
		"/v1/admin/metrics/requests?" + hour + "&limit=abc",                         // not a number
		"/v1/admin/metrics/requests?" + hour + "&limit=500",                         // over max_page
		"/v1/admin/metrics/requests?" + hour + "&status=weird",                      // not a status
		"/v1/admin/metrics/virtual-keys/top?" + hour + "&limit=51",
	} {
		code, body := get(t, h, url)
		assert.Equal(t, http.StatusBadRequest, code, url)
		assert.NotEmpty(t, body["error"], url)
	}
}

func TestMetricsEndpointsAnswer503WhenDisabled(t *testing.T) {
	code, body := get(t, metricsServer(t, false), "/v1/admin/metrics/stats?"+hour)
	assert.Equal(t, http.StatusServiceUnavailable, code)
	assert.Equal(t, "metrics engine is disabled", body["error"])
}

func TestRequestSummaryTakesBucketAndZone(t *testing.T) {
	h := metricsServer(t, true)

	code, body := get(t, h, "/v1/admin/metrics/requests/summary?from=2026-10-01T10:00:00Z&to=2026-10-04T10:00:00Z&bucket=86400&tz=Asia/Kolkata")
	assert.Equal(t, http.StatusOK, code, body)
	assert.Equal(t, 86400.0, body["bucket_seconds"])
	first := body["points"].([]any)[0].(map[string]any)
	assert.Equal(t, "2026-09-30T18:30:00Z", first["t"], "days start at the viewer's midnight")

	for name, query := range map[string]string{
		"a bucket that is not a number": "bucket=day",
		"a bucket that is not offered":  "bucket=90",
		"a zone that does not exist":    "bucket=3600&tz=Mars/Olympus",
	} {
		code, body = get(t, h, "/v1/admin/metrics/requests/summary?from=2026-10-01T10:00:00Z&to=2026-10-02T10:00:00Z&"+query)
		assert.Equal(t, http.StatusBadRequest, code, name)
		assert.NotEmpty(t, body["error"], name)
	}
}
