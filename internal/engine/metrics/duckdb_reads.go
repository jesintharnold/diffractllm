package metrics

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/bytedance/sonic"

	"diffractllm/internal/catalog"
	"diffractllm/internal/core/kinds"
)

const (
	isError       = `outcome_result NOT IN ('ok', 'client_abort')`
	isClientError = isError + ` AND outcome_http_status BETWEEN 400 AND 499`
	isServerError = isError + ` AND outcome_http_status NOT BETWEEN 400 AND 499`
	isCancelled   = `outcome_result = 'client_abort'`
)

func usd(nano int64) float64 { return float64(nano) / 1e9 }
func ms(us int64) float64    { return float64(us) / 1e3 }

func (ds *DuckDBStore) GetOverviewTiles(ctx context.Context, from, to time.Time) (*OverviewTiles, error) {
	q := `SELECT count(*),
		count(*) FILTER (` + isClientError + `),
		count(*) FILTER (` + isServerError + `),
		count(*) FILTER (` + isCancelled + `),
		quantile_cont(timing_total_us, 0.95) FILTER (routing_credential_id IS NOT NULL),
		quantile_cont(timing_total_us, 0.99) FILTER (routing_credential_id IS NOT NULL),
		coalesce(sum(coalesce(usage_input_tokens, 0) + coalesce(usage_output_tokens, 0)), 0)::BIGINT,
		coalesce(sum(cost_nano_usd), 0)::BIGINT
	FROM events WHERE started_at >= $1 AND started_at < $2`

	var t OverviewTiles
	var p95, p99 sql.NullFloat64
	var nano int64
	if err := ds.db.QueryRowContext(ctx, q, from, to).Scan(
		&t.Requests, &t.ClientErrors, &t.ServerErrors, &t.Cancelled, &p95, &p99, &t.TotalTokens, &nano); err != nil {
		return nil, fmt.Errorf("overview tiles: %w", err)
	}
	t.Errors = t.ClientErrors + t.ServerErrors
	if t.Requests > 0 {
		t.ErrorRate = float64(t.Errors) / float64(t.Requests)
	}
	t.P95LatencyMS = p95.Float64 / 1e3
	t.P99LatencyMS = p99.Float64 / 1e3
	t.SpendUSD = usd(nano)
	return &t, nil
}

