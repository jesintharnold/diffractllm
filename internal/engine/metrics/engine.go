package metrics

import (
	"context"
	"os"

	"go.uber.org/zap"

	"diffractllm/internal/config"
	"diffractllm/internal/core/reqctx"
	"diffractllm/internal/logging"
	"diffractllm/internal/worker"
)

type MetricsEngine struct {
	store    OLAPStore
	buffer   *MetricEventBuffer
	workers  *worker.Group
	logger   *zap.Logger
	config   *config.MetricsEngineConfig
	pod      string // the host name, which in Kubernetes is the pod name
	retry    []*MetricEvent
	attempts int
	lost     int64
}

func NewMetricsEngine(store OLAPStore, cfg *config.MetricsEngineConfig) *MetricsEngine {
	log := logging.For("metrics")
	pod, _ := os.Hostname() // without one the column stays empty
	return &MetricsEngine{
		store:  store,
		buffer: NewMetricEventBuffer(cfg.BufferCapacity),
		logger: log,
		config: cfg,
		pod:    pod,
	}
}

func (m *MetricsEngine) Start(ctx context.Context) error {
	m.workers = worker.NewGroup("metrics")
	pruneEvery := m.config.PruneInterval
	if pruneEvery <= 0 {
		pruneEvery = defaultPruneEvery
	}
	if err := m.workers.Add(
		&worker.Job{
			Name:      jobEventsFlush,
			Interval:  m.config.FlushInterval,
			RunAtStop: true,
			Run:       m.flush,
		},
		&worker.Job{Name: jobEventsPrune, Interval: pruneEvery, Run: m.prune},
	); err != nil {
		return err
	}
	if err := m.workers.Start(ctx); err != nil {
		return err
	}
	_ = m.workers.Trigger(jobEventsPrune) // catch up right after a start, not a day later
	return nil
}

func (m *MetricsEngine) Shutdown(ctx context.Context) error {
	var err error
	if m.workers != nil {
		err = m.workers.Shutdown(ctx)
	}
	if cerr := m.store.Close(); err == nil {
		err = cerr
	}
	return err
}

func (m *MetricsEngine) Stats() []worker.JobStats {
	if m == nil || m.workers == nil {
		return nil
	}
	return m.workers.Stats()
}

func (m *MetricsEngine) AddMetricEvent(rctx *reqctx.DiffractLLMContext) {
	if m == nil || rctx == nil || rctx.StartedAt.IsZero() {
		return
	}
	e := acquireMetricEvent()
	e.fill(rctx)
	e.GatewayPod = m.pod
	m.capturePayload(e, rctx)
	n, ok := m.buffer.Append(e)
	if !ok {
		releaseMetricEvent(e)
		return
	}
	if m.workers != nil && n >= m.buffer.maxCapacity/2 {
		_ = m.workers.Trigger(jobEventsFlush) // flush early instead of dropping
	}
}

const maxBuckets = 1000
