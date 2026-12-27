package metrics

import (
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"

	"diffractllm/internal/core/errs"
	"diffractllm/internal/core/kinds"
	"diffractllm/internal/core/reqctx"
)

var metricEventPool = sync.Pool{New: func() any { return new(MetricEvent) }}

func acquireMetricEvent() *MetricEvent {
	return metricEventPool.Get().(*MetricEvent)
}

func releaseMetricEvent(e *MetricEvent) {
	*e = MetricEvent{}
	metricEventPool.Put(e)
}

func (e *MetricEvent) fill(rctx *reqctx.DiffractLLMContext) {
	id := uuid.Must(uuid.NewV7()).String()

	e.SchemaVersion = SchemaVersion
	e.ID = id
	e.RequestID = rctx.RequestID
	e.Kind = KindLLM
	e.RequestKind = rctx.RequestKind
	if rctx.Request != nil && rctx.Request.URL != nil {
		e.RequestEndpoint = rctx.Request.URL.Path
	}
	e.CostNanoUSD = kinds.ToNanoUSD(rctx.Cost)

	e.Governance = EventGovernance{
		ClientID:     rctx.ClientID,
		VirtualKeyID: rctx.VirtualKeyID,
		BudgetID:     rctx.BudgetRef,
	}

	e.Outcome = EventOutcome{
		Result:             classify(rctx),
		HTTPStatus:         rctx.ResponseStatus,
		UpstreamHTTPStatus: rctx.UpstreamStatus,
	}
	if err := rctx.Error; err != nil {
		e.Outcome.ErrorCode = string(err.Code)
		e.Outcome.ErrorCategory = string(err.ErrorCategory)
		e.Outcome.ErrorMessage = err.Message
	}

	total := time.Since(rctx.StartedAt)
	e.Timing = EventTiming{
		Start:   rctx.StartedAt.UTC(),
		TotalUS: total.Microseconds(),
		TTFBUS:  rctx.TTFB.Microseconds(),
		TTFTUS:  rctx.Marks[reqctx.StageFirstToken].Microseconds(),
		Stages:  stages(rctx.Marks, total),
	}

	if rctx.SelectedCredential != nil {
		e.Routing = &EventRouting{
			CredentialID:   rctx.SelectedCredential.ID,
			CredentialName: rctx.SelectedCredential.Name,
			AttemptCount:   rctx.UpstreamAttempts,
		}
		if rctx.VirtualKeyPolicy != nil {
			e.Routing.Mode = rctx.VirtualKeyPolicy.Mode
		}
		if a := &rctx.Affinity; a.Outcome != "" {
			e.Routing.SessionID, e.Routing.Affinity = a.Session, string(a.Outcome)
			e.Routing.AffinitySource, e.Routing.AffinityReason = a.Source, string(a.Reason)
		}
	}

	for _, uh := range reqctx.UpstreamHeaders {
		if v, ok := rctx.Get(uh.Key); ok {
			if e.Headers == nil {
				e.Headers = make(map[string]string, len(reqctx.UpstreamHeaders))
			}
			e.Headers[uh.Name], _ = v.(string)
		}
	}

	e.LLM = &EventLLM{
		RequestedModel: rctx.RequestedModel,
		Provider:       string(rctx.Modelkey.Provider),
		Model:          rctx.Modelkey.ModelName,
		UpstreamModel:  rctx.UpstreamModel,
		Stream:         rctx.StreamChunks > 0 || rctx.StreamAborted,
		FinishReason:   string(rctx.FinishReason),
		Pricing:        rctx.Pricing,
	}
	if rctx.Usage != nil {
		usage := *rctx.Usage
		e.LLM.Usage = &usage
	}
	e.LLM.ToolCalls = slices.Clone(rctx.ToolInvocations) // the context goes back to its pool
	if rctx.RequestKind == kinds.ChatRequest || rctx.RequestKind == kinds.ResponsesRequest {
		e.LLM.ToolResults = kinds.ToolResultIDs(rctx.BodyBytes)
	}

	e.PayloadState = PayloadNone
}

func classify(rctx *reqctx.DiffractLLMContext) EventResult {
	switch {
	case rctx.StreamAborted, rctx.Error != nil && rctx.Error.Code == errs.CodeClientCancelled:
		return ResultClientAbort
	case rctx.Error == nil && rctx.RequestCompleted:
		return ResultOK
	case rctx.Error == nil:
		return ResultGatewayError
	case rctx.Error.IsClient():
		return ResultRejected
	case rctx.Error.IsProvider():
		return ResultUpstreamError
	default:
		return ResultGatewayError
	}
}

func stages(marks [reqctx.NumStages]time.Duration, total time.Duration) []EventStage {
	var out []EventStage
	var prev time.Duration
	for s, end := range marks {
		if end == 0 {
			continue
		}
		out = append(out, span(reqctx.StageNames[s], prev, end))
		prev = end
	}
	if out != nil && total > prev {
		out = append(out, span("response", prev, total))
	}
	return out
}

func span(name string, start, end time.Duration) EventStage {
	return EventStage{Name: name, StartUS: start.Microseconds(), EndUS: end.Microseconds(), DurationUS: (end - start).Microseconds()}
}
