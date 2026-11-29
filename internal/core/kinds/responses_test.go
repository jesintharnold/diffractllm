package kinds

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResponsesKindFlags(t *testing.T) {
	for kind, want := range map[RequestKind][2]bool{ // RequiresModel, IsBillable
		ChatRequest:                 {true, true},
		ResponsesRequest:            {true, true},
		ResponsesCompactRequest:     {true, true},
		ResponsesInputTokensRequest: {true, false},
		ResponsesRetrieveRequest:    {false, false},
		ResponsesDeleteRequest:      {false, false},
		ResponsesInputItemsRequest:  {false, false},
	} {
		assert.Equal(t, want, [2]bool{kind.RequiresModel(), kind.IsBillable()}, kind)
	}
	assert.Equal(t, ModelTypeResponses, ResponsesInputTokensRequest.ModelType())
	assert.Equal(t, ModelTypeResponses, ResponsesCompactRequest.ModelType())
	assert.Equal(t, ModelTypeUnknown, ResponsesRetrieveRequest.ModelType())
}

func TestHasStoredState(t *testing.T) {
	id, empty := "resp_1", ""
	for name, tc := range map[string]struct {
		refs ResponsesStateRefs
		raw  string
		want bool
	}{
		"nothing":                  {raw: `{"input":"hi"}`},
		"previous response":        {refs: ResponsesStateRefs{PreviousResponseID: &id}, want: true},
		"empty previous response":  {refs: ResponsesStateRefs{PreviousResponseID: &empty}},
		"conversation":             {refs: ResponsesStateRefs{Conversation: []byte(`"conv_1"`)}, want: true},
		"null conversation":        {refs: ResponsesStateRefs{Conversation: []byte(`null`)}},
		"encrypted reasoning":      {raw: `{"input":[{"type":"reasoning","encrypted_content":"gAAA"}]}`, want: true},
		"encrypted compaction":     {raw: `{"input":[{"type":"compaction","encrypted_content":"gAAA"}]}`, want: true},
		"empty encrypted content":  {raw: `{"input":[{"type":"reasoning","encrypted_content":""}]}`},
		"other item type":          {raw: `{"input":[{"type":"message","encrypted_content":"x"}]}`},
		"key text inside a string": {raw: `{"input":"say \"encrypted_content\""}`},
		"malformed body":           {raw: `{"input":[{"encrypted_content":`},
	} {
		assert.Equal(t, tc.want, tc.refs.HasStoredState([]byte(tc.raw)), name)
	}
}

func TestAddToolUsage(t *testing.T) {
	calls := []ToolInvocation{
		{Type: "web_search"}, {Type: "web_search"},
		{Type: "code_interpreter", ContainerID: "c1"}, {Type: "code_interpreter", ContainerID: "c1"},
		{Type: "code_interpreter", ContainerID: "c2"}, {Type: "code_interpreter"}, {Type: "function"},
	}
	tools := []ResponsesToolRef{{Type: "web_search_preview", SearchContextSize: "high"}, {Type: "image_generation", Model: "gpt-image-1"}}

	u := &Usage{}
	u.AddToolUsage(nil, calls, tools)
	assert.Equal(t, int64(2), u.SearchQueries, "no tool_usage: count the calls")
	assert.Equal(t, "high", u.SearchContextSize)
	assert.Equal(t, int64(2), u.CodeSessions, "distinct containers; a call without one is not a session")
	assert.Nil(t, u.ImageGenTool)

	image := &Usage{InputTokens: 10, OutputTokens: 20, TotalTokens: 30}
	u = &Usage{}
	u.AddToolUsage(&ResponsesToolUsage{WebSearchRequests: 5, ImageGen: image}, calls, tools)
	assert.Equal(t, int64(5), u.SearchQueries, "num_requests wins over the count")
	assert.Equal(t, "gpt-image-1", u.ImageGenModel)
	assert.Same(t, image, u.ImageGenTool)

	u = &Usage{}
	u.AddToolUsage(&ResponsesToolUsage{ImageGen: &Usage{}}, nil, []ResponsesToolRef{{Type: "web_search"}})
	assert.Equal(t, "medium", u.SearchContextSize)
	assert.Nil(t, u.ImageGenTool, "no image tokens, no image cost")

	var none *Usage
	assert.NotPanics(t, func() { none.AddToolUsage(nil, calls, tools) })
}

