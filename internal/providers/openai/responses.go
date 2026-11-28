package openaiprovider

import (
	"bufio"
	"bytes"
	"context"
	"diffractllm/internal/core"
	"diffractllm/internal/dataplane"
	"diffractllm/internal/observability/logging"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/bytedance/sonic"
	"github.com/bytedance/sonic/ast"
	"go.uber.org/zap"
)

type openAIResponsesInputTokensDetails struct {
	CachedTokens     int64 `json:"cached_tokens,omitempty"`
	CacheWriteTokens int64 `json:"cache_write_tokens,omitempty"`
}

type openAIResponsesOutputTokensDetails struct {
	ReasoningTokens int64 `json:"reasoning_tokens,omitempty"`
}

type OpenAIResponsesUsage struct {
	InputTokens         int64                               `json:"input_tokens"`
	OutputTokens        int64                               `json:"output_tokens"`
	TotalTokens         int64                               `json:"total_tokens"`
	InputTokensDetails  *openAIResponsesInputTokensDetails  `json:"input_tokens_details,omitempty"`
	OutputTokensDetails *openAIResponsesOutputTokensDetails `json:"output_tokens_details,omitempty"`
}

type OpenAIResponsesToolUsage struct {
	WebSearch *struct {
		NumRequests int64 `json:"num_requests"`
	} `json:"web_search,omitempty"`
	ImageGen *OpenAIResponsesUsage `json:"image_gen,omitempty"`
}

// OpenAIResponsesItemHeader reads the item fields the gateway keeps; sonic skips content, arguments and results.
type OpenAIResponsesItemHeader struct {
	ID          string          `json:"id,omitempty"`
	Type        string          `json:"type"`
	Status      string          `json:"status,omitempty"`
	CallID      string          `json:"call_id,omitempty"`
	Name        string          `json:"name,omitempty"`
	Namespace   string          `json:"namespace,omitempty"`
	ServerLabel string          `json:"server_label,omitempty"`
	ContainerID string          `json:"container_id,omitempty"`
	Execution   string          `json:"execution,omitempty"`
	Environment json.RawMessage `json:"environment,omitempty"`
}

type OpenAIResponsesResponse struct {
	ID        string                      `json:"id"`
	Model     string                      `json:"model"`
	Status    string                      `json:"status"`
	Output    []OpenAIResponsesItemHeader `json:"output"`
	Usage     *OpenAIResponsesUsage       `json:"usage,omitempty"`
	ToolUsage *OpenAIResponsesToolUsage   `json:"tool_usage,omitempty"`
}

const pinRequired = "previous_response_id, conversation and encrypted input items need this header, set to the id of the credential that created them"

// ToDMResponsesRequest returns the IR, or a *core.DiffractLLMError for a request this gateway cannot serve yet.
func ToDMResponsesRequest(req *core.DiffractLLMResponsesRequest, rctx *core.DiffractLLMContext) any {
	if req.IsBackground() {
		return core.NewInvalidParameter("background", "background responses are not supported yet")
	}
	if rctx.RequestedCredentialID == "" && req.HasStoredState(rctx.BodyBytes) {
		return core.NewInvalidParameter(core.HeaderCredentialID, pinRequired)
	}
	rctx.RequestedModel = req.Model
	req.Raw = rctx.BodyBytes
	return req
}

func ToDMResponsesModelRequest(req *core.DiffractLLMResponsesModelRequest, rctx *core.DiffractLLMContext) any {
	if rctx.RequestedCredentialID == "" && req.HasStoredState(rctx.BodyBytes) {
		return core.NewInvalidParameter(core.HeaderCredentialID, pinRequired)
	}
	rctx.RequestedModel = req.Model
	req.Raw = rctx.BodyBytes
	return req
}

// ToDMResponsesObjectRequest reads the response id and the query. The pin is checked by selection.
func ToDMResponsesObjectRequest(rctx *core.DiffractLLMContext) any {
	query, err := url.ParseQuery(rctx.Request.URL.RawQuery)
	if err != nil {
		return core.NewInvalidParameter("query", "the query string is not valid")
	}
	if query.Get("stream") == "true" {
		return core.NewInvalidParameter("stream", "streaming a stored response is not supported yet")
	}
	return &core.DiffractLLMResponsesObjectRequest{
		ResponseID: rctx.Request.PathValue("response_id"),
		RawQuery:   rctx.Request.URL.RawQuery,
	}
}

