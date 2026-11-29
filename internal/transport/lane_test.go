package transport

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"diffractllm/internal/core/errs"
	"diffractllm/internal/core/kinds"
	"diffractllm/internal/logging"
)

func TestNilLaneLetsEverythingThrough(t *testing.T) {
	var ln *lane
	require.NoError(t, ln.acquire())
	ln.release()
	assert.Zero(t, ln.concurrency())
	assert.Zero(t, ln.active())
	assert.Nil(t, newLane(0), "max_concurrency 0 means off")
}

func TestLaneRefusesAtOnceWhenFull(t *testing.T) {
	ln := newLane(2)
	require.NoError(t, ln.acquire())
	require.NoError(t, ln.acquire())
	assert.Equal(t, 2, ln.active())
	assert.ErrorIs(t, ln.acquire(), errLaneFull)

	ln.release()
	assert.NoError(t, ln.acquire(), "a freed place can be taken again")
}

func TestLaneNeverExceedsItsLimitUnderContention(t *testing.T) {
	const limit = 8
	ln := newLane(limit)
	var peak, current atomic.Int64
	var wg sync.WaitGroup
	for range 64 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 500 {
				if ln.acquire() != nil {
					continue
				}
				if n := current.Add(1); n > peak.Load() {
					peak.Store(n)
				}
				current.Add(-1)
				ln.release()
			}
		}()
	}
	wg.Wait()
	assert.LessOrEqual(t, peak.Load(), int64(limit))
	assert.Zero(t, ln.active(), "every acquire was released")
}

func TestLaneLimitIsCappedAtMaxConnsPerHost(t *testing.T) {
	cfg := testUpstreamConfig()
	cfg.MaxConnsPerHost, cfg.MaxConcurrency = 2, 4
	assert.Equal(t, 2, laneLimit(cfg, NetworkConfig{}, kinds.ProviderOpenAI, logging.For("test")))
}

func TestFullLaneReturnsProviderOverloadedAndCloseFreesIt(t *testing.T) {
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.(http.Flusher).Flush()
		<-release
	}))
	defer server.Close()
	defer close(release)

	cfg := testUpstreamConfig()
	cfg.MaxConcurrency = 1
	tr := NewTransport(cfg, map[kinds.Provider]*Upstream{kinds.ProviderOpenAI: upstreamFor(NetworkConfig{})})
	req := &DiffractLLMTransportRequest{Method: http.MethodPost, URL: server.URL, IsStreaming: true}

	first, derr := tr.ServeHTTP(transportRctx(t), req)
	require.Nil(t, derr)

	_, derr = tr.ServeHTTP(transportRctx(t), req)
	require.NotNil(t, derr, "the lane is full while the first stream is open")
	assert.Equal(t, errs.CodeProviderOverloaded, derr.Code)
	assert.Equal(t, http.StatusServiceUnavailable, derr.StatusCode)
	assert.Equal(t, 1, derr.RetryAfter)

	first.Body.Close()
	second, derr := tr.ServeHTTP(transportRctx(t), req)
	require.Nil(t, derr, "closing the stream frees its place")
	second.Body.Close()
}

func TestClosingABodyTwiceReleasesOnce(t *testing.T) {
	ln := newLane(2)
	require.NoError(t, ln.acquire())
	require.NoError(t, ln.acquire())
	b := newLimitedBody(io.NopCloser(strings.NewReader("x")), 64, nil, ln)
	require.NoError(t, b.Close())
	require.NoError(t, b.Close())
	assert.Equal(t, 1, ln.active(), "the second Close must not release again")
}