func (ds *DuckDBStore) GetRequestSummaryByTime(ctx context.Context, from, to time.Time, bucket time.Duration, loc *time.Location) (*TimeSummary, error) {
	// One scan counts every bar three times: by status, by provider and by model.
	q := `WITH e AS (
		SELECT (epoch_us(started_at) - $1) // $2 AS idx, outcome_result, outcome_http_status AS status,
			coalesce(llm_provider, '') AS provider, coalesce(llm_model, '') AS model
		FROM events WHERE started_at >= $3 AND started_at < $4)
	SELECT idx, grouping(provider), grouping(model), coalesce(status, 0), coalesce(provider, ''), coalesce(model, ''),
		count(*) FILTER (outcome_result = 'ok'),
		count(*) FILTER (` + isError + `),
		count(*) FILTER (` + isCancelled + `)
	FROM e GROUP BY GROUPING SETS ((idx, status), (idx, provider), (idx, model))
	ORDER BY idx, 4, 5, 6`

	start, n := bucketStartIn(from, to, bucket, loc)
	s := &TimeSummary{From: from, To: to, BucketSeconds: bucket.Seconds(), Points: make([]TimePoint, n)}
	for i := range s.Points {
		s.Points[i] = TimePoint{T: start.Add(time.Duration(i) * bucket),
			Statuses: []StatusCount{}, Providers: []ProviderCount{}, Models: []ModelCount{}}
	}

	rows, err := ds.db.QueryContext(ctx, q, start.UnixMicro(), bucket.Microseconds(), from, to)
	if err != nil {
		return nil, fmt.Errorf("request summary: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var idx, ok, errs, cancelled int64
		var notProvider, notModel, status int
		var provider, model string
		if err := rows.Scan(&idx, &notProvider, &notModel, &status, &provider, &model, &ok, &errs, &cancelled); err != nil {
			return nil, fmt.Errorf("request summary: %w", err)
		}
		p := &s.Points[idx]
		switch {
		case notProvider == 0:
			if provider != "" {
				p.Providers = append(p.Providers, ProviderCount{provider, ok, errs, cancelled})
			}
		case notModel == 0:
			if model != "" {
				p.Models = append(p.Models, ModelCount{model, ok, errs, cancelled})
			}
		default:
			p.Errors += errs
			p.Cancelled += cancelled
			if ok+errs > 0 {
				p.Statuses = append(p.Statuses, StatusCount{status, ok + errs})
			}
		}
	}
	return s, rows.Err()
}

// where builds the WHERE clause for the log over [from, to), returning it with its arguments.
func (f RequestFilter) where(from, to time.Time) (string, []any) {
	args := []any{from, to}
	arg := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}
	clauses := []string{"started_at >= $1", "started_at < $2"}
	switch f.Status {
	case StatusSuccess:
		clauses = append(clauses, "outcome_result = 'ok'")
	case StatusError:
		clauses = append(clauses, isError)
	case StatusClientError:
		clauses = append(clauses, isClientError)
	case StatusServerError:
		clauses = append(clauses, isServerError)
	case StatusCancelled:
		clauses = append(clauses, isCancelled)
	}
	if f.Provider != "" {
		clauses = append(clauses, "llm_provider = "+arg(f.Provider))
	}
	if f.Model != "" {
		clauses = append(clauses, "coalesce(llm_model, llm_requested_model, '') = "+arg(f.Model))
	}
	if f.ClientID != "" {
		clauses = append(clauses, "governance_client_id = "+arg(f.ClientID))
	}
	if f.Search != "" {
		needle := arg(strings.ToLower(f.Search))
		clauses = append(clauses, `(contains(lower(id), `+needle+`) OR contains(lower(coalesce(request_id, '')), `+needle+`)
			OR contains(lower(coalesce(governance_client_id, '')), `+needle+`)
			OR contains(lower(coalesce(llm_requested_model, '')), `+needle+`) OR contains(lower(coalesce(llm_model, '')), `+needle+`))`)
	}
	if f.Session != "" {
		// Two virtual keys can send the same session id, so the session is named by one of its requests.
		id := arg(f.Session)
		clauses = append(clauses, "routing_session_id = (SELECT routing_session_id FROM events WHERE id = "+id+")",
			"coalesce(governance_virtual_key_id, '') = (SELECT coalesce(governance_virtual_key_id, '') FROM events WHERE id = "+id+")")
	}
	return strings.Join(clauses, " AND "), args
}

func (ds *DuckDBStore) GetRequestLogsByTime(ctx context.Context, from, to time.Time, offset, limit int, filter RequestFilter) (*RequestLogPage, error) {
	where, args := filter.where(from, to)
	page := &RequestLogPage{Rows: make([]RequestLogRow, 0, limit)}
	// Counted on its own: count(*) OVER () would read every column of every match to return one page.
	if err := ds.db.QueryRowContext(ctx, "SELECT count(*) FROM events WHERE "+where, args...).Scan(&page.Total); err != nil {
		return nil, fmt.Errorf("request logs: %w", err)
	}
	args = append(args, limit, offset)
	q := `SELECT id, coalesce(request_id, ''), started_at, coalesce(request_kind, ''), coalesce(llm_provider, ''),
		coalesce(llm_model, llm_requested_model, ''), timing_total_us, coalesce(usage_input_tokens, 0), coalesce(usage_output_tokens, 0), cost_nano_usd,
		outcome_http_status, outcome_result, coalesce(governance_client_id, ''), coalesce(usage_cached_input_tokens, 0),
		coalesce(routing_credential_name, ''), coalesce(gateway_pod, ''), coalesce(routing_session_id, ''),
		coalesce(routing_affinity, ''), coalesce(routing_affinity_reason, '')
	FROM events WHERE ` + where + fmt.Sprintf(`
	ORDER BY started_at DESC, id DESC LIMIT $%d OFFSET $%d`, len(args)-1, len(args))

	rows, err := ds.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("request logs: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var r RequestLogRow
		var latencyUS, nano int64
		if err := rows.Scan(&r.ID, &r.RequestID, &r.StartedAt, &r.RequestKind, &r.Provider, &r.Model, &latencyUS, &r.InputTokens,
			&r.OutputTokens, &nano, &r.HTTPStatus, &r.Result, &r.ClientID, &r.CachedTokens,
			&r.Credential, &r.Pod, &r.SessionID, &r.Affinity, &r.AffinityReason); err != nil {
			return nil, fmt.Errorf("request logs: %w", err)
		}
		r.StartedAt = r.StartedAt.UTC()
		r.LatencyMS = ms(latencyUS)
		r.CostUSD = usd(nano)
		page.Rows = append(page.Rows, r)
	}
	return page, rows.Err()
}

