package metrics

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"diffractllm/internal/catalog"
	"diffractllm/internal/core/kinds"
)

var t0 = time.Date(2026, 10, 1, 10, 0, 0, 0, time.UTC)

// seedEvent is a written-to-disk event at t0+at with the given outcome.
func seedEvent(id string, at time.Duration, result EventResult, status int, latency time.Duration, provider string) *MetricEvent {
	e := &MetricEvent{
		SchemaVersion:   SchemaVersion,
		ID:              id,
		RequestID:       "request-" + id,
		Kind:            KindLLM,
		RequestKind:     kinds.ChatRequest,
		RequestEndpoint: "/openai/v1/chat/completions",
		Governance:      EventGovernance{ClientID: "acme"},
		Outcome:         EventOutcome{Result: result, HTTPStatus: status},
		Timing:          EventTiming{Start: t0.Add(at), TotalUS: latency.Microseconds()},
		PayloadState:    PayloadNone,
	}
	if provider != "" {
		e.CostNanoUSD = 1_500_000 // $0.0015
		e.Routing = &EventRouting{CredentialID: "cred-1", CredentialName: "openai-prod"}
		e.LLM = &EventLLM{RequestedModel: "gpt-4o", Provider: provider, Model: "gpt-4o",
			Usage: &kinds.Usage{InputTokens: 1284, OutputTokens: 902, CachedInputTokens: 512}}
	}
	return e
}

func seededEngine(t *testing.T) (*MetricsEngine, *DuckDBStore) {
	store := newTestStore(t)
	require.NoError(t, store.Write(context.Background(), []*MetricEvent{
		seedEvent("e1", 1*time.Minute, ResultOK, 200, 100*time.Millisecond, "openai"),
		seedEvent("e2", 2*time.Minute, ResultOK, 200, 200*time.Millisecond, "openai"),
		seedEvent("e3", 3*time.Minute, ResultOK, 200, 300*time.Millisecond, "azure"),
		seedEvent("e4", 31*time.Minute, ResultUpstreamError, 502, 400*time.Millisecond, "openai"),
		seedEvent("e5", 32*time.Minute, ResultRejected, 401, time.Millisecond, ""),
		seedEvent("e6", 33*time.Minute, ResultClientAbort, 200, 50*time.Millisecond, "azure"),
		seedEvent("old", -time.Hour, ResultOK, 200, time.Second, "openai"), // outside the range
	}))
	return newTestEngine(store, 10), store
}

func TestOverviewTiles(t *testing.T) {
	m, _ := seededEngine(t)
	tiles, err := m.GetOverviewTiles(context.Background(), t0, t0.Add(time.Hour))
	require.NoError(t, err)

	assert.Equal(t, int64(6), tiles.Requests)
	assert.Equal(t, int64(2), tiles.Errors) // upstream 502 + rejected 401
	assert.Equal(t, int64(1), tiles.ClientErrors)
	assert.Equal(t, int64(1), tiles.ServerErrors)
	assert.Equal(t, int64(1), tiles.Cancelled)
	assert.InDelta(t, 2.0/6, tiles.ErrorRate, 1e-9)
	assert.Equal(t, int64(5*2186), tiles.TotalTokens) // billed = in + out, five requests with usage
	assert.InDelta(t, 5*0.0015, tiles.SpendUSD, 1e-12)
	// The 1ms rejection never reached a provider, so it is not in the latency.
	assert.Greater(t, tiles.P95LatencyMS, 300.0)
	assert.LessOrEqual(t, tiles.P99LatencyMS, 400.0)
}

func TestBucketForFollowsBifrost(t *testing.T) {
	day := 24 * time.Hour
	for r, want := range map[time.Duration]time.Duration{
		time.Hour: time.Minute, 6 * time.Hour: 10 * time.Minute, day: time.Hour,
		3 * day: 8 * time.Hour, 7 * day: day, 29 * day: day, 30 * day: 3 * day, 90 * day: 7 * day,
	} {
		assert.Equal(t, want, bucketFor(r), "range %s", r)
	}
}