func TestResponsesToolCallTypeAndExecutor(t *testing.T) {
	for itemType, want := range map[string]string{
		"function_call": "function", "custom_tool_call": "custom", "web_search_call": "web_search",
		"code_interpreter_call": "code_interpreter", "mcp_call": "mcp", "tool_search_call": "tool_search",
	} {
		got, ok := ResponsesToolCallType(itemType)
		assert.True(t, ok, itemType)
		assert.Equal(t, want, got, itemType)
	}
	for _, itemType := range []string{"message", "reasoning", "function_call_output", "mcp_list_tools", "_call", ""} {
		_, ok := ResponsesToolCallType(itemType)
		assert.False(t, ok, itemType)
	}

	assert.Equal(t, ToolExecutorClient, ResponsesToolExecutor("function", "", nil))
	assert.Equal(t, ToolExecutorProvider, ResponsesToolExecutor("web_search", "", nil))
	assert.Equal(t, ToolExecutorClient, ResponsesToolExecutor("tool_search", "client", nil))
	assert.Equal(t, ToolExecutorProvider, ResponsesToolExecutor("tool_search", "server", nil))
	assert.Equal(t, ToolExecutorProvider, ResponsesToolExecutor("shell", "", []byte(`{"type":"container_auto","container_id":"c"}`)))
	assert.Equal(t, ToolExecutorClient, ResponsesToolExecutor("shell", "", []byte(`{"type":"local"}`)))
	assert.Equal(t, ToolExecutorUnknown, ResponsesToolExecutor("shell", "", nil))
	assert.Equal(t, ToolExecutorUnknown, ResponsesToolExecutor("brand_new", "", nil))
}

func TestChatToolInvocationCollector(t *testing.T) {
	name, fn := "get_weather", "function"
	id0, id1 := "call_0", "call_1"
	zero, one := uint16(0), uint16(1)
	var c ChatToolInvocationCollector
	c.Add("chatcmpl-1", 0, []ToolCall{{Index: &zero, ID: &id0, Type: &fn, Function: &ToolFunctionCall{Name: &name}}})
	c.Add("chatcmpl-1", 0, []ToolCall{{Index: &zero, Function: &ToolFunctionCall{Arguments: `{"city"`}}})
	c.Add("chatcmpl-1", 0, []ToolCall{{Index: &one, ID: &id1, Custom: &ToolCustomCall{Name: "grep"}}})
	c.Add("chatcmpl-1", 1, []ToolCall{{Index: &zero, ID: &id0, Function: &ToolFunctionCall{Name: &name}}})

	got := c.Invocations()
	require.Len(t, got, 3, "the argument delta does not add a call; choice 1 is its own call")
	assert.Equal(t, ToolStatusIncomplete, got[0].Status, "a call is incomplete until its choice finishes")

	c.Finish(0, FinishToolCalls)
	c.Finish(1, FinishLength)
	got = c.Invocations()
	assert.Equal(t, ToolInvocation{API: ToolAPIChat, ResponseID: "chatcmpl-1", Type: "function", Executor: ToolExecutorClient,
		Name: "get_weather", CallID: "call_0", Status: ToolStatusCompleted}, got[0])
	assert.Equal(t, "custom", got[1].Type)
	assert.Equal(t, "grep", got[1].Name)
	assert.Equal(t, ToolStatusCompleted, got[1].Status, "Finish sets every call of its choice")
	assert.Equal(t, ToolStatusIncomplete, got[2].Status, "a choice cut by the token limit has partial arguments")

	var none ChatToolInvocationCollector
	assert.Nil(t, none.Invocations())
}

// A non-stream choice cut by the token limit carries partial tool-call arguments.
func TestToolInvocationsFromChatStatusFollowsTheFinishReason(t *testing.T) {
	name, id := "get_weather", "call_0"
	length, tools := FinishLength, FinishToolCalls
	res := &DiffractLLMChatCompletionResponse{ChatResponseEnvelope: ChatResponseEnvelope{ID: "chatcmpl-1"}, Choices: []ChatResponseChoice{
		{FinishReason: &tools, Message: DiffractLLMChatMessage{ToolCalls: []ToolCall{{ID: &id, Function: &ToolFunctionCall{Name: &name}}}}},
		{FinishReason: &length, Message: DiffractLLMChatMessage{ToolCalls: []ToolCall{{ID: &id, Function: &ToolFunctionCall{Name: &name}}}}},
	}}
	got := ToolInvocationsFromChat(res)
	require.Len(t, got, 2)
	assert.Equal(t, ToolStatusCompleted, got[0].Status)
	assert.Equal(t, ToolStatusIncomplete, got[1].Status)
}