const maxFilterOptions = 200

func (ds *DuckDBStore) GetRequestFilterOptions(ctx context.Context, from, to time.Time) (*RequestFilterOptions, error) {
	out := &RequestFilterOptions{}
	for _, c := range []struct {
		expr string
		dst  *[]string
	}{
		{"llm_provider", &out.Providers},
		{"coalesce(llm_model, llm_requested_model)", &out.Models},
		{"governance_client_id", &out.Clients},
	} {
		values, err := ds.distinct(ctx, c.expr, from, to)
		if err != nil {
			return nil, err
		}
		*c.dst = values
	}
	return out, nil
}

// distinct lists the non-empty values of expr over [from, to), sorted. expr is always one of
// the constants above, never request input.
func (ds *DuckDBStore) distinct(ctx context.Context, expr string, from, to time.Time) ([]string, error) {
	rows, err := ds.db.QueryContext(ctx, fmt.Sprintf(
		`SELECT DISTINCT %[1]s AS v FROM events WHERE started_at >= $1 AND started_at < $2 AND %[1]s <> '' ORDER BY v LIMIT %d`,
		expr, maxFilterOptions), from, to)
	if err != nil {
		return nil, fmt.Errorf("request filter options: %w", err)
	}
	defer rows.Close()

	values := []string{}
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, fmt.Errorf("request filter options: %w", err)
		}
		values = append(values, v)
	}
	return values, rows.Err()
}

// GetRequestDetailByRequestID resolves a gateway request ID only when it identifies
// one event. Client-supplied X-Request-ID values are not guaranteed to be unique.
func (ds *DuckDBStore) GetRequestDetailByRequestID(ctx context.Context, requestID string) (*RequestDetail, error) {
	rows, err := ds.db.QueryContext(ctx, `
		SELECT id FROM events WHERE request_id = $1
		ORDER BY started_at DESC, id DESC LIMIT 2`, requestID)
	if err != nil {
		return nil, fmt.Errorf("request detail by request id %s: %w", requestID, err)
	}
	defer rows.Close()

	ids := make([]string, 0, 2)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("request detail by request id %s: %w", requestID, err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("request detail by request id %s: %w", requestID, err)
	}
	if len(ids) == 0 {
		return nil, ErrNotFound
	}
	if len(ids) > 1 {
		return nil, ErrAmbiguousRequestID
	}
	return ds.GetRequestDetailByID(ctx, ids[0])
}