func TestRequestSummaryPicksTheBucketFromTheRange(t *testing.T) {
	m, _ := seededEngine(t)
	s, err := m.GetRequestSummaryByTime(context.Background(), t0, t0.Add(2*time.Hour), BucketView{})
	require.NoError(t, err)

	assert.Equal(t, 600.0, s.BucketSeconds) // 2h -> 10 minute bars
	require.Len(t, s.Points, 12)
	assert.Equal(t, t0, s.Points[0].T)
	assert.Equal(t, []ProviderCount{{"azure", 1, 0, 0}, {"openai", 2, 0, 0}}, s.Points[0].Providers)
	assert.Equal(t, []ModelCount{{"gpt-4o", 3, 0, 0}}, s.Points[0].Models)
	assert.Equal(t, []StatusCount{{200, 3}}, s.Points[0].Statuses)
	assert.Zero(t, s.Points[0].Errors)

	assert.Equal(t, t0.Add(30*time.Minute), s.Points[3].T)
	assert.Equal(t, int64(2), s.Points[3].Errors)
	assert.Equal(t, int64(1), s.Points[3].Cancelled)
	// The 401 never reached a provider; the cancelled request has no status of its own.
	assert.Equal(t, []ProviderCount{{"azure", 0, 0, 1}, {"openai", 0, 1, 0}}, s.Points[3].Providers)
	assert.Equal(t, []ModelCount{{"gpt-4o", 0, 1, 1}}, s.Points[3].Models)
	assert.Equal(t, []StatusCount{{401, 1}, {502, 1}}, s.Points[3].Statuses)

	empty := TimePoint{T: t0.Add(10 * time.Minute), Statuses: []StatusCount{}, Providers: []ProviderCount{}, Models: []ModelCount{}}
	assert.Equal(t, empty, s.Points[1], "[] in JSON, not null")
}

// Bars sit on clock minutes even when the range starts mid-minute; the first one is partial.
func TestRequestSummaryAlignsBarsToTheClock(t *testing.T) {
	m, _ := seededEngine(t)
	from := t0.Add(90 * time.Second) // 10:01:30
	s, err := m.GetRequestSummaryByTime(context.Background(), from, from.Add(time.Hour), BucketView{})
	require.NoError(t, err)

	assert.Equal(t, 60.0, s.BucketSeconds)
	require.Len(t, s.Points, 61)
	assert.Equal(t, t0.Add(time.Minute), s.Points[0].T)                          // 10:01
	assert.Empty(t, s.Points[0].Providers)                                       // e1 at 10:01:00 is before from
	assert.Equal(t, []ProviderCount{{"openai", 1, 0, 0}}, s.Points[1].Providers) // e2 at 10:02
	assert.Equal(t, from.Add(time.Hour), s.To)
}

func TestRequestLogsPageNewestFirst(t *testing.T) {
	m, _ := seededEngine(t)
	page, err := m.GetRequestLogsByTime(context.Background(), t0, t0.Add(time.Hour), 0, 2, RequestFilter{})
	require.NoError(t, err)

	assert.Equal(t, int64(6), page.Total)
	require.Len(t, page.Rows, 2)
	assert.Equal(t, "e6", page.Rows[0].ID)
	assert.Equal(t, "client_abort", page.Rows[0].Result)
	assert.Equal(t, "azure", page.Rows[0].Provider)
	assert.Equal(t, "e5", page.Rows[1].ID)
	assert.Equal(t, 401, page.Rows[1].HTTPStatus)
	assert.Empty(t, page.Rows[1].Provider, "rejected before routing: no provider")
	assert.Equal(t, time.UTC, page.Rows[0].StartedAt.Location())

	page, err = m.GetRequestLogsByTime(context.Background(), t0, t0.Add(time.Hour), 4, 2, RequestFilter{})
	require.NoError(t, err)
	require.Len(t, page.Rows, 2)
	r := page.Rows[1]
	assert.Equal(t, "e1", r.ID)
	assert.Equal(t, "request-e1", r.RequestID)
	assert.Equal(t, "openai", r.Provider)
	assert.Equal(t, "gpt-4o", r.Model)
	assert.Equal(t, 100.0, r.LatencyMS)
	assert.Equal(t, int64(1284), r.InputTokens)
	assert.Equal(t, int64(902), r.OutputTokens)
	assert.InDelta(t, 0.0015, r.CostUSD, 1e-12)
	assert.Equal(t, "acme", r.ClientID)

	page, err = m.GetRequestLogsByTime(context.Background(), t0, t0.Add(time.Hour), 50, 2, RequestFilter{})
	require.NoError(t, err)
	assert.Empty(t, page.Rows)
	assert.Equal(t, int64(6), page.Total, "a page past the end still knows the total")
}