func (u *OpenAIResponsesUsage) ToDMResponsesUsage() *core.Usage {
	if u == nil {
		return nil
	}
	out := &core.Usage{InputTokens: u.InputTokens, OutputTokens: u.OutputTokens, TotalTokens: u.TotalTokens}
	if d := u.InputTokensDetails; d != nil {
		out.CachedInputTokens, out.CacheCreationTokens = d.CachedTokens, d.CacheWriteTokens
	}
	if d := u.OutputTokensDetails; d != nil {
		out.ReasoningTokens = d.ReasoningTokens
	}
	if out.TotalTokens == 0 {
		out.TotalTokens = out.InputTokens + out.OutputTokens
	}
	return out
}

func (t *OpenAIResponsesToolUsage) ToDMResponsesToolUsage() *core.ResponsesToolUsage {
	if t == nil {
		return nil
	}
	out := &core.ResponsesToolUsage{ImageGen: t.ImageGen.ToDMResponsesUsage()}
	if t.WebSearch != nil {
		out.WebSearchRequests = t.WebSearch.NumRequests
	}
	return out
}

func (h *OpenAIResponsesItemHeader) ToDMResponsesItem() core.ResponsesItem {
	item := core.ResponsesItem{Type: h.Type, ID: h.ID, Status: h.Status}
	if normalized, ok := core.ResponsesToolCallType(h.Type); ok {
		item.ToolCall = &core.ResponsesToolCallItem{
			CallID: h.CallID, Name: h.Name, Namespace: h.Namespace, ServerLabel: h.ServerLabel, ContainerID: h.ContainerID,
			Executor: core.ResponsesToolExecutor(normalized, h.Execution, h.Environment),
		}
	}
	return item
}

func (r *OpenAIResponsesResponse) ToDMResponsesResponse() *core.DiffractLLMResponsesResponse {
	out := &core.DiffractLLMResponsesResponse{
		ID: r.ID, Model: r.Model, Status: core.ResponsesStatus(r.Status),
		Usage: r.Usage.ToDMResponsesUsage(), ToolUsage: r.ToolUsage.ToDMResponsesToolUsage(),
	}
	if len(r.Output) > 0 {
		out.Output = make([]core.ResponsesItem, len(r.Output))
		for i := range r.Output {
			out.Output[i] = r.Output[i].ToDMResponsesItem()
		}
	}
	return out
}

// parseResponsesResponse never fails: a body the IR cannot read loses only its usage and tool calls (D14).
func parseResponsesResponse(body []byte) *core.DiffractLLMResponsesResponse {
	var wire OpenAIResponsesResponse
	if err := sonic.Unmarshal(body, &wire); err != nil {
		logging.For("openai").Warn("responses body not readable; usage and tool calls skipped", zap.Error(err))
		return &core.DiffractLLMResponsesResponse{Raw: body}
	}
	out := wire.ToDMResponsesResponse()
	out.Raw = body
	return out
}

// BuildResponsesPayload replaces only the top-level model; every other value keeps its bytes.
func BuildResponsesPayload(raw []byte, model string) ([]byte, *core.DiffractLLMError) {
	if len(raw) == 0 {
		return nil, core.NewInvalidRequestBody("responses request body is empty", nil)
	}
	root, err := sonic.Get(raw)
	if err != nil {
		return nil, core.NewInvalidRequestBody("parsing responses request", err)
	}
	if current, err := root.Get("model").StrictString(); err == nil && current == model {
		return raw, nil
	}
	if _, err := root.Set("model", ast.NewString(model)); err != nil {
		return nil, core.NewInvalidRequestBody("setting upstream model", err)
	}
	body, err := root.MarshalJSON()
	if err != nil {
		return nil, core.NewInternalError("openai", "marshalling responses request", err)
	}
	return body, nil
}

