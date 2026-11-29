package openai

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"

	"github.com/bytedance/sonic"

	"diffractllm/internal/core/errs"
	"diffractllm/internal/core/kinds"
	"diffractllm/internal/core/reqctx"
	transportpkg "diffractllm/internal/transport"
)

func (u *OpenAIChatCompletionUsage) ToDMChatCompletionUsage() *kinds.Usage {
	if u == nil {
		return nil
	}
	out := &kinds.Usage{
		InputTokens:  u.PromptTokens,
		OutputTokens: u.CompletionTokens,
	}
	if d := u.PromptTokensDetails; d != nil {
		out.CachedInputTokens = d.CachedTokens
		out.InputAudioTokens = d.AudioTokens
		out.InputImageTokens = d.ImageTokens
		out.CacheCreationTokens = d.CacheWriteTokens
	}
	if d := u.CompletionTokensDetails; d != nil {
		out.ReasoningTokens = d.ReasoningTokens
		out.OutputAudioTokens = d.AudioTokens
		out.AcceptedPredictionTokens = d.AcceptedPredictionTokens
		out.RejectedPredictionTokens = d.RejectedPredictionTokens
	}
	out.TotalTokens = u.TotalTokens
	return out
}

func ToOpenAIChatCompletionUsage(u *kinds.Usage) *OpenAIChatCompletionUsage {
	if u == nil {
		return nil
	}
	out := &OpenAIChatCompletionUsage{
		PromptTokens:     u.InputTokens,
		CompletionTokens: u.OutputTokens,
		TotalTokens:      u.TotalTokens,
	}
	if out.TotalTokens == 0 {
		out.TotalTokens = u.InputTokens + u.OutputTokens
	}

	if u.CachedInputTokens > 0 || u.CacheCreationTokens > 0 ||
		u.InputAudioTokens > 0 || u.InputImageTokens > 0 {
		out.PromptTokensDetails = &openAIChatPromptTokensDetails{
			CachedTokens:     u.CachedInputTokens,
			CacheWriteTokens: u.CacheCreationTokens,
			AudioTokens:      u.InputAudioTokens,
			ImageTokens:      u.InputImageTokens,
		}
	}
	if u.ReasoningTokens > 0 || u.OutputAudioTokens > 0 ||
		u.AcceptedPredictionTokens > 0 || u.RejectedPredictionTokens > 0 {
		out.CompletionTokensDetails = &openAIChatCompletionTokensDetails{
			ReasoningTokens:          u.ReasoningTokens,
			AudioTokens:              u.OutputAudioTokens,
			AcceptedPredictionTokens: u.AcceptedPredictionTokens,
			RejectedPredictionTokens: u.RejectedPredictionTokens,
		}
	}
	return out
}

func (r *OpenAIChatCompletionRequest) ToDMChatCompletionRequest(rctx *reqctx.DiffractLLMContext) *kinds.DiffractLLMChatCompletionRequest {
	params := r.DiffractLLMChatParameters
	if params.MaxCompletionTokens == nil && r.MaxTokens != nil {
		params.MaxCompletionTokens = r.MaxTokens
	}
	rctx.RequestedModel = r.Model
	return &kinds.DiffractLLMChatCompletionRequest{
		Model:      r.Model,
		Messages:   r.Messages,
		Parameters: &params,
		Raw:        rctx.BodyBytes,
	}
}

func ToOpenAIChatCompletionRequest(req *kinds.DiffractLLMChatCompletionRequest, model string) *OpenAIChatCompletionRequest {
	if model == "" {
		model = req.Model
	}
	out := &OpenAIChatCompletionRequest{Model: model, Messages: req.Messages}
	if req.Parameters != nil {
		out.DiffractLLMChatParameters = *req.Parameters
	}
	return out
}

// Non-stream

func (r *OpenAIChatCompletionResponse) ToDMChatCompletionResponse() *kinds.DiffractLLMChatCompletionResponse {
	out := r.DiffractLLMChatCompletionResponse
	out.Usage = r.Usage.ToDMChatCompletionUsage()
	return &out
}