func TestRequestLogsFilter(t *testing.T) {
	m, _ := seededEngine(t)
	ids := func(f RequestFilter) []string {
		page, err := m.GetRequestLogsByTime(context.Background(), t0, t0.Add(time.Hour), 0, 10, f)
		require.NoError(t, err)
		out := make([]string, len(page.Rows))
		for i, r := range page.Rows {
			out[i] = r.ID
		}
		assert.Equal(t, int64(len(out)), page.Total, "total follows the filter")
		return out
	}

	// Status uses the meanings the tiles count: a rejection is an error, an abort is not.
	assert.Equal(t, []string{"e5", "e4"}, ids(RequestFilter{Status: StatusError}))
	assert.Equal(t, []string{"e5"}, ids(RequestFilter{Status: StatusClientError}))
	assert.Equal(t, []string{"e4"}, ids(RequestFilter{Status: StatusServerError}))
	assert.Equal(t, []string{"e6"}, ids(RequestFilter{Status: StatusCancelled}))
	assert.Equal(t, []string{"e3", "e2", "e1"}, ids(RequestFilter{Status: StatusSuccess}))

	assert.Equal(t, []string{"e6", "e3"}, ids(RequestFilter{Provider: "azure"}))
	assert.Equal(t, []string{"e6", "e4", "e3", "e2", "e1"}, ids(RequestFilter{Model: "gpt-4o"}))
	assert.Len(t, ids(RequestFilter{ClientID: "acme"}), 6)
	assert.Empty(t, ids(RequestFilter{ClientID: "other"}))
	assert.Equal(t, []string{"e4"}, ids(RequestFilter{Status: StatusError, Provider: "openai"}))

	// Search ignores case and looks at the id, request id, client and both model names.
	assert.Equal(t, []string{"e4"}, ids(RequestFilter{Search: "REQUEST-E4"}))
	assert.Equal(t, []string{"e5"}, ids(RequestFilter{Search: "e5"}))
	assert.Len(t, ids(RequestFilter{Search: "ACME"}), 6)
	assert.Len(t, ids(RequestFilter{Search: "gpt"}), 5)
	assert.Empty(t, ids(RequestFilter{Search: "'; DROP TABLE events; --"}))
}

func TestRequestLogsRejectsAnUnknownStatus(t *testing.T) {
	m, _ := seededEngine(t)
	_, err := m.GetRequestLogsByTime(context.Background(), t0, t0.Add(time.Hour), 0, 10, RequestFilter{Status: "weird"})
	assert.ErrorIs(t, err, ErrInvalidQuery)
}

func TestRequestFilterOptions(t *testing.T) {
	m, _ := seededEngine(t)
	got, err := m.GetRequestFilterOptions(context.Background(), t0, t0.Add(time.Hour))
	require.NoError(t, err)

	assert.Equal(t, []string{"azure", "openai"}, got.Providers) // the rejection has none: no empty entry
	assert.Equal(t, []string{"gpt-4o"}, got.Models)
	assert.Equal(t, []string{"acme"}, got.Clients)
}

// Last use spans every retained event; the count only those since `since`.
func TestCredentialUsage(t *testing.T) {
	_, store := seededEngine(t)

	rows, err := store.GetCredentialUsage(context.Background(), "azure", t0)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, "cred-1", rows[0].CredentialID)
	assert.True(t, rows[0].LastUsedAt.Equal(t0.Add(33*time.Minute)))
	assert.Equal(t, int64(2), rows[0].Requests)

	rows, err = store.GetCredentialUsage(context.Background(), "", t0)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, int64(5), rows[0].Requests) // "old" is before t0; the rejected one has no credential
}

// Last use spans every retained event; the count only those since `since`.
func TestVirtualKeyLastUse(t *testing.T) {
	store := newTestStore(t)
	keyed := func(id string, at time.Duration, vk string) *MetricEvent {
		e := seedEvent(id, at, ResultOK, 200, time.Millisecond, "openai")
		e.Governance.VirtualKeyID = vk
		return e
	}
	require.NoError(t, store.Write(context.Background(), []*MetricEvent{
		keyed("a1", -2*time.Hour, "vk-a"),
		keyed("a2", 10*time.Minute, "vk-a"),
		keyed("b1", -30*time.Hour, "vk-b"),
		seedEvent("anon", 5*time.Minute, ResultRejected, 401, time.Millisecond, ""), // no key
	}))

	rows, err := store.GetVirtualKeyLastUse(context.Background(), t0.Add(-time.Hour))
	require.NoError(t, err)
	byID := map[string]VirtualKeyLastUse{}
	for _, r := range rows {
		byID[r.VirtualKeyID] = r
	}
	require.Len(t, byID, 2, "events without a key are not counted")
	assert.True(t, byID["vk-a"].LastUsedAt.Equal(t0.Add(10*time.Minute)))
	assert.Equal(t, int64(1), byID["vk-a"].Requests, "only a2 is inside the window")
	assert.True(t, byID["vk-b"].LastUsedAt.Equal(t0.Add(-30*time.Hour)), "last use is not limited to the window")
	assert.Equal(t, int64(0), byID["vk-b"].Requests)
}

