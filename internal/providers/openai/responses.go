package openai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/bytedance/sonic"
	"github.com/bytedance/sonic/ast"
	"go.uber.org/zap"

	"diffractllm/internal/core/errs"
	"diffractllm/internal/core/kinds"
	"diffractllm/internal/core/reqctx"
	"diffractllm/internal/logging"
	transportpkg "diffractllm/internal/transport"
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

// ToDMResponsesRequest returns the IR, or a *errs.DiffractLLMError for a request this gateway cannot serve yet.
func ToDMResponsesRequest(req *kinds.DiffractLLMResponsesRequest, rctx *reqctx.DiffractLLMContext) any {
	if req.IsBackground() {
		return errs.NewInvalidParameter("background", "background responses are not supported yet")
	}
	if rctx.RequestedCredentialID == "" && req.HasStoredState(rctx.BodyBytes) {
		return errs.NewInvalidParameter(reqctx.HeaderCredentialID, pinRequired)
	}
	rctx.RequestedModel = req.Model
	req.Raw = rctx.BodyBytes
	return req
}

func ToDMResponsesModelRequest(req *kinds.DiffractLLMResponsesModelRequest, rctx *reqctx.DiffractLLMContext) any {
	if rctx.RequestedCredentialID == "" && req.HasStoredState(rctx.BodyBytes) {
		return errs.NewInvalidParameter(reqctx.HeaderCredentialID, pinRequired)
	}
	rctx.RequestedModel = req.Model
	req.Raw = rctx.BodyBytes
	return req
}

// ToDMResponsesObjectRequest reads the response id and the query. The pin is checked by selection.
func ToDMResponsesObjectRequest(rctx *reqctx.DiffractLLMContext) any {
	query, err := url.ParseQuery(rctx.Request.URL.RawQuery)
	if err != nil {
		return errs.NewInvalidParameter("query", "the query string is not valid")
	}
	if query.Get("stream") == "true" {
		return errs.NewInvalidParameter("stream", "streaming a stored response is not supported yet")
	}
	return &kinds.DiffractLLMResponsesObjectRequest{
		ResponseID: rctx.Request.PathValue("response_id"),
		RawQuery:   rctx.Request.URL.RawQuery,
	}
}