type ResponsesCallConfig struct {
	Provider core.Provider
	Method   string
	URL      string
	Headers  map[string]string
	Body     []byte
}

func callResponsesUpstream(rctx *core.DiffractLLMContext, transport *dataplane.DiffractLLMTransport, cfg *ResponsesCallConfig) ([]byte, *core.DiffractLLMError) {
	safeURL := core.SanitizeBackendURL(cfg.URL)
	result, derr := transport.ServeHTTP(rctx, &dataplane.DiffractLLMTransportRequest{
		Method: cfg.Method, URL: cfg.URL, Body: cfg.Body, Headers: cfg.Headers,
	})
	if derr != nil {
		return nil, derr
	}
	respBody, err := io.ReadAll(result.Body)
	result.Body.Close()
	if err != nil {
		if errors.Is(rctx.Context().Err(), context.Canceled) {
			return nil, core.NewClientCancelled("upstream response")
		}
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, core.NewUpstreamTimeout(string(cfg.Provider), safeURL, err)
		}
		return nil, core.NewUpstreamError(string(cfg.Provider), safeURL, http.StatusBadGateway, "reading response", err)
	}
	if result.Status != http.StatusOK {
		return nil, ParseError(cfg.Provider, safeURL, result.Status, respBody)
	}
	return respBody, nil
}

func HandleResponses(rctx *core.DiffractLLMContext, transport *dataplane.DiffractLLMTransport, cfg *ResponsesCallConfig) (*core.DiffractLLMResponsesResponse, *core.DiffractLLMError) {
	body, derr := callResponsesUpstream(rctx, transport, cfg)
	if derr != nil {
		return nil, derr
	}
	return parseResponsesResponse(body), nil
}

func HandleResponsesPassthrough(rctx *core.DiffractLLMContext, transport *dataplane.DiffractLLMTransport, cfg *ResponsesCallConfig) (*core.DiffractLLMResponsesPassthrough, *core.DiffractLLMError) {
	body, derr := callResponsesUpstream(rctx, transport, cfg)
	if derr != nil {
		return nil, derr
	}
	return &core.DiffractLLMResponsesPassthrough{Raw: body}, nil
}

// HandleResponsesCompact reads only usage: the compacted output is history and is skipped by sonic.
func HandleResponsesCompact(rctx *core.DiffractLLMContext, transport *dataplane.DiffractLLMTransport, cfg *ResponsesCallConfig) (*core.DiffractLLMResponsesCompactResponse, *core.DiffractLLMError) {
	body, derr := callResponsesUpstream(rctx, transport, cfg)
	if derr != nil {
		return nil, derr
	}
	out := &core.DiffractLLMResponsesCompactResponse{Raw: body}
	var wire struct {
		Usage *OpenAIResponsesUsage `json:"usage"`
	}
	if err := sonic.Unmarshal(body, &wire); err != nil {
		logging.For("openai").Warn("responses compact body not readable; usage skipped", zap.Error(err))
		return out, nil
	}
	out.Usage = wire.Usage.ToDMResponsesUsage()
	return out, nil
}

// ---------- stream ----------

const maxResponsesFrameBytes = 10 << 20

type openAIResponsesErrorBody struct {
	Code    *string `json:"code,omitempty"`
	Message string  `json:"message,omitempty"`
	Param   *string `json:"param,omitempty"`
}

type openAIResponsesStreamItem struct {
	Item *OpenAIResponsesItemHeader `json:"item"`
}

// openAIResponsesStreamResponse reads the created and terminal events; output is skipped (items come from
// the output_item events).
type openAIResponsesStreamResponse struct {
	Response struct {
		ID        string                    `json:"id"`
		Model     string                    `json:"model"`
		Status    string                    `json:"status"`
		Usage     *OpenAIResponsesUsage     `json:"usage,omitempty"`
		ToolUsage *OpenAIResponsesToolUsage `json:"tool_usage,omitempty"`
		Error     *openAIResponsesErrorBody `json:"error,omitempty"`
	} `json:"response"`
}

// openAIResponsesStreamError reads the "error" event: flat today, nested in older versions.
type openAIResponsesStreamError struct {
	openAIResponsesErrorBody
	Error *openAIResponsesErrorBody `json:"error,omitempty"`
}

