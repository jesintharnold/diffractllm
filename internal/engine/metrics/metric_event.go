package metrics

import (
	"encoding/json"
	"time"

	"diffractllm/internal/catalog"
	"diffractllm/internal/core/kinds"
	"diffractllm/internal/governance/vkey"
)

const SchemaVersion = 1

type EventKind string

const KindLLM EventKind = "llm"

type EventResult string

const (
	ResultOK            EventResult = "ok"
	ResultRejected      EventResult = "rejected"
	ResultUpstreamError EventResult = "upstream_error"
	ResultGatewayError  EventResult = "gateway_error"
	ResultClientAbort   EventResult = "client_abort"
)

type PayloadState string

const (
	PayloadNone      PayloadState = "none"
	PayloadReady     PayloadState = "ready"
	PayloadTruncated PayloadState = "truncated"
	PayloadDropped   PayloadState = "dropped"
)

type EventGovernance struct {
	ClientID     string `json:"client_id,omitempty"`
	VirtualKeyID string `json:"virtual_key_id,omitempty"`
	BudgetID     string `json:"budget_id,omitempty"`
}

type EventOutcome struct {
	Result             EventResult `json:"result"`
	HTTPStatus         int         `json:"http_status"`
	UpstreamHTTPStatus int         `json:"upstream_http_status,omitempty"`
	ErrorCode          string      `json:"error_code,omitempty"`
	ErrorCategory      string      `json:"error_category,omitempty"`
	ErrorMessage       string      `json:"error_message,omitempty"`
}

type EventTiming struct {
	Start   time.Time    `json:"start"`
	TotalUS int64        `json:"total_us"`
	TTFBUS  int64        `json:"ttfb_us,omitempty"`
	TTFTUS  int64        `json:"ttft_us,omitempty"`
	Stages  []EventStage `json:"stages,omitempty"`
}

type EventStage struct {
	Name       string `json:"name"`
	StartUS    int64  `json:"start_us"`
	EndUS      int64  `json:"end_us"`
	DurationUS int64  `json:"duration_us"`
}

type EventAttempt struct {
	OffsetUS   int64  `json:"offset_us"`
	ElapsedUS  int64  `json:"elapsed_us"`
	HTTPStatus int    `json:"http_status,omitempty"`
	End        string `json:"end"`
	Error      string `json:"error,omitempty"`
}

type EventLLM struct {
	RequestedModel string                 `json:"requested_model"`
	Provider       string                 `json:"provider"`
	Model          string                 `json:"model"`
	UpstreamModel  string                 `json:"upstream_model,omitempty"` // what the provider was actually asked for
	Stream         bool                   `json:"stream"`
	Params         json.RawMessage        `json:"params,omitempty"`
	Usage          *kinds.Usage           `json:"usage,omitempty"`
	Pricing        *catalog.Pricing       `json:"pricing,omitempty"`
	FinishReason   string                 `json:"finish_reason,omitempty"`
	ToolCalls      []kinds.ToolInvocation `json:"tool_calls,omitempty"`
	ToolResults    []string               `json:"tool_results,omitempty"`
}

type EventPayload struct {
	ClientRequest      json.RawMessage `json:"client_request,omitempty"`
	NormalizedRequest  json.RawMessage `json:"normalized_request,omitempty"`
	ProviderRequest    json.RawMessage `json:"provider_request,omitempty"`
	ProviderResponse   json.RawMessage `json:"provider_response,omitempty"`
	NormalizedResponse json.RawMessage `json:"normalized_response,omitempty"`
	ClientResponse     json.RawMessage `json:"client_response,omitempty"`
}

type EventRouting struct {
	Mode           vkey.VKMode    `json:"mode"`
	CredentialID   string         `json:"credential_id"`
	CredentialName string         `json:"credential_name,omitempty"`
	AttemptCount   int            `json:"attempt_count,omitempty"`
	Attempts       []EventAttempt `json:"attempts,omitempty"`
	SessionID      string         `json:"session_id,omitempty"`
	Affinity       string         `json:"affinity,omitempty"`
	AffinitySource string         `json:"affinity_source,omitempty"`
	AffinityReason string         `json:"affinity_reason,omitempty"`
}

type MetricEvent struct {
	SchemaVersion int    `json:"schema_version"`
	ID            string `json:"id"`
	RequestID     string `json:"request_id,omitempty"`
	GatewayPod    string `json:"gateway_pod,omitempty"` // also on requests that never reached routing

	Kind            EventKind         `json:"kind"`
	RequestKind     kinds.RequestKind `json:"request_kind"` // chat | embedding | speech | … — set by the route
	RequestEndpoint string            `json:"request_endpoint"`

	CostNanoUSD int64 `json:"cost_nano_usd"`

	Governance   EventGovernance   `json:"governance"`
	Outcome      EventOutcome      `json:"outcome"`
	Timing       EventTiming       `json:"timing"`
	Routing      *EventRouting     `json:"routing,omitempty"`
	LLM          *EventLLM         `json:"llm,omitempty"`
	Headers      map[string]string `json:"headers,omitempty"`
	PayloadState PayloadState      `json:"payload_state"`
	Payload      *EventPayload     `json:"payload,omitempty"`
}
