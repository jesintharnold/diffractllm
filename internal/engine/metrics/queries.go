package metrics

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"diffractllm/internal/catalog"
	"diffractllm/internal/core/kinds"
)

var (
	ErrNotFound           = errors.New("not found")
	ErrInvalidQuery       = errors.New("invalid query")
	ErrAmbiguousRequestID = errors.New("request id matches multiple events")
)

type OverviewTiles struct {
	Requests     int64   `json:"requests"`
	Errors       int64   `json:"errors"`
	ClientErrors int64   `json:"client_errors"` // failed with a 4xx status
	ServerErrors int64   `json:"server_errors"` // every other failure, so the two add up to errors
	Cancelled    int64   `json:"cancelled"`
	ErrorRate    float64 `json:"error_rate"` // errors / requests, 0..1
	P95LatencyMS float64 `json:"p95_latency_ms"`
	P99LatencyMS float64 `json:"p99_latency_ms"`
	TotalTokens  int64   `json:"total_tokens"` // billed: input + output
	SpendUSD     float64 `json:"spend_usd"`
}

type TimeSummary struct {
	From          time.Time   `json:"from"`
	To            time.Time   `json:"to"`
	BucketSeconds float64     `json:"bucket_seconds"`
	Points        []TimePoint `json:"points"`
}

// TimePoint is one bar. Providers and Models leave out requests that ended before routing.
type TimePoint struct {
	T         time.Time       `json:"t"`
	Errors    int64           `json:"errors"`
	Cancelled int64           `json:"cancelled"`
	Statuses  []StatusCount   `json:"statuses"` // finished requests; cancelled ones are only in Cancelled
	Providers []ProviderCount `json:"providers"`
	Models    []ModelCount    `json:"models"`
}

type StatusCount struct {
	Status int   `json:"status"`
	Count  int64 `json:"count"`
}

type ProviderCount struct {
	Provider  string `json:"provider"`
	Success   int64  `json:"success"`
	Errors    int64  `json:"errors"`
	Cancelled int64  `json:"cancelled"`
}

type ModelCount struct {
	Model     string `json:"model"`
	Success   int64  `json:"success"`
	Errors    int64  `json:"errors"`
	Cancelled int64  `json:"cancelled"`
}

type RequestLogPage struct {
	Total int64           `json:"total"`
	Rows  []RequestLogRow `json:"rows"`
}

type RequestLogRow struct {
	ID           string    `json:"id"`
	RequestID    string    `json:"request_id,omitempty"`
	StartedAt    time.Time `json:"started_at"`
	RequestKind  string    `json:"request_kind"`
	Provider     string    `json:"provider"`
	Model        string    `json:"model"`
	LatencyMS    float64   `json:"latency_ms"`
	InputTokens  int64     `json:"input_tokens"`
	OutputTokens int64     `json:"output_tokens"`
	CostUSD      float64   `json:"cost_usd"`
	HTTPStatus   int       `json:"http_status"`
	Result       string    `json:"result"`
	ClientID     string    `json:"client_id"`

	CachedTokens   int64  `json:"cached_input_tokens"` // part of InputTokens
	Credential     string `json:"credential,omitempty"`
	Pod            string `json:"pod,omitempty"`
	SessionID      string `json:"session_id,omitempty"`
	Affinity       string `json:"affinity,omitempty"`
	AffinityReason string `json:"affinity_reason,omitempty"`
}

type RequestDetail struct {
	ID          string       `json:"id"`
	RequestID   string       `json:"request_id,omitempty"`
	StartedAt   time.Time    `json:"started_at"`
	RequestKind string       `json:"request_kind,omitempty"`
	Endpoint    string       `json:"endpoint"`
	Result      string       `json:"result"`
	HTTPStatus  int          `json:"http_status"`
	LatencyMS   float64      `json:"latency_ms"`
	TTFBMS      float64      `json:"ttfb_ms,omitempty"`
	TTFTMS      float64      `json:"ttft_ms,omitempty"`
	Error       *DetailError `json:"error,omitempty"`

	Model    DetailModel    `json:"model"`
	Tokens   DetailTokens   `json:"tokens"`
	Context  DetailContext  `json:"context"`
	Upstream DetailUpstream `json:"upstream"`
	Session  *DetailSession `json:"session,omitempty"` // nil when the client sent no session id
	Pod      string         `json:"pod,omitempty"`
	Pipeline []EventStage   `json:"pipeline,omitempty"`
	Cost     DetailCost     `json:"cost"`

	// ToolCalls are the calls since the latest user message, this answer's included. Never their input or output.
	ToolCalls []DetailToolCall `json:"tool_calls,omitempty"`

	PayloadState string `json:"payload_state"` // none | ready | truncated | dropped: whether /payload has bodies
}