// OpenAIResponsesStreamErrorFrame is the "error" event the gateway writes when it ends a stream itself.
type OpenAIResponsesStreamErrorFrame struct {
	Type    string  `json:"type"`
	Code    string  `json:"code"`
	Message string  `json:"message"`
	Param   *string `json:"param"`
}

func ToOpenAIResponsesStreamError(e *core.DiffractLLMError) *OpenAIResponsesStreamErrorFrame {
	if e == nil {
		return nil
	}
	code := string(e.Code)
	if e.ProviderErrorCode != "" {
		code = e.ProviderErrorCode
	}
	return &OpenAIResponsesStreamErrorFrame{Type: string(core.ResponsesStreamEventError), Code: code, Message: e.Message, Param: e.Parameter}
}

func HandleResponsesStream(rctx *core.DiffractLLMContext, transport *dataplane.DiffractLLMTransport, cfg *ResponsesCallConfig) (<-chan *core.DiffractLLMResponsesStreamResponse, *core.DiffractLLMError) {
	safeURL := core.SanitizeBackendURL(cfg.URL)
	result, derr := transport.ServeHTTP(rctx, &dataplane.DiffractLLMTransportRequest{
		Method: cfg.Method, URL: cfg.URL, Body: cfg.Body, Headers: cfg.Headers, IsStreaming: true,
	})
	if derr != nil {
		return nil, derr
	}
	if result.Status != http.StatusOK {
		respBody, err := readProviderErrorBody(result.Body)
		if err != nil {
			return nil, core.NewUpstreamError(string(cfg.Provider), safeURL, result.Status, "reading streaming error response", err)
		}
		return nil, ParseError(cfg.Provider, safeURL, result.Status, respBody)
	}

	out := make(chan *core.DiffractLLMResponsesStreamResponse, 256)
	go func() {
		ended := pumpResponsesStream(rctx, cfg.Provider, safeURL, result.Body, out)
		// rctx may be back in the pool now; touch only the body.
		if ended {
			dataplane.DrainStream(result.Body)
		}
		result.Body.Close()
	}()
	return out, nil
}

// pumpResponsesStream parses SSE frames into out and closes it; true means upstream ended the stream itself.
func pumpResponsesStream(rctx *core.DiffractLLMContext, provider core.Provider, safeURL string, body io.Reader,
	out chan<- *core.DiffractLLMResponsesStreamResponse) bool {
	defer close(out)

	send := func(ev *core.DiffractLLMResponsesStreamResponse) bool {
		select {
		case out <- ev:
			return true
		case <-rctx.Context().Done():
			return false
		}
	}
	emitError := func(err *core.DiffractLLMError) { send(&core.DiffractLLMResponsesStreamResponse{Error: err}) }
	dispatch := func(event string, data []byte) (done, ended bool) {
		ev := parseResponsesFrame(provider, safeURL, event, data)
		if !send(ev) {
			return true, false
		}
		if ev.Type.IsTerminal() || ev.Error != nil {
			return true, true
		}
		return false, false
	}

	sc := bufio.NewScanner(body)
	sc.Buffer(make([]byte, 8<<10), maxResponsesFrameBytes)
	var event string
	var data []byte
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 {
			if len(data) > 0 {
				if done, ended := dispatch(event, data); done {
					return ended
				}
			}
			event, data = "", data[:0]
			continue
		}
		if line[0] == ':' {
			continue
		}
		field, value := splitSSELine(line)
		switch field {
		case "event":
			event = string(value)
		case "data":
			if len(data)+len(value)+1 > maxResponsesFrameBytes {
				emitError(core.NewUpstreamError(string(provider), safeURL, http.StatusBadGateway,
					fmt.Sprintf("SSE frame exceeds %d bytes", maxResponsesFrameBytes), nil))
				return false
			}
			if len(data) > 0 {
				data = append(data, '\n')
			}
			data = append(data, value...)
		}
	}
	if sc.Err() == nil && len(data) > 0 && rctx.Context().Err() == nil {
		if done, ended := dispatch(event, data); done {
			return ended
		}
	}
	if rctx.Context().Err() != nil {
		return false
	}
	switch err := sc.Err(); {
	case errors.Is(err, bufio.ErrTooLong):
		emitError(core.NewUpstreamError(string(provider), safeURL, http.StatusBadGateway,
			fmt.Sprintf("SSE frame exceeds %d bytes", maxResponsesFrameBytes), err))
	case errors.Is(err, dataplane.ErrStreamIdle):
		emitError(core.NewUpstreamTimeout(string(provider), safeURL, err))
	case err != nil:
		emitError(core.NewUpstreamUnavailable(string(provider), safeURL, err))
	default:
		emitError(core.NewUpstreamUnavailable(string(provider), safeURL, errors.New("stream ended before a terminal event")))
	}
	return false
}

