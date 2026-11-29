package metrics

import (
	"diffractllm/internal/core/errs"
	"diffractllm/internal/core/hooks"
	"diffractllm/internal/core/reqctx"
)

type MetricEventHook struct {
	metrics *MetricsEngine
}

func NewMetricEventHook(metrics *MetricsEngine) *MetricEventHook {
	return &MetricEventHook{metrics: metrics}
}

func (h *MetricEventHook) Name() string { return "metrics_event" }

func (h *MetricEventHook) Execute(rctx *reqctx.DiffractLLMContext) *errs.DiffractLLMError {
	h.metrics.AddMetricEvent(rctx)
	return nil
}
func RegisterHooks(engine *hooks.HookEngine, metrics *MetricsEngine) error {
	return engine.AddPostCallHook(NewMetricEventHook(metrics))
}