func ToOpenAIChatCompletionResponse(res *kinds.DiffractLLMChatCompletionResponse) *OpenAIChatCompletionResponse {
	if res == nil {
		return nil
	}
	out := OpenAIChatCompletionResponse{DiffractLLMChatCompletionResponse: *res}
	out.Usage = ToOpenAIChatCompletionUsage(res.Usage)
	return &out
}

// Streaming response chunk

func (c *OpenAIChatCompletionStreamResponse) ToDMChatCompletionStreamResponse() *kinds.DiffractLLMChatCompletionStreamResponse {
	out := c.DiffractLLMChatCompletionStreamResponse
	out.Usage = c.Usage.ToDMChatCompletionUsage()
	out.Type = c.streamEventType()
	return &out
}

const objectChatCompletionChunk = "chat.completion.chunk"

func (c *OpenAIChatCompletionStreamResponse) streamEventType() kinds.ChatStreamEventType {
	switch {
	case c.Object != objectChatCompletionChunk:
		return kinds.StreamEventError
	case len(c.Choices) == 0 && c.Usage != nil:
		return kinds.StreamEventComplete
	default:
		return kinds.StreamEventDelta
	}
}

func ToOpenAIChatCompletionStreamResponse(c *kinds.DiffractLLMChatCompletionStreamResponse) *OpenAIChatCompletionStreamResponse {
	if c == nil {
		return nil
	}
	out := &OpenAIChatCompletionStreamResponse{DiffractLLMChatCompletionStreamResponse: *c}
	out.Usage = ToOpenAIChatCompletionUsage(c.Usage)
	return out
}

func BuildChatCompletionPayload(req *kinds.DiffractLLMChatCompletionRequest, model string, stream bool) ([]byte, *errs.DiffractLLMError) {
	if req == nil {
		return nil, errs.NewInvalidRequestBody("chat request is required", nil)
	}

	wire := ToOpenAIChatCompletionRequest(req, model)
	if stream {
		wire.Stream = &stream
		// Billing needs the usage chunk. A copy, so the client's request still says what the client asked
		// for: the server forwards that chunk only when it did (DiffractLLMChatCompletionRequest.IncludeUsage).
		var opts kinds.ChatStreamOptions
		if wire.StreamOptions != nil {
			opts = *wire.StreamOptions
		}
		t := true
		opts.IncludeUsage = &t
		wire.StreamOptions = &opts
	}

	body, err := sonic.Marshal(wire)
	if err != nil {
		return nil, errs.NewInternalError("openai", "marshalling chat request", err)
	}
	return body, nil
}

const maxProviderErrorBodyBytes = 1 << 20

type ChatCompletionConfig struct {
	Provider kinds.Provider
	URL      string
	Model    string
	Request  *kinds.DiffractLLMChatCompletionRequest
	Headers  map[string]string
}