func splitSSELine(line []byte) (field string, value []byte) {
	i := bytes.IndexByte(line, ':')
	if i < 0 {
		return string(line), nil
	}
	value = line[i+1:]
	if len(value) > 0 && value[0] == ' ' {
		value = value[1:]
	}
	return string(line[:i]), value
}

// parseResponsesFrame never fails: the client gets the frame as it came; a frame the IR cannot read loses
// only its usage or tool call. Only created, output_item, terminal and error events are read.
func parseResponsesFrame(provider core.Provider, safeURL, event string, data []byte) *core.DiffractLLMResponsesStreamResponse {
	raw := append([]byte(nil), data...) // the scanner reuses its buffer
	skipped := func(err error) {
		logging.For("openai").Warn("responses stream frame not readable; forwarded as is", zap.String("event", event), zap.Error(err))
	}
	if event == "" {
		if node, err := sonic.Get(raw, "type"); err == nil {
			event, _ = node.String()
		}
	}
	eventType := core.ResponsesStreamEventType(event)
	ev := &core.DiffractLLMResponsesStreamResponse{Type: eventType, Raw: raw}

	switch {
	case eventType == core.ResponsesStreamEventOutputItemAdded, eventType == core.ResponsesStreamEventOutputItemDone:
		var wire openAIResponsesStreamItem
		if err := sonic.Unmarshal(raw, &wire); err != nil || wire.Item == nil {
			skipped(err)
			break
		}
		item := wire.Item.ToDMResponsesItem()
		ev.Item = &item

	case eventType == core.ResponsesStreamEventCreated, eventType.IsTerminal():
		var wire openAIResponsesStreamResponse
		if err := sonic.Unmarshal(raw, &wire); err != nil {
			skipped(err)
		} else {
			r := &wire.Response
			ev.Response = &core.DiffractLLMResponsesResponse{
				ID: r.ID, Model: r.Model, Status: core.ResponsesStatus(r.Status),
				Usage: r.Usage.ToDMResponsesUsage(), ToolUsage: r.ToolUsage.ToDMResponsesToolUsage(),
			}
		}
		if eventType == core.ResponsesStreamEventFailed {
			ev.Error = upstreamStreamError(provider, safeURL, wire.Response.Error, raw)
		}

	case eventType == core.ResponsesStreamEventError:
		var wire openAIResponsesStreamError
		if err := sonic.Unmarshal(raw, &wire); err != nil {
			skipped(err)
			ev.Error = upstreamStreamError(provider, safeURL, nil, raw)
			break
		}
		errBody := &wire.openAIResponsesErrorBody
		if wire.Error != nil {
			errBody = wire.Error
		}
		ev.Error = upstreamStreamError(provider, safeURL, errBody, raw)
	}
	return ev
}

func upstreamStreamError(provider core.Provider, safeURL string, body *openAIResponsesErrorBody, raw []byte) *core.DiffractLLMError {
	e := core.NewUpstreamError(string(provider), safeURL, http.StatusBadGateway, "error event in responses stream", nil)
	e.ProviderErrorDetail = raw
	if body == nil {
		return e
	}
	if body.Message != "" {
		e.Message = body.Message
	}
	if body.Code != nil {
		e.ProviderErrorCode = *body.Code
	}
	e.Parameter = body.Param
	return e
}