func (u *OpenAIResponsesUsage) ToDMResponsesUsage() *kinds.Usage {
	if u == nil {
		return nil
	}
	out := &kinds.Usage{InputTokens: u.InputTokens, OutputTokens: u.OutputTokens, TotalTokens: u.TotalTokens}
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

func (t *OpenAIResponsesToolUsage) ToDMResponsesToolUsage() *kinds.ResponsesToolUsage {
	if t == nil {
		return nil
	}
	out := &kinds.ResponsesToolUsage{ImageGen: t.ImageGen.ToDMResponsesUsage()}
	if t.WebSearch != nil {
		out.WebSearchRequests = t.WebSearch.NumRequests
	}
	return out
}

func (h *OpenAIResponsesItemHeader) ToDMResponsesItem() kinds.ResponsesItem {
	item := kinds.ResponsesItem{Type: h.Type, ID: h.ID, Status: h.Status}
	if normalized, ok := kinds.ResponsesToolCallType(h.Type); ok {
		item.ToolCall = &kinds.ResponsesToolCallItem{
			CallID: h.CallID, Name: h.Name, Namespace: h.Namespace, ServerLabel: h.ServerLabel, ContainerID: h.ContainerID,
			Executor: kinds.ResponsesToolExecutor(normalized, h.Execution, h.Environment),
		}
	}
	return item
}

func (r *OpenAIResponsesResponse) ToDMResponsesResponse() *kinds.DiffractLLMResponsesResponse {
	out := &kinds.DiffractLLMResponsesResponse{
		ID: r.ID, Model: r.Model, Status: kinds.ResponsesStatus(r.Status),
		Usage: r.Usage.ToDMResponsesUsage(), ToolUsage: r.ToolUsage.ToDMResponsesToolUsage(),
	}
	if len(r.Output) > 0 {
		out.Output = make([]kinds.ResponsesItem, len(r.Output))
		for i := range r.Output {
			out.Output[i] = r.Output[i].ToDMResponsesItem()
		}
	}
	return out
}

// parseResponsesResponse never fails: a body the IR cannot read loses only its usage and tool calls (D14).
func parseResponsesResponse(body []byte) *kinds.DiffractLLMResponsesResponse {
	var wire OpenAIResponsesResponse
	if err := sonic.Unmarshal(body, &wire); err != nil {
		logging.For("openai").Warn("responses body not readable; usage and tool calls skipped", zap.Error(err))
		return &kinds.DiffractLLMResponsesResponse{Raw: body}
	}
	out := wire.ToDMResponsesResponse()
	out.Raw = body
	return out
}

// BuildResponsesPayload replaces only the top-level model; every other value keeps its bytes.
func BuildResponsesPayload(raw []byte, model string) ([]byte, *errs.DiffractLLMError) {
	if len(raw) == 0 {
		return nil, errs.NewInvalidRequestBody("responses request body is empty", nil)
	}
	root, err := sonic.Get(raw)
	if err != nil {
		return nil, errs.NewInvalidRequestBody("parsing responses request", err)
	}
	if current, err := root.Get("model").StrictString(); err == nil && current == model {
		return raw, nil
	}
	if _, err := root.Set("model", ast.NewString(model)); err != nil {
		return nil, errs.NewInvalidRequestBody("setting upstream model", err)
	}
	body, err := root.MarshalJSON()
	if err != nil {
		return nil, errs.NewInternalError("openai", "marshalling responses request", err)
	}
	return body, nil
}

type ResponsesCallConfig struct {
	Provider kinds.Provider
	Method   string
	URL      string
	Headers  map[string]string
	Body     []byte
}

func callResponsesUpstream(rctx *reqctx.DiffractLLMContext, transport *transportpkg.DiffractLLMTransport, cfg *ResponsesCallConfig) ([]byte, *errs.DiffractLLMError) {
	safeURL := transportpkg.SanitizeBackendURL(cfg.URL)
	result, derr := transport.ServeHTTP(rctx, &transportpkg.DiffractLLMTransportRequest{
		Method: cfg.Method, URL: cfg.URL, Body: cfg.Body, Headers: cfg.Headers,
	})
	if derr != nil {
		return nil, derr
	}
	respBody, err := io.ReadAll(result.Body)
	result.Body.Close()
	if err != nil {
		if errors.Is(rctx.Context().Err(), context.Canceled) {
			return nil, errs.NewClientCancelled("upstream response")
		}
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, errs.NewUpstreamTimeout(string(cfg.Provider), safeURL, err)
		}
		return nil, errs.NewUpstreamError(string(cfg.Provider), safeURL, http.StatusBadGateway, "reading response", err)
	}
	if result.Status != http.StatusOK {
		return nil, ParseError(cfg.Provider, safeURL, result.Status, respBody)
	}
	return respBody, nil
}

func HandleResponses(rctx *reqctx.DiffractLLMContext, transport *transportpkg.DiffractLLMTransport, cfg *ResponsesCallConfig) (*kinds.DiffractLLMResponsesResponse, *errs.DiffractLLMError) {
	body, derr := callResponsesUpstream(rctx, transport, cfg)
	if derr != nil {
		return nil, derr
	}
	return parseResponsesResponse(body), nil
}

func HandleResponsesPassthrough(rctx *reqctx.DiffractLLMContext, transport *transportpkg.DiffractLLMTransport, cfg *ResponsesCallConfig) (*kinds.DiffractLLMResponsesPassthrough, *errs.DiffractLLMError) {
	body, derr := callResponsesUpstream(rctx, transport, cfg)
	if derr != nil {
		return nil, derr
	}
	return &kinds.DiffractLLMResponsesPassthrough{Raw: body}, nil
}

