package server

import (
	"net/http"

	"github.com/bytedance/sonic"
	"go.uber.org/zap"

	"diffractllm/internal/catalog"
	"diffractllm/internal/core/errs"
	"diffractllm/internal/core/kinds"
	"diffractllm/internal/core/reqctx"
	"diffractllm/internal/credential"
	"diffractllm/internal/providers"
)

const statusClientClosed = errs.StatusClientClosedRequest

func (ds *DiffractLLMServer) chatCompletion(
	rctx *reqctx.DiffractLLMContext, desc *providers.RouteDescriptor,
	providerInstance providers.Provider, cred *credential.Credential,
	pricing *catalog.Pricing, req *kinds.DiffractLLMChatCompletionRequest) {

	if req.IsStreaming() {

		if _, ok := rctx.Writer.(http.Flusher); !ok {
			writeErr(rctx, desc, errs.NewInternalError("server-handler", "client does not support streaming", nil))
			return
		}

		streamResCh, err := providerInstance.ChatCompletionStream(rctx, req, cred)
		if err != nil {
			writeErr(rctx, desc, err)
			return
		}

		rctx.SetHeader("Content-Type", "text/event-stream")
		rctx.SetHeader("Cache-Control", "no-cache")
		rctx.SetHeader("Connection", "keep-alive")
		rctx.SetHeader("X-Accel-Buffering", "no")
		rctx.Writer.WriteHeader(http.StatusOK)
		rctx.ResponseStatus = http.StatusOK
		rctx.Flush()

		ctx := rctx.Context()

		invocations := kinds.ChatToolInvocationCollector{KeepAnswer: ds.metrics.KeepsAnswers()}
		var envelope kinds.ChatResponseEnvelope
		defer func() {
			rctx.ToolInvocations = invocations.Invocations()
			if invocations.KeepAnswer && envelope.ID != "" {
				envelope.Object, envelope.Usage = "chat.completion", rctx.Usage
				rctx.ResponseBody, _ = sonic.Marshal(kinds.DiffractLLMChatCompletionResponse{
					ChatResponseEnvelope: envelope, Choices: []kinds.ChatResponseChoice{invocations.Answer(rctx.FinishReason)},
				})
			}
		}()

		for chunk := range streamResCh {
			select {
			case <-ctx.Done():
				rctx.StreamAborted = true
				rctx.ResponseStatus = statusClientClosed
				awaitStreamEnd(streamResCh)
				ds.price(rctx, pricing)
				return
			default:
			}

			if chunk == nil {
				continue
			}

			if chunk.Type == kinds.StreamEventError {
				event, payload := desc.FromDiffractError(chunk.Error)
				writeSSE(rctx, event, payload)
				rctx.Error = chunk.Error
				rctx.ResponseStatus = chunk.Error.StatusCode
				awaitStreamEnd(streamResCh)
				ds.price(rctx, pricing)
				return
			}

			if usage := chunk.Usage; usage != nil {
				if rctx.Usage == nil || usage.OutputTokens >= rctx.Usage.OutputTokens {
					rctx.Usage = usage
				}
			}
			if len(chunk.Choices) > 0 && chunk.Choices[0].FinishReason != nil {
				rctx.FinishReason = *chunk.Choices[0].FinishReason
			}
			if envelope.ID == "" {
				envelope = chunk.ChatResponseEnvelope
			}
			for i := range chunk.Choices {
				if chunk.Choices[i].Index == 0 {
					invocations.AddText(&chunk.Choices[i].Delta)
				}
				if deltas := chunk.Choices[i].Delta.ToolCalls; len(deltas) > 0 {
					invocations.Add(chunk.ID, chunk.Choices[i].Index, deltas)
				}
				if reason := chunk.Choices[i].FinishReason; reason != nil {
					invocations.Finish(chunk.Choices[i].Index, *reason)
				}
			}

			// The usage-only chunk (no choices) is always requested upstream for billing, and read above;
			// OpenAI sends it to a client only when the client set stream_options.include_usage.
			if len(chunk.Choices) == 0 && chunk.Usage != nil && !req.IncludeUsage() {
				continue
			}

			if rctx.StreamChunks == 0 {
				rctx.Mark(reqctx.StageFirstToken)
			}
			rctx.StreamChunks++

			event, payload := desc.FromDiffractStream(chunk)
			if err := writeSSE(rctx, event, payload); err != nil {
				rctx.StreamAborted = true
				rctx.ResponseStatus = statusClientClosed
				ds.logger.Debug("sse write failed", zap.Error(err), zap.Int32("chunks", rctx.StreamChunks))
				awaitStreamEnd(streamResCh)
				ds.price(rctx, pricing)
				return
			}

		}

		if ctx.Err() != nil {
			rctx.StreamAborted = true
			rctx.ResponseStatus = statusClientClosed
			ds.price(rctx, pricing)
			return
		}

		event, payload := desc.StreamDone()
		if err := rctx.WriteSSE(event, payload); err != nil {
			rctx.StreamAborted = true
			rctx.ResponseStatus = statusClientClosed
			ds.price(rctx, pricing)
			return
		}

		rctx.RequestCompleted = true
		ds.price(rctx, pricing)
		return
	} else {
		upstreamRes, err := providerInstance.ChatCompletion(rctx, req, cred)
		if err != nil {
			writeErr(rctx, desc, err)
			return
		}

		rctx.Usage = upstreamRes.Usage
		if len(upstreamRes.Choices) > 0 && upstreamRes.Choices[0].FinishReason != nil {
			rctx.FinishReason = *upstreamRes.Choices[0].FinishReason
		}
		rctx.ToolInvocations = kinds.ToolInvocationsFromChat(upstreamRes)
		ds.price(rctx, pricing)
		rctx.ResponseStatus = http.StatusOK
		writeJSON(rctx, http.StatusOK, desc.FromDiffract(upstreamRes))
		rctx.RequestCompleted = true
	}
}

func awaitStreamEnd(ch <-chan *kinds.DiffractLLMChatCompletionStreamResponse) {
	for range ch {
	}
}