func (ds *DuckDBStore) GetRequestDetailByID(ctx context.Context, id string) (*RequestDetail, error) {
	q := `SELECT id, coalesce(request_id, ''), started_at, coalesce(request_kind, ''), request_endpoint,
		outcome_result, outcome_http_status, timing_total_us, coalesce(timing_ttfb_us, 0), coalesce(timing_ttft_us, 0),
		coalesce(outcome_error_code, ''), coalesce(outcome_error_category, ''), coalesce(outcome_error_message, ''),
		coalesce(llm_requested_model, ''), coalesce(llm_provider, ''), coalesce(llm_model, ''),
		coalesce(llm_upstream_model, ''), coalesce(llm_stream, false), coalesce(llm_finish_reason, ''),
		coalesce(usage_input_tokens, 0), coalesce(usage_output_tokens, 0), coalesce(usage_cached_input_tokens, 0),
		coalesce(usage_cache_creation_tokens, 0), coalesce(usage_reasoning_tokens, 0),
		coalesce(governance_virtual_key_id, ''), coalesce(governance_client_id, ''), coalesce(governance_budget_id, ''),
		coalesce(routing_credential_name, ''), coalesce(routing_mode, ''),
		coalesce(outcome_upstream_http_status, 0), coalesce(routing_attempts, 0),
		cost_nano_usd, coalesce(timing_stages::VARCHAR, ''), coalesce(llm_pricing::VARCHAR, ''),
		coalesce(usage_detail::VARCHAR, ''), coalesce(headers::VARCHAR, ''), payload_state,
		coalesce(llm_tool_calls::VARCHAR, ''), coalesce(gateway_pod, ''),
		coalesce(routing_session_id, ''), coalesce(routing_affinity, ''), coalesce(routing_affinity_source, ''),
		coalesce(routing_affinity_reason, ''), coalesce(llm_tool_results::VARCHAR, '')
	FROM events WHERE id = $1`

	var d RequestDetail
	var e DetailError
	var s DetailSession
	var latencyUS, ttfbUS, ttftUS, nano int64
	var stages, pricing, usage, headers, toolCalls, toolResults string
	err := ds.db.QueryRowContext(ctx, q, id).Scan(
		&d.ID, &d.RequestID, &d.StartedAt, &d.RequestKind, &d.Endpoint,
		&d.Result, &d.HTTPStatus, &latencyUS, &ttfbUS, &ttftUS,
		&e.Code, &e.Category, &e.Message,
		&d.Model.Requested, &d.Model.Provider, &d.Model.Model,
		&d.Model.Upstream, &d.Model.Stream, &d.Model.FinishReason,
		&d.Tokens.Input, &d.Tokens.Output, &d.Tokens.CachedInput,
		&d.Tokens.CacheCreation, &d.Tokens.Reasoning,
		&d.Context.VirtualKeyID, &d.Context.ClientID, &d.Context.BudgetID,
		&d.Context.Credential, &d.Context.RoutingMode,
		&d.Upstream.HTTPStatus, &d.Upstream.Attempts,
		&nano, &stages, &pricing, &usage, &headers, &d.PayloadState, &toolCalls, &d.Pod,
		&s.ID, &s.Affinity, &s.Source, &s.Reason, &toolResults)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("request detail %s: %w", id, err)
	}

	d.StartedAt = d.StartedAt.UTC()
	d.LatencyMS = ms(latencyUS)
	d.TTFBMS = ms(ttfbUS)
	d.TTFTMS = ms(ttftUS)
	d.Tokens.Billed = d.Tokens.Input + d.Tokens.Output
	d.Cost.TotalUSD = usd(nano)
	if e != (DetailError{}) {
		d.Error = &e
	}
	if s.ID != "" {
		d.Session = &s
	}
	if headers != "" {
		if err := sonic.UnmarshalString(headers, &d.Upstream.Headers); err != nil {
			return nil, fmt.Errorf("request detail %s headers: %w", id, err)
		}
		d.Upstream.RequestID = cmp.Or(d.Upstream.Headers["x-request-id"], d.Upstream.Headers["apim-request-id"])
	}
	if stages != "" {
		if err := sonic.UnmarshalString(stages, &d.Pipeline); err != nil {
			return nil, fmt.Errorf("request detail %s stages: %w", id, err)
		}
	}
	if toolCalls != "" || toolResults != "" {
		resultIDs := []string{}
		if toolResults != "" {
			if err := sonic.UnmarshalString(toolResults, &resultIDs); err != nil {
				return nil, fmt.Errorf("request detail %s tool results: %w", id, err)
			}
		}
		if d.ToolCalls, err = ds.toolCalls(ctx, &d, resultIDs); err != nil {
			return nil, fmt.Errorf("request detail %s tool calls: %w", id, err)
		}
	}
	if pricing != "" && usage != "" {
		var p catalog.Pricing
		var u kinds.Usage
		if err := sonic.UnmarshalString(pricing, &p); err != nil {
			return nil, fmt.Errorf("request detail %s pricing: %w", id, err)
		}
		if err := sonic.UnmarshalString(usage, &u); err != nil {
			return nil, fmt.Errorf("request detail %s usage: %w", id, err)
		}
		d.Cost.Lines = catalog.CostBreakdown(p, u)
	}
	return &d, nil
}

const (
	toolCallWindow   = 24 * time.Hour
	maxToolCallSteps = 200
	maxTurnLookups   = 50
)

type madeCall struct {
	CallID  string `json:"call_id"`
	Request string `json:"request"`
	At      int64  `json:"at"`
}

// toolTurn is what a walk back through the requests of one turn has found so far.
type toolTurn struct {
	calls  []DetailToolCall
	made   []madeCall
	ended  map[string]time.Time // by request
	open   []string             // results whose call is not found yet
	known  []string             // every result id looked for
	before time.Time
}