// HandleResponsesCompact reads only usage: the compacted output is history and is skipped by sonic.
func HandleResponsesCompact(rctx *reqctx.DiffractLLMContext, transport *transportpkg.DiffractLLMTransport, cfg *ResponsesCallConfig) (*kinds.DiffractLLMResponsesCompactResponse, *errs.DiffractLLMError) {
	body, derr := callResponsesUpstream(rctx, transport, cfg)
	if derr != nil {
		return nil, derr
	}
	out := &kinds.DiffractLLMResponsesCompactResponse{Raw: body}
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

func ToOpenAIResponsesStreamError(e *errs.DiffractLLMError) *OpenAIResponsesStreamErrorFrame {
	if e == nil {
		return nil
	}
	code := string(e.Code)
	if e.ProviderErrorCode != "" {
		code = e.ProviderErrorCode
	}
	return &OpenAIResponsesStreamErrorFrame{Type: string(kinds.ResponsesStreamEventError), Code: code, Message: e.Message, Param: e.Parameter}
}

func HandleResponsesStream(rctx *reqctx.DiffractLLMContext, transport *transportpkg.DiffractLLMTransport, cfg *ResponsesCallConfig) (<-chan *kinds.DiffractLLMResponsesStreamResponse, *errs.DiffractLLMError) {
	safeURL := transportpkg.SanitizeBackendURL(cfg.URL)
	result, derr := transport.ServeHTTP(rctx, &transportpkg.DiffractLLMTransportRequest{
		Method: cfg.Method, URL: cfg.URL, Body: cfg.Body, Headers: cfg.Headers, IsStreaming: true,
	})
	if derr != nil {
		return nil, derr
	}
	if result.Status != http.StatusOK {
		respBody, err := readProviderErrorBody(result.Body)
		if err != nil {
			return nil, errs.NewUpstreamError(string(cfg.Provider), safeURL, result.Status, "reading streaming error response", err)
		}
		return nil, ParseError(cfg.Provider, safeURL, result.Status, respBody)
	}

	out := make(chan *kinds.DiffractLLMResponsesStreamResponse, 256)
	go func() {
		ended := pumpResponsesStream(rctx, cfg.Provider, safeURL, result.Body, out)
		// rctx may be back in the pool now; touch only the body.
		if ended {
			transportpkg.DrainStream(result.Body)
		}
		result.Body.Close()
	}()
	return out, nil
}

// pumpResponsesStream parses SSE frames into out and closes it; true means upstream ended the stream itself.
func pumpResponsesStream(rctx *reqctx.DiffractLLMContext, provider kinds.Provider, safeURL string, body io.Reader,
	out chan<- *kinds.DiffractLLMResponsesStreamResponse) bool {
	defer close(out)

	send := func(ev *kinds.DiffractLLMResponsesStreamResponse) bool {
		select {
		case out <- ev:
			return true
		case <-rctx.Context().Done():
			return false
		}
	}
	emitError := func(err *errs.DiffractLLMError) { send(&kinds.DiffractLLMResponsesStreamResponse{Error: err}) }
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
				emitError(errs.NewUpstreamError(string(provider), safeURL, http.StatusBadGateway,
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
		emitError(errs.NewUpstreamError(string(provider), safeURL, http.StatusBadGateway,
			fmt.Sprintf("SSE frame exceeds %d bytes", maxResponsesFrameBytes), err))
	case errors.Is(err, transportpkg.ErrStreamIdle):
		emitError(errs.NewUpstreamTimeout(string(provider), safeURL, err))
	case err != nil:
		emitError(errs.NewUpstreamUnavailable(string(provider), safeURL, err))
	default:
		emitError(errs.NewUpstreamUnavailable(string(provider), safeURL, errors.New("stream ended before a terminal event")))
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
func parseResponsesFrame(provider kinds.Provider, safeURL, event string, data []byte) *kinds.DiffractLLMResponsesStreamResponse {
	raw := append([]byte(nil), data...) // the scanner reuses its buffer
	skipped := func(err error) {
		logging.For("openai").Warn("responses stream frame not readable; forwarded as is", zap.String("event", event), zap.Error(err))
	}
	if event == "" {
		if node, err := sonic.Get(raw, "type"); err == nil {
			event, _ = node.String()
		}
	}
	eventType := kinds.ResponsesStreamEventType(event)
	ev := &kinds.DiffractLLMResponsesStreamResponse{Type: eventType, Raw: raw}

	switch {
	case eventType == kinds.ResponsesStreamEventOutputItemAdded, eventType == kinds.ResponsesStreamEventOutputItemDone:
		var wire openAIResponsesStreamItem
		if err := sonic.Unmarshal(raw, &wire); err != nil || wire.Item == nil {
			skipped(err)
			break
		}
		item := wire.Item.ToDMResponsesItem()
		ev.Item = &item

	case eventType == kinds.ResponsesStreamEventCreated, eventType.IsTerminal():
		var wire openAIResponsesStreamResponse
		if err := sonic.Unmarshal(raw, &wire); err != nil {
			skipped(err)
		} else {
			r := &wire.Response
			ev.Response = &kinds.DiffractLLMResponsesResponse{
				ID: r.ID, Model: r.Model, Status: kinds.ResponsesStatus(r.Status),
				Usage: r.Usage.ToDMResponsesUsage(), ToolUsage: r.ToolUsage.ToDMResponsesToolUsage(),
			}
		}
		if eventType == kinds.ResponsesStreamEventFailed {
			ev.Error = upstreamStreamError(provider, safeURL, wire.Response.Error, raw)
		}

	case eventType == kinds.ResponsesStreamEventError:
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

func upstreamStreamError(provider kinds.Provider, safeURL string, body *openAIResponsesErrorBody, raw []byte) *errs.DiffractLLMError {
	e := errs.NewUpstreamError(string(provider), safeURL, http.StatusBadGateway, "error event in responses stream", nil)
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