func HandleChatCompletion(rctx *reqctx.DiffractLLMContext, transport *transportpkg.DiffractLLMTransport, cfg *ChatCompletionConfig) (*kinds.DiffractLLMChatCompletionResponse, *errs.DiffractLLMError) {
	safeURL := transportpkg.SanitizeBackendURL(cfg.URL)
	body, derr := BuildChatCompletionPayload(cfg.Request, cfg.Model, false)
	if derr != nil {
		return nil, derr
	}
	result, derr := transport.ServeHTTP(rctx, &transportpkg.DiffractLLMTransportRequest{
		Method:  http.MethodPost,
		URL:     cfg.URL,
		Body:    body,
		Headers: cfg.Headers,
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

	var wire OpenAIChatCompletionResponse
	if err := sonic.Unmarshal(respBody, &wire); err != nil {
		return nil, errs.NewUpstreamError(string(cfg.Provider), safeURL, http.StatusBadGateway, "unmarshalling response", err)
	}
	if rctx.SDKProvider == kinds.ProviderOpenAI {
		wire.Raw = respBody
	}
	return wire.ToDMChatCompletionResponse(), nil

}

func HandleChatCompletionStream(rctx *reqctx.DiffractLLMContext, transport *transportpkg.DiffractLLMTransport, cfg *ChatCompletionConfig) (<-chan *kinds.DiffractLLMChatCompletionStreamResponse, *errs.DiffractLLMError) {
	safeURL := transportpkg.SanitizeBackendURL(cfg.URL)
	body, derr := BuildChatCompletionPayload(cfg.Request, cfg.Model, true)
	if derr != nil {
		return nil, derr
	}
	result, derr := transport.ServeHTTP(rctx, &transportpkg.DiffractLLMTransportRequest{
		Method:      http.MethodPost,
		URL:         cfg.URL,
		Body:        body,
		Headers:     cfg.Headers,
		IsStreaming: true,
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

	passthrough := rctx.SDKProvider == kinds.ProviderOpenAI
	responseChan := make(chan *kinds.DiffractLLMChatCompletionStreamResponse, 256)

	go func() {
		done := pumpStream(rctx, cfg.Provider, safeURL, result.Body, responseChan, passthrough)
		// rctx may be back in the pool now; touch only the body.
		if done {
			transportpkg.DrainStream(result.Body)
		}
		result.Body.Close()
	}()
	return responseChan, nil
}

var (
	dataPrefix = []byte("data:")
	dataEnd    = []byte("[DONE]")
)

// pumpStream parses SSE frames into out and closes it; true means the stream ended with [DONE].
func pumpStream(rctx *reqctx.DiffractLLMContext, provider kinds.Provider, safeURL string, body io.Reader,
	out chan<- *kinds.DiffractLLMChatCompletionStreamResponse, passthrough bool) bool {
	defer close(out)

	sc := bufio.NewScanner(body)
	sc.Buffer(make([]byte, 8<<10), 1<<20) // deltas are small; grows to 1 MB for large tool-call frames
	streamClosed := false
	emitError := func(streamErr *errs.DiffractLLMError) {
		select {
		case out <- &kinds.DiffractLLMChatCompletionStreamResponse{
			Type:  kinds.StreamEventError,
			Error: streamErr,
		}:
		case <-rctx.Context().Done():
		}
	}

	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 || line[0] == ':' {
			continue
		}
		if !bytes.HasPrefix(line, dataPrefix) {
			continue
		}

		delta := bytes.TrimSpace(bytes.TrimPrefix(line, dataPrefix))
		if len(delta) == 0 {
			continue
		}

		if bytes.Equal(delta, dataEnd) {
			streamClosed = true
			break
		}

		var wire OpenAIChatCompletionStreamResponse
		if err := sonic.Unmarshal(delta, &wire); err != nil {
			emitError(errs.NewUpstreamError(string(provider), safeURL, http.StatusBadGateway, "invalid OpenAI SSE data frame", err))
			return false
		}
		if wire.Object != objectChatCompletionChunk {
			if wire.Object == "" && len(wire.Choices) == 0 && wire.Error == nil {
				continue
			}
			emitError(ParseError(provider, safeURL, http.StatusBadGateway, delta))
			return false
		}
		chunk := wire.ToDMChatCompletionStreamResponse()
		if passthrough {
			chunk.Raw = append([]byte(nil), delta...)
		}

		select {
		case out <- chunk:
		case <-rctx.Context().Done():
			return false
		}
	}

	if rctx.Context().Err() != nil {
		return false
	}

	var err error
	switch {
	case sc.Err() != nil:
		err = sc.Err()
	case !streamClosed:
		err = errors.New("stream ended before [DONE]")
	default:
		return true
	}

	streamErr := errs.NewUpstreamUnavailable(string(provider), safeURL, err)
	if errors.Is(err, transportpkg.ErrStreamIdle) {
		streamErr = errs.NewUpstreamTimeout(string(provider), safeURL, err)
	}
	emitError(streamErr)
	return false
}

func readProviderErrorBody(body io.ReadCloser) ([]byte, error) {
	defer body.Close()

	reader := io.LimitReader(body, maxProviderErrorBodyBytes+1)
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}
	if len(data) > maxProviderErrorBodyBytes {
		return nil, errors.New("provider error response exceeds size limit")
	}
	return data, nil
}