func (ds *DuckDBStore) toolCalls(ctx context.Context, d *RequestDetail, resultIDs []string) ([]DetailToolCall, error) {
	turn := &toolTurn{
		ended: map[string]time.Time{}, open: resultIDs, known: slices.Clone(resultIDs),
		before: d.StartedAt.Add(time.Microsecond),
	}
	for range maxTurnLookups {
		more, err := ds.findCalls(ctx, d, turn)
		if err != nil {
			return nil, err
		}
		if !more {
			break
		}
	}
	if len(turn.calls) == 0 {
		return nil, nil
	}
	return turn.calls, ds.findResults(ctx, d, turn)
}

// findCalls goes back from the newest request: some model servers use a call id again, so an id means its
// latest call. more is true at a request with new result ids, as each has with previous_response_id.
func (ds *DuckDBStore) findCalls(ctx context.Context, d *RequestDetail, turn *toolTurn) (more bool, err error) {
	ids, err := sonic.MarshalString(turn.open)
	if err != nil {
		return false, err
	}
	rows, err := ds.db.QueryContext(ctx, `SELECT id, started_at, timing_total_us, llm_tool_calls::VARCHAR, coalesce(llm_tool_results::VARCHAR, '[]')
	FROM events
	WHERE llm_tool_calls IS NOT NULL AND started_at >= $1 AND started_at < $2
		AND governance_virtual_key_id IS NOT DISTINCT FROM $3
		AND (id = $4 OR list_has_any(json_extract_string(llm_tool_calls, '$[*].call_id'), from_json($5, '["VARCHAR"]')))
	ORDER BY started_at DESC, id = $4 DESC LIMIT $6`,
		d.StartedAt.Add(-toolCallWindow), turn.before, nullCheck(d.Context.VirtualKeyID), d.ID, ids, maxToolCallSteps)
	if err != nil {
		return false, err
	}
	defer rows.Close()

	for rows.Next() && !more {
		var id, rawCalls, rawResults string
		var at time.Time
		var tookUS int64
		var calls []kinds.ToolInvocation
		var results []string
		if err := rows.Scan(&id, &at, &tookUS, &rawCalls, &rawResults); err != nil {
			return false, err
		}
		if err := errors.Join(sonic.UnmarshalString(rawCalls, &calls), sonic.UnmarshalString(rawResults, &results)); err != nil {
			return false, err
		}
		if id != d.ID {
			left := slices.DeleteFunc(slices.Clone(turn.open), func(open string) bool {
				return slices.ContainsFunc(calls, func(c kinds.ToolInvocation) bool { return c.CallID == open })
			})
			if len(left) == len(turn.open) {
				continue
			}
			turn.open = append(left, results...)
			for _, result := range results {
				if !slices.Contains(turn.known, result) {
					turn.known, more = append(turn.known, result), true
				}
			}
		}
		turn.before, turn.ended[id] = at, at.Add(time.Duration(tookUS)*time.Microsecond)
		step := make([]DetailToolCall, 0, len(calls)+len(turn.calls))
		for _, call := range calls {
			step = append(step, DetailToolCall{ToolInvocation: call, CalledIn: id})
			turn.made = append(turn.made, madeCall{CallID: call.CallID, Request: id, At: at.UnixMicro()})
		}
		turn.calls = append(step, turn.calls...)
	}
	return more, rows.Err()
}

// findResults sets ResultIn to the first request after a call that holds its result.
func (ds *DuckDBStore) findResults(ctx context.Context, d *RequestDetail, turn *toolTurn) error {
	made, err := sonic.MarshalString(turn.made)
	if err != nil {
		return err
	}
	rows, err := ds.db.QueryContext(ctx, `WITH made AS (
		SELECT unnest(from_json($4, '[{"call_id":"VARCHAR","request":"VARCHAR","at":"BIGINT"}]'), recursive := true)
	), results AS (
		SELECT id, started_at, unnest(from_json(llm_tool_results, '["VARCHAR"]')) AS call_id
		FROM events
		WHERE llm_tool_results IS NOT NULL AND started_at BETWEEN $1 AND $2
			AND governance_virtual_key_id IS NOT DISTINCT FROM $3
	)
	SELECT made.request, call_id, arg_min(results.id, started_at), min(started_at)
	FROM made JOIN results USING (call_id)
	WHERE epoch_us(started_at) > made.at
	GROUP BY made.request, call_id`,
		d.StartedAt.Add(-toolCallWindow), d.StartedAt.Add(toolCallWindow), nullCheck(d.Context.VirtualKeyID), made)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var calledIn, callID, resultIn string
		var at time.Time
		if err := rows.Scan(&calledIn, &callID, &resultIn, &at); err != nil {
			return err
		}
		for i := range turn.calls {
			if call := &turn.calls[i]; call.CallID == callID && call.CalledIn == calledIn {
				call.ResultIn, call.DurationUS = resultIn, max(at.Sub(turn.ended[calledIn]).Microseconds(), 0)
			}
		}
	}
	return rows.Err()
}

