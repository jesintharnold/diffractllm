//go:build e2e

package server

import (
	"context"
	"database/sql"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	_ "github.com/duckdb/duckdb-go/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"diffractllm/internal/config"
	"diffractllm/internal/core/reqctx"
	"diffractllm/internal/engine/affinity"
	"diffractllm/internal/engine/metrics"
	"diffractllm/internal/engine/selection"
	"diffractllm/internal/settings"
)

type settingRows map[string][]byte

func (m settingRows) GetSettingOverrides(scope string) ([]byte, error) { return m[scope], nil }
func (m settingRows) SaveSettingOverrides(scope string, data []byte) error {
	m[scope] = data
	return nil
}
func (m settingRows) DeleteSettingOverrides(scope string) error { delete(m, scope); return nil }

func TestE2ESessionAffinity(t *testing.T) {
	gw := newResponsesGateway(t)
	reg := settings.NewRegistry(settingRows{})
	aff, err := affinity.New(affinity.NewMemory(), reg)
	require.NoError(t, err)
	gw.ds.selectionEngine = selection.NewSelectionEngine(gw.ds.CredentialPlane, aff)
	gw.ds.SetSettings(reg)
	require.NoError(t, gw.ds.HookEngine.AddPostCallHook(aff))

	dsn := filepath.Join(t.TempDir(), "f7.duckdb")
	events := metrics.NewDuckDBStore(context.Background())
	require.NoError(t, events.Init(dsn, context.Background()))
	engine := metrics.NewMetricsEngine(events, &config.MetricsEngineConfig{
		BufferCapacity: 1000, FlushInterval: time.Hour, PruneInterval: time.Hour, QueryTimeout: 5 * time.Second,
		EventsDays: 1, PayloadsDays: 1, MaxPage: 200, MaxWindow: 24 * time.Hour,
	})
	require.NoError(t, metrics.RegisterHooks(gw.ds.HookEngine, engine))
	require.NoError(t, engine.Start(context.Background()))
	done := &captureHook{ch: make(chan captured, 32)} // last hook: the binding is written when it fires
	require.NoError(t, gw.ds.HookEngine.AddPostCallHook(done))

	send := func(t *testing.T, key, path, body string, headers ...string) (int, http.Header) {
		t.Helper()
		req, err := http.NewRequest(http.MethodPost, gw.srv.URL+path, strings.NewReader(body))
		require.NoError(t, err)
		req.Header.Set("Authorization", "Bearer "+key)
		for i := 0; i < len(headers); i += 2 {
			req.Header.Set(headers[i], headers[i+1])
		}
		res, err := gw.srv.Client().Do(req)
		require.NoError(t, err)
		defer res.Body.Close()
		_, err = io.ReadAll(res.Body)
		require.NoError(t, err)
		gw.hook.next(t)
		done.next(t)
		return res.StatusCode, res.Header
	}
	const path = "/openai/v1/responses"
	create := func(t *testing.T, headers ...string) (int, http.Header) {
		return send(t, gw.key, path, createBody, headers...)
	}
	served := func(h http.Header) string { return h.Get(reqctx.HeaderCredentialID) }
	outcome := func(t *testing.T, want string, h http.Header) {
		t.Helper()
		assert.Equal(t, want, h.Get(affinity.HeaderOutcome))
	}
	save := func(t *testing.T, form string) {
		t.Helper()
		req, err := http.NewRequest(http.MethodPut, gw.srv.URL+"/v1/admin/settings/affinity", strings.NewReader(form))
		require.NoError(t, err)
		res, err := gw.srv.Client().Do(req)
		require.NoError(t, err)
		defer res.Body.Close()
		require.Equal(t, http.StatusOK, res.StatusCode)
	}

	t.Run("off by default, live once saved", func(t *testing.T) {
		_, h := create(t, "x-session-id", "s-off")
		assert.Empty(t, h.Get(affinity.HeaderOutcome))
		save(t, `{"session_affinity":true,"session_affinity_ttl_seconds":3600}`)
		_, h = create(t)
		outcome(t, "none", h)
		assert.Empty(t, h.Get(affinity.HeaderSession))
	})

	t.Run("a session stays on one credential", func(t *testing.T) {
		_, h := create(t, "x-claude-code-session-id", "s-stick")
		outcome(t, "new", h)
		assert.Equal(t, "s-stick", h.Get(affinity.HeaderSession))
		first := served(h)
		for range 6 {
			_, h = create(t, "x-claude-code-session-id", "s-stick")
			outcome(t, "hit", h)
			assert.Equal(t, first, served(h))
			_, _, _, auth, _ := gw.up.last()
			assert.Equal(t, "Bearer sk-"+first, auth)
		}
	})

	t.Run("a stream binds and follows too", func(t *testing.T) {
		gw.up.setStream(upstreamStream)
		body := `{"model":"openai/gpt-4.1","stream":true,"input":"hi"}`
		_, h := send(t, gw.key, path, body, "session-id", "s-stream")
		outcome(t, "new", h)
		first := served(h)
		_, h = send(t, gw.key, path, body, "session-id", "s-stream")
		outcome(t, "hit", h)
		assert.Equal(t, first, served(h))
	})

	t.Run("chat completions uses it too", func(t *testing.T) {
		body := `{"model":"openai/gpt-4.1","messages":[{"role":"user","content":"hi"}]}`
		_, h := send(t, gw.key, "/openai/v1/chat/completions", body, "x-session-id", "s-chat")
		outcome(t, "new", h)
		first := served(h)
		_, h = send(t, gw.key, "/openai/v1/chat/completions", body, "x-session-id", "s-chat")
		outcome(t, "hit", h)
		assert.Equal(t, first, served(h))
	})

	t.Run("a 429 moves the session and it stays moved", func(t *testing.T) {
		_, h := create(t, "x-session-id", "s-429")
		first := served(h)
		gw.up.fail("Bearer sk-"+first, http.StatusTooManyRequests)
		status, _ := create(t, "x-session-id", "s-429")
		assert.Equal(t, http.StatusTooManyRequests, status)
		status, h = create(t, "x-session-id", "s-429")
		assert.Equal(t, http.StatusOK, status)
		outcome(t, "rebound", h)
		second := served(h)
		assert.NotEqual(t, first, second)
		gw.up.fail("", 0)
		_, h = create(t, "x-session-id", "s-429")
		outcome(t, "hit", h)
		assert.Equal(t, second, served(h))
	})

	t.Run("opt-out and pin", func(t *testing.T) {
		_, h := create(t, "x-session-id", "s-pin")
		first := served(h)
		other := map[string]string{"cred-a": "cred-b", "cred-b": "cred-a"}[first]
		_, h = create(t, "x-session-id", "s-pin", affinity.HeaderOptOut, "off")
		outcome(t, "skipped", h)
		_, h = create(t, "x-session-id", "s-pin", reqctx.HeaderCredentialID, other)
		outcome(t, "pinned", h)
		assert.Equal(t, other, served(h))
		_, h = create(t, "x-session-id", "s-pin")
		outcome(t, "hit", h)
		assert.Equal(t, first, served(h))
	})

	t.Run("another virtual key does not share the session", func(t *testing.T) {
		_, h := create(t, "x-session-id", "s-tenant")
		outcome(t, "new", h)
		_, h = send(t, gw.otherKey, path, createBody, "x-session-id", "s-tenant")
		outcome(t, "new", h)
	})

	t.Run("DuckDB holds the outcome of each request", func(t *testing.T) {
		require.NoError(t, engine.Shutdown(context.Background()))
		db, err := sql.Open("duckdb", dsn)
		require.NoError(t, err)
		defer db.Close()
		rows, err := db.Query(`SELECT routing_affinity, routing_affinity_source, coalesce(routing_affinity_reason, '')
			FROM events WHERE routing_session_id = 's-429' ORDER BY started_at`)
		require.NoError(t, err)
		defer rows.Close()
		var got []string
		for rows.Next() {
			var a, s, r string
			require.NoError(t, rows.Scan(&a, &s, &r))
			got = append(got, a+"|"+s+"|"+r)
		}
		require.NoError(t, rows.Err())
		assert.Equal(t, []string{"new|X-Session-Id|", "hit|X-Session-Id|", "rebound|X-Session-Id|upstream_failure", "hit|X-Session-Id|"}, got)
	})
}
