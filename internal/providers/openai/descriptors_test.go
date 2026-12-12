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

func TestObjectRoutePathParams(t *testing.T) {
	assert.Equal(t, []string{"response_id"}, pathParamNames("/v1/responses/:response_id/input_items"))
	assert.Equal(t, []string{"conversation_id", "item_id"}, pathParamNames("/v1/conversations/:conversation_id/items/:item_id"))
	assert.Nil(t, pathParamNames("/v1/responses"))
}

func TestObjectURL(t *testing.T) {
	got, err := ObjectURL("https://api.example.com/", kinds.ResponsesInputItemsRequest, map[string]string{"response_id": "resp/../x"}, "limit=2")
	assert.NoError(t, err)
	assert.Equal(t, "https://api.example.com/v1/responses/resp%2F..%2Fx/input_items?limit=2", got)

	got, err = ObjectURL("https://api.example.com", kinds.ResponsesRequest, nil, "")
	assert.NoError(t, err)
	assert.Equal(t, "https://api.example.com/v1/responses", got)

	_, err = ObjectURL("https://api.example.com", kinds.ResponsesRetrieveRequest, nil, "")
	assert.Error(t, err, "a parameter with no value is never an empty path segment")
	_, err = ObjectURL("https://api.example.com", kinds.ResponsesRetrieveRequest, map[string]string{"response_id": ""}, "")
	assert.Error(t, err)
}