func TestRequestDetailCanBeFoundByGatewayRequestID(t *testing.T) {
	store := newTestStore(t)
	e := seedEvent("event-1", 0, ResultOK, 200, time.Millisecond, "openai")
	e.RequestID = "gateway-request-1"
	require.NoError(t, store.Write(context.Background(), []*MetricEvent{e}))
	m := newTestEngine(store, 10)

	detail, err := m.GetRequestDetailByID(context.Background(), "gateway-request-1")
	require.NoError(t, err)
	assert.Equal(t, "event-1", detail.ID)
	assert.Equal(t, "gateway-request-1", detail.RequestID)
}

func TestRequestDetailRejectsAmbiguousGatewayRequestID(t *testing.T) {
	store := newTestStore(t)
	first := seedEvent("event-1", 0, ResultOK, 200, time.Millisecond, "openai")
	first.RequestID = "reused-request-id"
	second := seedEvent("event-2", time.Minute, ResultOK, 200, time.Millisecond, "openai")
	second.RequestID = "reused-request-id"
	require.NoError(t, store.Write(context.Background(), []*MetricEvent{first, second}))

	_, err := newTestEngine(store, 10).GetRequestDetailByID(context.Background(), "reused-request-id")
	assert.ErrorIs(t, err, ErrAmbiguousRequestID)
}