type DetailToolCall struct {
	kinds.ToolInvocation
	CalledIn string `json:"called_in"`
	ResultIn string `json:"result_in,omitempty"`
}

type DetailError struct {
	Code     string `json:"code,omitempty"`
	Category string `json:"category,omitempty"`
	Message  string `json:"message,omitempty"`
}

type DetailModel struct {
	Requested    string `json:"requested,omitempty"`
	Provider     string `json:"provider,omitempty"`
	Model        string `json:"model,omitempty"`
	Upstream     string `json:"upstream,omitempty"`
	Stream       bool   `json:"stream"`
	FinishReason string `json:"finish_reason,omitempty"`
}

type DetailTokens struct {
	Input         int64 `json:"input,omitempty"`
	Output        int64 `json:"output,omitempty"`
	CachedInput   int64 `json:"cached_input,omitempty"`
	CacheCreation int64 `json:"cache_creation,omitempty"`
	Reasoning     int64 `json:"reasoning,omitempty"`
	Billed        int64 `json:"billed,omitempty"` // input + output
}

type DetailContext struct {
	VirtualKeyID string `json:"virtual_key_id,omitempty"`
	ClientID     string `json:"client_id,omitempty"`
	BudgetID     string `json:"budget_id,omitempty"`
	Credential   string `json:"credential,omitempty"`
	RoutingMode  string `json:"routing_mode,omitempty"`
}

// DetailSession is what session affinity did for the request. Affinity and Reason are reqctx.Affinity.
type DetailSession struct {
	ID       string `json:"id"`
	Affinity string `json:"affinity"`         // new | hit | rebound | pinned | skipped
	Source   string `json:"source,omitempty"` // the header the id came from
	Reason   string `json:"reason,omitempty"`
}

type DetailUpstream struct {
	HTTPStatus int               `json:"http_status,omitempty"`
	Attempts   int               `json:"attempts,omitempty"`
	RequestID  string            `json:"request_id,omitempty"`
	Headers    map[string]string `json:"headers,omitempty"`
}

type DetailCost struct {
	TotalUSD float64            `json:"total_usd"`
	Lines    []catalog.CostLine `json:"lines,omitempty"`
}

// RequestFilter narrows the request log; an empty field matches everything. Search finds a piece of
// the event id, request id, client, requested model or served model, ignoring case.
type RequestFilter struct {
	Search   string
	Status   string // "" or one of the Status constants: the same meanings the tiles count
	Provider string
	Model    string // the model shown in the log: the served one, else the requested one
	ClientID string
	Session  string // an event id: only the requests of the session it belongs to
}

const (
	StatusSuccess     = "success"
	StatusError       = "error" // StatusClientError and StatusServerError together
	StatusClientError = "4xx"
	StatusServerError = "5xx"
	StatusCancelled   = "cancelled"
)

// RequestFilterOptions lists the values the log filters can take in a window, so the console
// offers only choices that match something.
type RequestFilterOptions struct {
	Providers []string `json:"providers"`
	Models    []string `json:"models"`
	Clients   []string `json:"clients"`
}

type VirtualKeyUsage struct {
	VirtualKeyID string    `json:"virtual_key_id"`
	ClientID     string    `json:"client_id"`
	Requests     int64     `json:"requests"`
	Errors       int64     `json:"errors"`
	Tokens       int64     `json:"tokens"` // billed: input + output
	SpendUSD     float64   `json:"spend_usd"`
	LastUsed     time.Time `json:"last_used"`
}

type BudgetSpend struct {
	BudgetID      string       `json:"budget_id"`
	From          time.Time    `json:"from"`
	To            time.Time    `json:"to"`
	BucketSeconds float64      `json:"bucket_seconds"`
	Points        []SpendPoint `json:"points"`
	Breakdown     []SpendRow   `json:"breakdown"`
}

