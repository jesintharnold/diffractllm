package kinds

import (
	"bytes"
	"cmp"
	"encoding/json"
	"slices"
	"strings"

	"github.com/bytedance/sonic"

	"diffractllm/internal/core/errs"
)

type ResponsesStatus string

const (
	ResponsesStatusCompleted  ResponsesStatus = "completed"
	ResponsesStatusIncomplete ResponsesStatus = "incomplete"
	ResponsesStatusFailed     ResponsesStatus = "failed"
)

// The gateway reads only these event types; every other event is forwarded unread.
type ResponsesStreamEventType string

const (
	ResponsesStreamEventCreated         ResponsesStreamEventType = "response.created"
	ResponsesStreamEventInProgress      ResponsesStreamEventType = "response.in_progress"
	ResponsesStreamEventQueued          ResponsesStreamEventType = "response.queued"
	ResponsesStreamEventCompleted       ResponsesStreamEventType = "response.completed"
	ResponsesStreamEventIncomplete      ResponsesStreamEventType = "response.incomplete"
	ResponsesStreamEventFailed          ResponsesStreamEventType = "response.failed"
	ResponsesStreamEventOutputItemAdded ResponsesStreamEventType = "response.output_item.added"
	ResponsesStreamEventOutputItemDone  ResponsesStreamEventType = "response.output_item.done"
	ResponsesStreamEventError           ResponsesStreamEventType = "error"
)

func (t ResponsesStreamEventType) IsTerminal() bool {
	return t == ResponsesStreamEventCompleted || t == ResponsesStreamEventIncomplete || t == ResponsesStreamEventFailed
}

// CarriesResponse is true for the events whose payload is the whole response object, with its id.
func (t ResponsesStreamEventType) CarriesResponse() bool {
	return t == ResponsesStreamEventCreated || t == ResponsesStreamEventInProgress || t == ResponsesStreamEventQueued || t.IsTerminal()
}

// ResponsesToolRef reads only the tool fields billing needs; sonic skips the rest of each tool.
type ResponsesToolRef struct {
	Type              string `json:"type"`
	SearchContextSize string `json:"search_context_size,omitempty"`
	Model             string `json:"model,omitempty"`
}

// ResponsesStateRefs names state stored under one upstream credential.
type ResponsesStateRefs struct {
	PreviousResponseID *string         `json:"previous_response_id,omitempty"` // as the client sent it
	Conversation       json.RawMessage `json:"conversation,omitempty"`
	// UpstreamPreviousResponseID is the provider's id, opened from the sealed one; "" when the body already holds it.
	UpstreamPreviousResponseID string `json:"-"`
}

var encryptedContentKey = []byte(`"encrypted_content"`)

// HasStoredState reads input only when the raw body has the key "encrypted_content", so a large input is
// not copied. Inside a JSON string the quotes are escaped, so the key text matches only a real key.
func (s *ResponsesStateRefs) HasStoredState(raw []byte) bool {
	if s.PreviousResponseID != nil && *s.PreviousResponseID != "" {
		return true
	}
	if len(s.Conversation) > 0 && string(s.Conversation) != "null" {
		return true
	}
	if !bytes.Contains(raw, encryptedContentKey) {
		return false
	}
	var body struct {
		Input []struct {
			Type             string `json:"type"`
			EncryptedContent string `json:"encrypted_content"`
		} `json:"input"`
	}
	if sonic.Unmarshal(raw, &body) != nil {
		return false
	}
	for _, item := range body.Input {
		if item.EncryptedContent != "" && (item.Type == "reasoning" || item.Type == "compaction") {
			return true
		}
	}
	return false
}

type ResponsesItem struct {
	Type     string
	ID       string
	Status   string
	ToolCall *ResponsesToolCallItem
}

type ResponsesToolCallItem struct {
	CallID      string
	Name        string
	Namespace   string
	ServerLabel string
	ContainerID string
	Executor    ToolExecutor
}

type ResponsesToolUsage struct {
	WebSearchRequests int64
	ImageGen          *Usage
}

// ---------- POST /v1/responses ----------

type DiffractLLMResponsesRequest struct {
	Model      string             `json:"model"`
	Stream     *bool              `json:"stream,omitempty"`
	Background *bool              `json:"background,omitempty"`
	Store      *bool              `json:"store,omitempty"`
	Tools      []ResponsesToolRef `json:"tools,omitempty"`
	ResponsesStateRefs
	Raw json.RawMessage `json:"-"`
}

func (r *DiffractLLMResponsesRequest) IsStreaming() bool { return r.Stream != nil && *r.Stream }
func (r *DiffractLLMResponsesRequest) IsBackground() bool {
	return r.Background != nil && *r.Background
}

type DiffractLLMResponsesResponse struct {
	ID        string
	Model     string
	Status    ResponsesStatus
	Output    []ResponsesItem
	Usage     *Usage
	ToolUsage *ResponsesToolUsage
	Raw       json.RawMessage
}

// DiffractLLMResponsesStreamResponse is one SSE frame. Raw set: forward it. Raw empty and Error set: a
// gateway error frame. The stream ends after an Error or a terminal Type.
type DiffractLLMResponsesStreamResponse struct {
	Type     ResponsesStreamEventType
	Item     *ResponsesItem
	Response *DiffractLLMResponsesResponse
	Error    *errs.DiffractLLMError
	Raw      json.RawMessage
}

// ---------- retrieve, delete, input_items ----------

type DiffractLLMResponsesObjectRequest struct {
	ResponseID         string // as the client sent it
	UpstreamResponseID string // the provider's id, opened from the sealed one
	RawQuery           string // forwarded as sent
}

// ---------- input_tokens, compact ----------

type DiffractLLMResponsesModelRequest struct {
	Model string `json:"model"`
	ResponsesStateRefs
	Raw json.RawMessage `json:"-"`
}

// DiffractLLMResponsesPassthrough is a reply the gateway does not read: retrieve, delete, input_items, input_tokens.
type DiffractLLMResponsesPassthrough struct {
	Raw json.RawMessage
}

type DiffractLLMResponsesCompactResponse struct {
	Usage *Usage
	Raw   json.RawMessage
}

// ---------- built-in tool usage ----------

const defaultImageGenModel = "gpt-image-2"

// AddToolUsage fills the built-in tool counts, as bifrost does. calls are the tool invocations of the same response.
func (u *Usage) AddToolUsage(tu *ResponsesToolUsage, calls []ToolInvocation, tools []ResponsesToolRef) {
	if u == nil {
		return
	}
	imageModel := defaultImageGenModel
	for _, t := range tools {
		switch {
		case strings.HasPrefix(t.Type, "web_search"):
			u.SearchContextSize = cmp.Or(t.SearchContextSize, "medium")
		case t.Type == "image_generation":
			imageModel = cmp.Or(t.Model, defaultImageGenModel)
		}
	}
	var searches int64
	var containers []string
	for i := range calls {
		switch calls[i].Type {
		case "web_search":
			searches++
		case "code_interpreter":
			if id := calls[i].ContainerID; id != "" && !slices.Contains(containers, id) {
				containers = append(containers, id)
			}
		}
	}
	u.SearchQueries = searches
	u.CodeSessions = int64(len(containers))
	if tu == nil {
		return
	}
	if tu.WebSearchRequests > 0 {
		u.SearchQueries = tu.WebSearchRequests
	}
	if tu.ImageGen != nil && tu.ImageGen.TotalTokens > 0 {
		u.ImageGenModel, u.ImageGenTool = imageModel, tu.ImageGen
	}
}
