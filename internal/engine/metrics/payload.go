package metrics

import (
	"bytes"

	"diffractllm/internal/config"
	"diffractllm/internal/core/reqctx"
)

func (m *MetricsEngine) capturePayload(e *MetricEvent, rctx *reqctx.DiffractLLMContext) {
	switch m.config.PayloadMode {
	case config.PayloadModeFull:
	case config.PayloadModeErrorsOnly:
		if e.Outcome.Result == ResultOK || e.Outcome.Result == ResultClientAbort {
			return
		}
	default:
		return
	}

	limit := m.config.PayloadMaxKB << 10
	req, reqCut := clip(rctx.BodyBytes, limit)
	res, resCut := clip(rctx.ResponseBody, limit)
	if req == nil && res == nil {
		return
	}
	e.Payload = &EventPayload{ClientRequest: req, ClientResponse: res}
	e.PayloadState = PayloadReady
	if reqCut || resCut {
		e.PayloadState = PayloadTruncated
	}
}

func clip(b []byte, limit int) ([]byte, bool) {
	if len(b) == 0 {
		return nil, false
	}
	if len(b) > limit {
		return bytes.Clone(b[:limit]), true
	}
	return bytes.Clone(b), false
}