type SpendPoint struct {
	T        time.Time `json:"t"`
	SpendUSD float64   `json:"spend_usd"`
	Requests int64     `json:"requests"`
}

type SpendRow struct {
	T        time.Time `json:"t"`
	Provider string    `json:"provider"`
	Model    string    `json:"model"`
	SpendUSD float64   `json:"spend_usd"`
	Requests int64     `json:"requests"`
}

type ProviderUsage struct {
	Provider string  `json:"provider"`
	Requests int64   `json:"requests"`
	Tokens   int64   `json:"tokens"`
	SpendUSD float64 `json:"spend_usd"`
}

type VirtualKeyLastUse struct {
	VirtualKeyID string    `json:"virtual_key_id"`
	LastUsedAt   time.Time `json:"last_used_at"`
	Requests     int64     `json:"requests"` // since `since`
}

type CredentialUsage struct {
	CredentialID string    `json:"credential_id"`
	LastUsedAt   time.Time `json:"last_used_at"`
	Requests     int64     `json:"requests"` // since `since`
}

const minRange = time.Hour

func (m *MetricsEngine) checkRange(from, to time.Time) error {
	if to.Sub(from) < minRange {
		return fmt.Errorf("%w: range must be at least %s", ErrInvalidQuery, minRange)
	}
	if to.Sub(from) > m.config.MaxWindow {
		return fmt.Errorf("%w: range exceeds %s", ErrInvalidQuery, m.config.MaxWindow)
	}
	return nil
}

func bucketFor(r time.Duration) time.Duration {
	const day = 24 * time.Hour
	switch {
	case r >= 365*day:
		return 30 * day
	case r >= 90*day:
		return 7 * day
	case r >= 30*day:
		return 3 * day
	case r >= 7*day:
		return day
	case r >= 3*day:
		return 8 * time.Hour
	case r >= day:
		return time.Hour
	case r >= 2*time.Hour:
		return 10 * time.Minute
	default:
		return time.Minute
	}
}

func (m *MetricsEngine) GetOverviewTiles(ctx context.Context, from, to time.Time) (*OverviewTiles, error) {
	if err := m.checkRange(from, to); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, m.config.QueryTimeout)
	defer cancel()
	return m.store.GetOverviewTiles(ctx, from.UTC(), to.UTC())
}

func (m *MetricsEngine) GetRequestSummaryByTime(ctx context.Context, from, to time.Time, view BucketView) (*TimeSummary, error) {
	if err := m.checkRange(from, to); err != nil {
		return nil, err
	}
	bucket, zone, err := resolveBucket(view, from, to)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, m.config.QueryTimeout)
	defer cancel()
	return m.store.GetRequestSummaryByTime(ctx, from.UTC(), to.UTC(), bucket, zone)
}

func (m *MetricsEngine) GetRequestLogsByTime(ctx context.Context, from, to time.Time, offset, limit int, filter RequestFilter) (*RequestLogPage, error) {
	if err := m.checkRange(from, to); err != nil {
		return nil, err
	}
	if offset < 0 || limit < 1 || limit > m.config.MaxPage {
		return nil, fmt.Errorf("%w: need offset >= 0 and 1 <= limit <= %d", ErrInvalidQuery, m.config.MaxPage)
	}
	switch filter.Status {
	case "", StatusSuccess, StatusError, StatusClientError, StatusServerError, StatusCancelled:
	default:
		return nil, fmt.Errorf("%w: status must be %s, %s, %s, %s or %s", ErrInvalidQuery,
			StatusSuccess, StatusError, StatusClientError, StatusServerError, StatusCancelled)
	}
	ctx, cancel := context.WithTimeout(ctx, m.config.QueryTimeout)
	defer cancel()
	return m.store.GetRequestLogsByTime(ctx, from.UTC(), to.UTC(), offset, limit, filter)
}

func (m *MetricsEngine) GetRequestFilterOptions(ctx context.Context, from, to time.Time) (*RequestFilterOptions, error) {
	if err := m.checkRange(from, to); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, m.config.QueryTimeout)
	defer cancel()
	return m.store.GetRequestFilterOptions(ctx, from.UTC(), to.UTC())
}

