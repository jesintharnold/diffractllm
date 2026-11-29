package metrics

import (
	"context"
	"time"
)

type OLAPStore interface {
	Write(ctx context.Context, events []*MetricEvent) error
	Close() error
	GetOverviewTiles(ctx context.Context, from, to time.Time) (*OverviewTiles, error)
	GetRequestSummaryByTime(ctx context.Context, from, to time.Time, bucket time.Duration, loc *time.Location) (*TimeSummary, error)
	GetRequestLogsByTime(ctx context.Context, from, to time.Time, offset, limit int, filter RequestFilter) (*RequestLogPage, error)
	GetRequestFilterOptions(ctx context.Context, from, to time.Time) (*RequestFilterOptions, error)
	GetRequestDetailByID(ctx context.Context, id string) (*RequestDetail, error)
	GetRequestDetailByRequestID(ctx context.Context, requestID string) (*RequestDetail, error)
	GetPayloadByID(ctx context.Context, id string) (*EventPayload, error)
	GetTopVirtualKeys(ctx context.Context, from, to time.Time, limit int) ([]VirtualKeyUsage, error)
	GetProviderUsage(ctx context.Context, from, to time.Time) ([]ProviderUsage, error)
	GetCredentialUsage(ctx context.Context, provider string, since time.Time) ([]CredentialUsage, error)
	GetVirtualKeyLastUse(ctx context.Context, since time.Time) ([]VirtualKeyLastUse, error)
	GetBudgetSpendByTime(ctx context.Context, budgetID string, from, to time.Time, bucket time.Duration, loc *time.Location) (*BudgetSpend, error)
	Prune(ctx context.Context, eventsBefore, payloadsBefore time.Time) (map[string]int64, error)
}