func TestRequestDetailWithCostBreakdown(t *testing.T) {
	store := newTestStore(t)
	in, out, cached := 2.5e-6, 10e-6, 1.25e-6
	e := seedEvent("d1", 0, ResultOK, 200, 900*time.Millisecond, "openai")
	e.LLM.UpstreamModel = "gpt-4o-2024-08-06"
	e.LLM.Pricing = &catalog.Pricing{InputCostPerToken: &in, OutputCostPerToken: &out, CacheReadInputTokenCost: &cached}
	e.Outcome.UpstreamHTTPStatus = 200
	require.NoError(t, store.Write(context.Background(), []*MetricEvent{e}))

	d, err := newTestEngine(store, 10).GetRequestDetailByID(context.Background(), "d1")
	require.NoError(t, err)

	assert.Equal(t, "gpt-4o-2024-08-06", d.Model.Upstream)
	assert.Equal(t, "openai-prod", d.Context.Credential)
	assert.Equal(t, int64(2186), d.Tokens.Billed)
	assert.Equal(t, int64(512), d.Tokens.CachedInput)
	assert.Equal(t, 200, d.Upstream.HTTPStatus)
	assert.Nil(t, d.Error)
	require.Len(t, d.Cost.Lines, 3)
	assert.Equal(t, catalog.CostLine{Item: "input", Quantity: 772, Unit: "token", UnitCost: in, CostUSD: 772 * in}, d.Cost.Lines[0])

	_, err = newTestEngine(store, 10).GetRequestDetailByID(context.Background(), "missing")
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestPayloadByIDOmitsBodiesNotKept(t *testing.T) {
	store := newTestStore(t)
	e := seedEvent("p1", 0, ResultOK, 200, time.Millisecond, "openai")
	e.Payload = &EventPayload{ClientRequest: json.RawMessage(`{"model":"gpt-4o"}`)}
	require.NoError(t, store.Write(context.Background(), []*MetricEvent{e}))
	m := newTestEngine(store, 10)

	p, err := m.GetPayloadByID(context.Background(), "p1")
	require.NoError(t, err)
	body, err := json.Marshal(p)
	require.NoError(t, err)
	assert.JSONEq(t, `{"client_request":{"model":"gpt-4o"}}`, string(body))

	_, err = m.GetPayloadByID(context.Background(), "missing")
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestReadsRejectBadQueries(t *testing.T) {
	m, _ := seededEngine(t)
	ctx := context.Background()

	_, err := m.GetOverviewTiles(ctx, t0, t0)
	assert.ErrorIs(t, err, ErrInvalidQuery)
	_, err = m.GetOverviewTiles(ctx, t0, t0.Add(91*24*time.Hour))
	assert.ErrorIs(t, err, ErrInvalidQuery)
	_, err = m.GetRequestSummaryByTime(ctx, t0, t0.Add(59*time.Minute), BucketView{}) // under the 1h minimum
	assert.ErrorIs(t, err, ErrInvalidQuery)
	_, err = m.GetRequestLogsByTime(ctx, t0, t0.Add(time.Hour), 0, 201, RequestFilter{})
	assert.ErrorIs(t, err, ErrInvalidQuery)
}

// governed is a seeded event charged to a key and budget.
func governed(id string, at time.Duration, vk, budget string, nano int64, result EventResult) *MetricEvent {
	e := seedEvent(id, at, result, 200, 100*time.Millisecond, "openai")
	e.Governance = EventGovernance{ClientID: "client-" + vk, VirtualKeyID: vk, BudgetID: budget}
	e.CostNanoUSD = nano
	return e
}

func governedEngine(t *testing.T) *MetricsEngine {
	store := newTestStore(t)
	require.NoError(t, store.Write(context.Background(), []*MetricEvent{
		governed("a1", 1*time.Minute, "vk-a", "b1", 1_000_000, ResultOK),
		governed("a2", 65*time.Minute, "vk-a", "b1", 2_000_000, ResultUpstreamError),
		governed("b1", 2*time.Minute, "vk-b", "b2", 5_000_000, ResultOK),
		seedEvent("anon", 3*time.Minute, ResultRejected, 401, time.Millisecond, ""), // no key: skipped
	}))
	return newTestEngine(store, 10)
}

func TestTopVirtualKeysRankBySpend(t *testing.T) {
	m := governedEngine(t)
	keys, err := m.GetTopVirtualKeys(context.Background(), t0, t0.Add(2*time.Hour), 10)
	require.NoError(t, err)

	require.Len(t, keys, 2)
	assert.Equal(t, "vk-b", keys[0].VirtualKeyID) // $0.005 beats $0.003
	assert.Equal(t, VirtualKeyUsage{
		VirtualKeyID: "vk-a", ClientID: "client-vk-a", Requests: 2, Errors: 1,
		Tokens: 2 * 2186, SpendUSD: 0.003, LastUsed: t0.Add(65 * time.Minute),
	}, keys[1])

	keys, err = m.GetTopVirtualKeys(context.Background(), t0, t0.Add(2*time.Hour), 1)
	require.NoError(t, err)
	require.Len(t, keys, 1)
	assert.Equal(t, "vk-b", keys[0].VirtualKeyID)
}

// One row per provider, biggest spend first; the rejection with no provider is left out.
func TestProviderUsage(t *testing.T) {
	m, _ := seededEngine(t)
	usage, err := m.GetProviderUsage(context.Background(), t0, t0.Add(time.Hour))
	require.NoError(t, err)

	require.Len(t, usage, 2)
	assert.Equal(t, "openai", usage[0].Provider)
	assert.Equal(t, int64(3), usage[0].Requests)
	assert.Equal(t, int64(3*2186), usage[0].Tokens)
	assert.InDelta(t, 3*0.0015, usage[0].SpendUSD, 1e-12)
	assert.Equal(t, "azure", usage[1].Provider)
	assert.Equal(t, int64(2), usage[1].Requests)
}

func TestBudgetSpendByTime(t *testing.T) {
	m := governedEngine(t)
	s, err := m.GetBudgetSpendByTime(context.Background(), "b1", t0, t0.Add(2*time.Hour), BucketView{})
	require.NoError(t, err)

	assert.Equal(t, "b1", s.BudgetID)
	assert.Equal(t, 600.0, s.BucketSeconds) // 2h -> 10 minute bars
	require.Len(t, s.Points, 12)
	assert.Equal(t, SpendPoint{T: t0, SpendUSD: 0.001, Requests: 1}, s.Points[0])
	assert.Equal(t, SpendPoint{T: t0.Add(60 * time.Minute), SpendUSD: 0.002, Requests: 1}, s.Points[6])
	assert.Zero(t, s.Points[1].SpendUSD) // b2's spend at 10:02 is not here

	s, err = m.GetBudgetSpendByTime(context.Background(), "nope", t0, t0.Add(2*time.Hour), BucketView{})
	require.NoError(t, err)
	require.Len(t, s.Points, 12)
	for _, p := range s.Points {
		assert.Zero(t, p.SpendUSD)
		assert.Zero(t, p.Requests)
	}
	assert.NotNil(t, s.Breakdown, "an empty breakdown is [], not null")
	assert.Empty(t, s.Breakdown)
}

// Each bucket's spend is also split by provider and model, so the UI can filter to one bucket or
// sum the whole range from a single response. A refused request has no provider and is left out.
func TestBudgetSpendBreakdown(t *testing.T) {
	store := newTestStore(t)
	mini := governed("m1", 3*time.Minute, "vk", "b9", 500_000, ResultOK)
	mini.LLM.Provider, mini.LLM.Model = "azure", "gpt-4o-mini"
	refused := seedEvent("rej", 4*time.Minute, ResultRejected, 400, time.Millisecond, "")
	refused.Governance = EventGovernance{BudgetID: "b9"}
	require.NoError(t, store.Write(context.Background(), []*MetricEvent{
		governed("g1", 1*time.Minute, "vk", "b9", 1_000_000, ResultOK),
		governed("g2", 2*time.Minute, "vk", "b9", 2_000_000, ResultOK),
		mini,
		governed("g3", 65*time.Minute, "vk", "b9", 4_000_000, ResultOK),
		refused,
	}))
	m := newTestEngine(store, 10)

	s, err := m.GetBudgetSpendByTime(context.Background(), "b9", t0, t0.Add(2*time.Hour), BucketView{})
	require.NoError(t, err)

	assert.InDelta(t, 0.0035, s.Points[0].SpendUSD, 1e-12)
	assert.EqualValues(t, 3, s.Points[0].Requests, "the refused request is not counted")
	assert.InDelta(t, 0.004, s.Points[6].SpendUSD, 1e-12)

	require.Len(t, s.Breakdown, 3)
	assert.Equal(t, "openai", s.Breakdown[0].Provider)
	assert.Equal(t, "gpt-4o", s.Breakdown[0].Model)
	assert.Equal(t, t0, s.Breakdown[0].T)
	assert.EqualValues(t, 2, s.Breakdown[0].Requests, "two events of one model share a row")
	assert.InDelta(t, 0.003, s.Breakdown[0].SpendUSD, 1e-12)
	assert.Equal(t, "azure", s.Breakdown[1].Provider, "the bigger spend comes first within a bucket")
	assert.Equal(t, "gpt-4o-mini", s.Breakdown[1].Model)
	assert.Equal(t, t0.Add(60*time.Minute), s.Breakdown[2].T)
}

func TestTopAndBudgetRejectBadQueries(t *testing.T) {
	m := governedEngine(t)
	ctx := context.Background()

	_, err := m.GetTopVirtualKeys(ctx, t0, t0.Add(time.Hour), 0)
	assert.ErrorIs(t, err, ErrInvalidQuery)
	_, err = m.GetTopVirtualKeys(ctx, t0, t0.Add(time.Hour), 51)
	assert.ErrorIs(t, err, ErrInvalidQuery)
	_, err = m.GetBudgetSpendByTime(ctx, "", t0, t0.Add(time.Hour), BucketView{})
	assert.ErrorIs(t, err, ErrInvalidQuery)
	_, err = m.GetBudgetSpendByTime(ctx, "b1", t0, t0.Add(30*time.Minute), BucketView{})
	assert.ErrorIs(t, err, ErrInvalidQuery)
}

// A viewer can ask for a bucket size and cut it on their own clock: days start at their midnight and
// hours at :00, even in a zone that is not a whole hour from UTC.
func TestBudgetSpendBucketsFollowTheViewersClock(t *testing.T) {
	kolkata, err := time.LoadLocation("Asia/Kolkata")
	require.NoError(t, err)
	store := newTestStore(t)
	require.NoError(t, store.Write(context.Background(), []*MetricEvent{
		governed("d1", 10*time.Minute, "vk", "b7", 1_000_000, ResultOK),              // 15:40 IST, Oct 1
		governed("d3", 10*time.Hour+30*time.Minute, "vk", "b7", 3_000_000, ResultOK), // 02:00 IST, Oct 2 (still Oct 1 in UTC)
		governed("d2", 24*time.Hour+10*time.Minute, "vk", "b7", 2_000_000, ResultOK), // 15:40 IST, Oct 2
	}))
	m := newTestEngine(store, 10)
	ctx := context.Background()

	s, err := m.GetBudgetSpendByTime(ctx, "b7", t0, t0.Add(72*time.Hour), BucketView{Bucket: 24 * time.Hour, Zone: kolkata})
	require.NoError(t, err)
	assert.Equal(t, 86_400.0, s.BucketSeconds)
	require.Len(t, s.Points, 4)
	assert.Equal(t, time.Date(2026, 9, 30, 18, 30, 0, 0, time.UTC), s.Points[0].T, "the first day starts at 00:00 IST")
	assert.EqualValues(t, 1, s.Points[0].Requests)
	assert.EqualValues(t, 2, s.Points[1].Requests, "02:00 IST on Oct 2 belongs to that day, not the UTC one")
	assert.InDelta(t, 0.005, s.Points[1].SpendUSD, 1e-12)

	u, err := m.GetBudgetSpendByTime(ctx, "b7", t0, t0.Add(72*time.Hour), BucketView{Bucket: 24 * time.Hour})
	require.NoError(t, err)
	assert.Equal(t, time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC), u.Points[0].T, "no zone means UTC days")
	assert.EqualValues(t, 2, u.Points[0].Requests)

	h, err := m.GetBudgetSpendByTime(ctx, "b7", t0.Add(7*time.Minute), t0.Add(3*time.Hour), BucketView{Bucket: time.Hour, Zone: kolkata})
	require.NoError(t, err)
	assert.Equal(t, time.Date(2026, 10, 1, 9, 30, 0, 0, time.UTC), h.Points[0].T, "hours start at :00 IST, which is :30 UTC")
}

func TestBudgetSpendRejectsABucketItCannotCut(t *testing.T) {
	m := governedEngine(t)
	ctx := context.Background()

	_, err := m.GetBudgetSpendByTime(ctx, "b1", t0, t0.Add(2*time.Hour), BucketView{Bucket: 90 * time.Second})
	assert.ErrorIs(t, err, ErrInvalidQuery, "only the drill-down sizes are allowed")

	_, err = m.GetBudgetSpendByTime(ctx, "b1", t0, t0.Add(30*24*time.Hour), BucketView{Bucket: time.Minute})
	assert.ErrorIs(t, err, ErrInvalidQuery, "a month of minutes is too many buckets")

	_, err = m.GetBudgetSpendByTime(ctx, "b1", t0, t0.Add(30*24*time.Hour), BucketView{Bucket: 24 * time.Hour})
	assert.NoError(t, err)
}

// The Overview chart drills the same way: a requested bar size, cut on the viewer's clock.
func TestRequestSummaryFollowsTheRequestedBucketAndZone(t *testing.T) {
	kolkata, err := time.LoadLocation("Asia/Kolkata")
	require.NoError(t, err)
	m, _ := seededEngine(t)
	ctx := context.Background()

	s, err := m.GetRequestSummaryByTime(ctx, t0, t0.Add(72*time.Hour), BucketView{Bucket: 24 * time.Hour, Zone: kolkata})
	require.NoError(t, err)
	assert.Equal(t, 86_400.0, s.BucketSeconds)
	require.Len(t, s.Points, 4)
	assert.Equal(t, time.Date(2026, 9, 30, 18, 30, 0, 0, time.UTC), s.Points[0].T, "days start at 00:00 IST")

	d, err := m.GetRequestSummaryByTime(ctx, t0, t0.Add(72*time.Hour), BucketView{})
	require.NoError(t, err)
	assert.Equal(t, (8 * time.Hour).Seconds(), d.BucketSeconds, "no options: the server picks, as before")

	_, err = m.GetRequestSummaryByTime(ctx, t0, t0.Add(2*time.Hour), BucketView{Bucket: 90 * time.Second})
	assert.ErrorIs(t, err, ErrInvalidQuery)
}

// The detail returns the tool calls the model made; a request with none has no tool_calls field.
func TestRequestDetailReturnsToolCalls(t *testing.T) {
	store := newTestStore(t)
	calls := []kinds.ToolInvocation{
		{API: kinds.ToolAPIChat, ResponseID: "chatcmpl-1", Type: "function", Executor: kinds.ToolExecutorClient,
			Name: "get_weather", CallID: "call_1", Status: kinds.ToolStatusCompleted},
		{API: kinds.ToolAPIChat, ResponseID: "chatcmpl-1", Type: "function", Executor: kinds.ToolExecutorClient,
			Name: "get_time", CallID: "call_2", Status: kinds.ToolStatusIncomplete},
	}
	with := seedEvent("t1", 0, ResultOK, 200, time.Second, "openai")
	with.LLM.ToolCalls = calls
	without := seedEvent("t2", 0, ResultOK, 200, time.Second, "openai")
	require.NoError(t, store.Write(context.Background(), []*MetricEvent{with, without}))

	d, err := newTestEngine(store, 10).GetRequestDetailByID(context.Background(), "t1")
	require.NoError(t, err)
	assert.Equal(t, []DetailToolCall{{ToolInvocation: calls[0], CalledIn: "t1"}, {ToolInvocation: calls[1], CalledIn: "t1"}}, d.ToolCalls)

	d, err = newTestEngine(store, 10).GetRequestDetailByID(context.Background(), "t2")
	require.NoError(t, err)
	assert.Empty(t, d.ToolCalls)
}

// The same session id under another key, or without a key, is another session.
func TestSessionInDetailAndLog(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()
	event := func(id, key, model, credential, affinity string, at time.Duration, status int) *MetricEvent {
		result := ResultOK
		if status >= 400 {
			result = ResultUpstreamError
		}
		e := seedEvent(id, at, result, status, time.Second, "openai")
		e.Governance.VirtualKeyID, e.LLM.RequestedModel, e.GatewayPod = key, model, "pod-1"
		e.Routing = &EventRouting{CredentialID: credential, CredentialName: credential,
			SessionID: "s/1 ?", Affinity: affinity, AffinitySource: "X-Session-Id"}
		return e
	}
	require.NoError(t, store.Write(ctx, []*MetricEvent{
		event("a1", "k1", "gpt-4o", "prod-3", "new", 0, 200),
		event("a2", "k1", "gpt-4o", "prod-3", "hit", time.Minute, 502),
		event("a3", "k1", "mini", "other", "new", 90*time.Second, 200), // a model has its own binding
		event("a4", "k1", "gpt-4o", "prod-2", "rebound", 2*time.Minute, 200),
		event("b1", "k2", "gpt-4o", "prod-9", "new", time.Minute, 200),
		event("n1", "", "gpt-4o", "prod-9", "new", time.Minute, 200),
		seedEvent("none", 0, ResultRejected, 401, time.Second, ""),
	}))
	m := newTestEngine(store, 10)

	d, err := m.GetRequestDetailByID(ctx, "a4")
	require.NoError(t, err)
	assert.Equal(t, "pod-1", d.Pod)
	s := d.Session
	require.NotNil(t, s)
	assert.Equal(t, []string{"s/1 ?", "rebound", "X-Session-Id"}, []string{s.ID, s.Affinity, s.Source})
	d, err = m.GetRequestDetailByID(ctx, "none")
	require.NoError(t, err)
	assert.Nil(t, d.Session)

	log := func(session string, offset, limit int) *RequestLogPage {
		page, err := m.GetRequestLogsByTime(ctx, t0, t0.Add(time.Hour), offset, limit, RequestFilter{Session: session})
		require.NoError(t, err)
		return page
	}
	page := log("a1", 0, 3)
	assert.Equal(t, int64(4), page.Total)
	require.Len(t, page.Rows, 3)
	row := page.Rows[0]
	assert.Equal(t, []string{"a4", "prod-2", "pod-1", "s/1 ?", "rebound"},
		[]string{row.ID, row.Credential, row.Pod, row.SessionID, row.Affinity})
	assert.Equal(t, int64(512), row.CachedTokens)
	assert.Equal(t, "a1", log("a4", 3, 3).Rows[0].ID)
	assert.Equal(t, int64(1), log("b1", 0, 10).Total)
	assert.Equal(t, int64(1), log("n1", 0, 10).Total)
	assert.Empty(t, log("none", 0, 10).Rows, "no session")
	assert.Empty(t, log("missing", 0, 10).Rows, "no such request")
}

func TestToolCallsFollowTheTurn(t *testing.T) {
	store := newTestStore(t)
	step := func(id, key string, at time.Duration, results []string, calls ...string) *MetricEvent {
		e := seedEvent(id, at, ResultOK, 200, time.Second, "openai")
		e.Governance.VirtualKeyID, e.LLM.ToolResults = key, results
		for _, c := range calls {
			e.LLM.ToolCalls = append(e.LLM.ToolCalls, kinds.ToolInvocation{CallID: c, Name: "tool-" + c, Executor: kinds.ToolExecutorClient})
		}
		return e
	}
	require.NoError(t, store.Write(context.Background(), []*MetricEvent{
		step("s1", "vk-1", 0, nil, "a", "b"),
		step("other", "vk-2", 2*time.Second, []string{"a"}, "a"),
		step("s2", "vk-1", 3*time.Second, []string{"a", "b"}, "c"),
		step("s3", "vk-1", 5*time.Second, []string{"a", "b", "c"}),
		// previous_response_id: each request holds only its newest result.
		step("p1", "vk-4", 20*time.Second, nil, "x"),
		step("p2", "vk-4", 22*time.Second, []string{"x"}, "y"),
		step("p3", "vk-4", 24*time.Second, []string{"y"}),
		// A model server that starts its ids again in each answer.
		step("r1", "vk-3", 10*time.Second, nil, "0"),
		step("r2", "vk-3", 13*time.Second, []string{"0"}, "0"),
		step("r3", "vk-3", 17*time.Second, []string{"0"}),
	}))
	list := func(id string) (out []string) {
		d, err := store.GetRequestDetailByID(context.Background(), id)
		require.NoError(t, err)
		for _, c := range d.ToolCalls {
			out = append(out, fmt.Sprintf("%s %s>%s %d", c.Name, c.CalledIn, c.ResultIn, c.DurationUS/1000))
		}
		return out
	}
	all := []string{"tool-a s1>s2 2000", "tool-b s1>s2 2000", "tool-c s2>s3 1000"}
	assert.Equal(t, all, list("s3"))
	assert.Equal(t, all, list("s2"))
	assert.Equal(t, all[:2], list("s1"))
	assert.Equal(t, []string{"tool-a other> 0"}, list("other"))
	assert.Equal(t, []string{"tool-0 r1>r2 2000"}, list("r1"))
	assert.Equal(t, []string{"tool-0 r1>r2 2000", "tool-0 r2>r3 3000"}, list("r2"))
	assert.Equal(t, []string{"tool-0 r1>r2 2000", "tool-0 r2>r3 3000"}, list("r3"))
	assert.Equal(t, []string{"tool-x p1>p2 1000", "tool-y p2>p3 1000"}, list("p3"))
}
