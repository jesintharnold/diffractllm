package openai

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"

	"diffractllm/internal/core/kinds"
)

func TestOpenAIDescriptorPassesRawThrough(t *testing.T) {
	desc := OpenAIDescriptors[0]
	raw := json.RawMessage(`{"upstream":"bytes"}`)

	res := &kinds.DiffractLLMChatCompletionResponse{}
	res.Raw = raw
	assert.Equal(t, raw, desc.FromDiffract(res))

	chunk := &kinds.DiffractLLMChatCompletionStreamResponse{}
	chunk.Raw = raw
	_, payload := desc.FromDiffractStream(chunk)
	assert.Equal(t, raw, payload)
}

func TestOpenAIDescriptorConvertsWithoutRaw(t *testing.T) {
	desc := OpenAIDescriptors[0]

	_, isRaw := desc.FromDiffract(&kinds.DiffractLLMChatCompletionResponse{}).(json.RawMessage)
	assert.False(t, isRaw)

	_, payload := desc.FromDiffractStream(&kinds.DiffractLLMChatCompletionStreamResponse{})
	_, isRaw = payload.(json.RawMessage)
	assert.False(t, isRaw)
}
