package metrics

import (
	"context"
	"fmt"
	"time"

	"diffractllm/internal/worker"
)

const (
	jobEventsFlush    = "events_flush"
	jobEventsPrune    = "events_prune"
	maxWriteAttempts  = 3
	defaultPruneEvery = 24 * time.Hour
)

func (m *MetricsEngine) prune(ctx context.Context) (worker.Detail, error) {
	if m.config.EventsDays <= 0 || m.config.PayloadsDays <= 0 {
		return worker.Detail{"skipped": "retention is not set"}, nil
	}
	now := time.Now().UTC()
	deleted, err := m.store.Prune(ctx, now.AddDate(0, 0, -m.config.EventsDays), now.AddDate(0, 0, -m.config.PayloadsDays))
	if err != nil {
		return nil, err
	}
	return worker.Detail{"events_deleted": deleted["total_events"], "payloads_deleted": deleted["total_payload_events"]}, nil
}

func (m *MetricsEngine) flush(ctx context.Context) (worker.Detail, error) {
	events := append(m.retry, m.buffer.Drain()...)
	m.retry = nil

	detail := worker.Detail{"dropped": m.buffer.DroppedCount(), "lost": m.lost}
	if len(events) == 0 {
		detail["written"] = 0
		return detail, nil
	}

	if err := m.store.Write(ctx, events); err != nil {
		m.attempts++
		if m.attempts < maxWriteAttempts {
			m.retry = events
			detail["retrying"] = len(events)
			return detail, fmt.Errorf("write attempt %d of %d: %w", m.attempts, maxWriteAttempts, err)
		}
		m.attempts = 0
		m.lost += int64(len(events))
		detail["lost"] = m.lost
		releaseAll(events)
		return detail, fmt.Errorf("batch of %d dropped after %d attempts: %w", len(events), maxWriteAttempts, err)
	}

	m.attempts = 0
	detail["written"] = len(events)
	releaseAll(events)
	return detail, nil
}

func releaseAll(events []*MetricEvent) {
	for _, e := range events {
		releaseMetricEvent(e)
	}
}