func (ds *DuckDBStore) GetPayloadByID(ctx context.Context, id string) (*EventPayload, error) {
	q := `SELECT client_request::VARCHAR, normalized_request::VARCHAR, provider_request::VARCHAR,
		provider_response::VARCHAR, normalized_response::VARCHAR, client_response::VARCHAR
	FROM event_payloads WHERE id = $1`

	var b [6]sql.NullString
	err := ds.db.QueryRowContext(ctx, q, id).Scan(&b[0], &b[1], &b[2], &b[3], &b[4], &b[5])
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("payload %s: %w", id, err)
	}
	raw := func(s sql.NullString) json.RawMessage {
		if !s.Valid {
			return nil
		}
		return json.RawMessage(s.String)
	}
	return &EventPayload{
		ClientRequest:      raw(b[0]),
		NormalizedRequest:  raw(b[1]),
		ProviderRequest:    raw(b[2]),
		ProviderResponse:   raw(b[3]),
		NormalizedResponse: raw(b[4]),
		ClientResponse:     raw(b[5]),
	}, nil
}

func bucketStart(from, to time.Time, bucket time.Duration) (time.Time, int) {
	return bucketStartIn(from, to, bucket, time.UTC)
}

func bucketStartIn(from, to time.Time, bucket time.Duration, loc *time.Location) (time.Time, int) {
	_, offset := from.In(loc).Zone()
	shift := int64(offset) * int64(time.Second/time.Microsecond)
	b := bucket.Microseconds()
	start := time.UnixMicro((from.UnixMicro()+shift)/b*b - shift).UTC()
	return start, int((to.Sub(start) + bucket - 1) / bucket)
}

func (ds *DuckDBStore) GetTopVirtualKeys(ctx context.Context, from, to time.Time, limit int) ([]VirtualKeyUsage, error) {
	q := `SELECT governance_virtual_key_id, coalesce(any_value(governance_client_id), ''),
		count(*), count(*) FILTER (` + isError + `),
		coalesce(sum(coalesce(usage_input_tokens, 0) + coalesce(usage_output_tokens, 0)), 0)::BIGINT,
		coalesce(sum(cost_nano_usd), 0)::BIGINT, max(started_at)
	FROM events
	WHERE governance_virtual_key_id IS NOT NULL AND started_at >= $1 AND started_at < $2
	GROUP BY governance_virtual_key_id
	ORDER BY 6 DESC, 3 DESC, 1 LIMIT $3`

	rows, err := ds.db.QueryContext(ctx, q, from, to, limit)
	if err != nil {
		return nil, fmt.Errorf("top virtual keys: %w", err)
	}
	defer rows.Close()

	out := make([]VirtualKeyUsage, 0, limit)
	for rows.Next() {
		var k VirtualKeyUsage
		var nano int64
		if err := rows.Scan(&k.VirtualKeyID, &k.ClientID, &k.Requests, &k.Errors, &k.Tokens, &nano, &k.LastUsed); err != nil {
			return nil, fmt.Errorf("top virtual keys: %w", err)
		}
		k.SpendUSD = usd(nano)
		k.LastUsed = k.LastUsed.UTC()
		out = append(out, k)
	}
	return out, rows.Err()
}