func (m *MetricsEngine) GetRequestDetailByID(ctx context.Context, id string) (*RequestDetail, error) {
	if id == "" {
		return nil, fmt.Errorf("%w: id is required", ErrInvalidQuery)
	}
	ctx, cancel := context.WithTimeout(ctx, m.config.QueryTimeout)
	defer cancel()
	detail, err := m.store.GetRequestDetailByID(ctx, id)
	if !errors.Is(err, ErrNotFound) {
		return detail, err
	}
	return m.store.GetRequestDetailByRequestID(ctx, id)
}

func (m *MetricsEngine) GetPayloadByID(ctx context.Context, id string) (*EventPayload, error) {
	if id == "" {
		return nil, fmt.Errorf("%w: id is required", ErrInvalidQuery)
	}
	ctx, cancel := context.WithTimeout(ctx, m.config.QueryTimeout)
	defer cancel()
	return m.store.GetPayloadByID(ctx, id)
}

const maxTopLimit = 50

func (m *MetricsEngine) GetProviderUsage(ctx context.Context, from, to time.Time) ([]ProviderUsage, error) {
	if err := m.checkRange(from, to); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, m.config.QueryTimeout)
	defer cancel()
	return m.store.GetProviderUsage(ctx, from.UTC(), to.UTC())
}

func (m *MetricsEngine) GetCredentialUsage(ctx context.Context, provider string) ([]CredentialUsage, error) {
	ctx, cancel := context.WithTimeout(ctx, m.config.QueryTimeout)
	defer cancel()
	return m.store.GetCredentialUsage(ctx, provider, time.Now().UTC().Add(-24*time.Hour))
}

// Last use and 24h request count for every virtual key, for the Virtual keys screens.
func (m *MetricsEngine) GetVirtualKeyLastUse(ctx context.Context) ([]VirtualKeyLastUse, error) {
	ctx, cancel := context.WithTimeout(ctx, m.config.QueryTimeout)
	defer cancel()
	return m.store.GetVirtualKeyLastUse(ctx, time.Now().UTC().Add(-24*time.Hour))
}

func (m *MetricsEngine) GetTopVirtualKeys(ctx context.Context, from, to time.Time, limit int) ([]VirtualKeyUsage, error) {
	if err := m.checkRange(from, to); err != nil {
		return nil, err
	}
	if limit < 1 || limit > maxTopLimit {
		return nil, fmt.Errorf("%w: need 1 <= limit <= %d", ErrInvalidQuery, maxTopLimit)
	}
	ctx, cancel := context.WithTimeout(ctx, m.config.QueryTimeout)
	defer cancel()
	return m.store.GetTopVirtualKeys(ctx, from.UTC(), to.UTC(), limit)
}

type BucketView struct {
	Bucket time.Duration  // 0 picks from the range; otherwise one of drillBuckets
	Zone   *time.Location // nil is UTC; buckets start on this zone's clock boundaries
}

var drillBuckets = []time.Duration{
	time.Minute, 10 * time.Minute, time.Hour, 8 * time.Hour,
	24 * time.Hour, 72 * time.Hour, 168 * time.Hour, 720 * time.Hour,
}

func resolveBucket(view BucketView, from, to time.Time) (time.Duration, *time.Location, error) {
	bucket := view.Bucket
	if bucket == 0 {
		bucket = bucketFor(to.Sub(from))
	} else if !slices.Contains(drillBuckets, bucket) {
		return 0, nil, fmt.Errorf("%w: bucket must be 1m, 10m, 1h, 8h, 1d, 3d, 7d or 30d", ErrInvalidQuery)
	}
	if to.Sub(from)/bucket > maxBuckets {
		return 0, nil, fmt.Errorf("%w: that range needs more than %d buckets of %s", ErrInvalidQuery, maxBuckets, bucket)
	}
	zone := view.Zone
	if zone == nil {
		zone = time.UTC
	}
	return bucket, zone, nil
}

func (m *MetricsEngine) GetBudgetSpendByTime(ctx context.Context, budgetID string, from, to time.Time, view BucketView) (*BudgetSpend, error) {
	if budgetID == "" {
		return nil, fmt.Errorf("%w: budget id is required", ErrInvalidQuery)
	}
	if err := m.checkRange(from, to); err != nil {
		return nil, err
	}
	bucket, zone, err := resolveBucket(view, from, to)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, m.config.QueryTimeout)
	defer cancel()
	return m.store.GetBudgetSpendByTime(ctx, budgetID, from.UTC(), to.UTC(), bucket, zone)
}