func (ds *DuckDBStore) GetProviderUsage(ctx context.Context, from, to time.Time) ([]ProviderUsage, error) {
	q := `SELECT llm_provider, count(*),
		coalesce(sum(coalesce(usage_input_tokens, 0) + coalesce(usage_output_tokens, 0)), 0)::BIGINT,
		coalesce(sum(cost_nano_usd), 0)::BIGINT
	FROM events
	WHERE coalesce(llm_provider, '') <> '' AND started_at >= $1 AND started_at < $2
	GROUP BY llm_provider ORDER BY 4 DESC, 1`

	rows, err := ds.db.QueryContext(ctx, q, from, to)
	if err != nil {
		return nil, fmt.Errorf("provider usage: %w", err)
	}
	defer rows.Close()

	out := []ProviderUsage{}
	for rows.Next() {
		var u ProviderUsage
		var nano int64
		if err := rows.Scan(&u.Provider, &u.Requests, &u.Tokens, &nano); err != nil {
			return nil, fmt.Errorf("provider usage: %w", err)
		}
		u.SpendUSD = usd(nano)
		out = append(out, u)
	}
	return out, rows.Err()
}

// Last use per virtual key over all retained events, and requests since `since`.
func (ds *DuckDBStore) GetVirtualKeyLastUse(ctx context.Context, since time.Time) ([]VirtualKeyLastUse, error) {
	q := `SELECT governance_virtual_key_id, max(started_at), count(*) FILTER (WHERE started_at >= $1)
	FROM events
	WHERE coalesce(governance_virtual_key_id, '') <> ''
	GROUP BY governance_virtual_key_id`

	rows, err := ds.db.QueryContext(ctx, q, since)
	if err != nil {
		return nil, fmt.Errorf("virtual key last use: %w", err)
	}
	defer rows.Close()

	out := []VirtualKeyLastUse{}
	for rows.Next() {
		var u VirtualKeyLastUse
		if err := rows.Scan(&u.VirtualKeyID, &u.LastUsedAt, &u.Requests); err != nil {
			return nil, fmt.Errorf("virtual key last use: %w", err)
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func (ds *DuckDBStore) GetCredentialUsage(ctx context.Context, provider string, since time.Time) ([]CredentialUsage, error) {
	q := `SELECT routing_credential_id, max(started_at), count(*) FILTER (WHERE started_at >= $2)
	FROM events
	WHERE coalesce(routing_credential_id, '') <> '' AND ($1 = '' OR llm_provider = $1)
	GROUP BY routing_credential_id`

	rows, err := ds.db.QueryContext(ctx, q, provider, since)
	if err != nil {
		return nil, fmt.Errorf("credential usage: %w", err)
	}
	defer rows.Close()

	out := []CredentialUsage{}
	for rows.Next() {
		var u CredentialUsage
		if err := rows.Scan(&u.CredentialID, &u.LastUsedAt, &u.Requests); err != nil {
			return nil, fmt.Errorf("credential usage: %w", err)
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func (ds *DuckDBStore) GetBudgetSpendByTime(ctx context.Context, budgetID string, from, to time.Time, bucket time.Duration, loc *time.Location) (*BudgetSpend, error) {
	q := `SELECT (epoch_us(started_at) - $1) // $2 AS idx, llm_provider, coalesce(llm_model, llm_requested_model, ''),
		sum(cost_nano_usd)::BIGINT, count(*)
	FROM events
	WHERE governance_budget_id = $3 AND coalesce(llm_provider, '') <> '' AND started_at >= $4 AND started_at < $5
	GROUP BY 1, 2, 3
	ORDER BY 1, 4 DESC, 2, 3`

	start, n := bucketStartIn(from, to, bucket, loc)
	s := &BudgetSpend{BudgetID: budgetID, From: from, To: to, BucketSeconds: bucket.Seconds(), Points: make([]SpendPoint, n), Breakdown: []SpendRow{}}
	nano := make([]int64, n)
	for i := range s.Points {
		s.Points[i].T = start.Add(time.Duration(i) * bucket)
	}

	rows, err := ds.db.QueryContext(ctx, q, start.UnixMicro(), bucket.Microseconds(), budgetID, from, to)
	if err != nil {
		return nil, fmt.Errorf("budget spend: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var idx, cost, requests int64
		var provider, model string
		if err := rows.Scan(&idx, &provider, &model, &cost, &requests); err != nil {
			return nil, fmt.Errorf("budget spend: %w", err)
		}
		nano[idx] += cost
		s.Points[idx].Requests += requests
		s.Breakdown = append(s.Breakdown, SpendRow{T: s.Points[idx].T, Provider: provider, Model: model, SpendUSD: usd(cost), Requests: requests})
	}
	for i := range s.Points {
		s.Points[i].SpendUSD = usd(nano[i])
	}
	return s, rows.Err()
}
