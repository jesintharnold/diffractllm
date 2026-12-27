package kinds

import (
	"bytes"
	"cmp"
	"slices"
	"strings"

	"github.com/bytedance/sonic"
)

// ToolExecutor says who ran a tool: the client, or the provider (which may bill per call).
type ToolExecutor string

const (
	ToolExecutorClient   ToolExecutor = "client"
	ToolExecutorProvider ToolExecutor = "provider"
	ToolExecutorUnknown  ToolExecutor = "unknown"
)

type ToolAPI string

const (
	ToolAPIChat      ToolAPI = "chat"
	ToolAPIResponses ToolAPI = "responses"
)

// ToolInvocation is one tool call a model made: metadata only. Its input and output are in the stored bodies.
type ToolInvocation struct {
	API         ToolAPI      `json:"api"`
	ResponseID  string       `json:"response_id,omitempty"`
	ItemID      string       `json:"item_id,omitempty"`
	Type        string       `json:"type"`
	Executor    ToolExecutor `json:"executor"`
	Name        string       `json:"name,omitempty"`
	Namespace   string       `json:"namespace,omitempty"`
	ServerLabel string       `json:"server_label,omitempty"`
	CallID      string       `json:"call_id,omitempty"`
	ContainerID string       `json:"container_id,omitempty"`
	Status      string       `json:"status,omitempty"`
	StartUS     int64        `json:"-"` // when a provider tool began in a stream; only to work out DurationUS
	DurationUS  int64        `json:"duration_us,omitempty"`
}

// ResponsesToolCallType maps function_call to function, custom_tool_call to custom, web_search_call to web_search.
// ok is false for items that are not calls (message, reasoning, *_call_output, mcp_list_tools).
func ResponsesToolCallType(itemType string) (string, bool) {
	base, isCall := strings.CutSuffix(itemType, "_call")
	if !isCall || base == "" {
		return "", false
	}
	if base == "custom_tool" {
		return "custom", true
	}
	return base, true
}

func ResponsesToolExecutor(normalized, execution string, environment []byte) ToolExecutor {
	switch normalized {
	case "function", "custom", "computer", "local_shell", "apply_patch":
		return ToolExecutorClient
	case "web_search", "file_search", "code_interpreter", "image_generation", "mcp":
		return ToolExecutorProvider
	case "tool_search":
		switch execution {
		case "client":
			return ToolExecutorClient
		case "server":
			return ToolExecutorProvider
		}
	case "shell":
		var env struct {
			Type        string `json:"type"`
			ContainerID string `json:"container_id"`
		}
		if len(environment) > 0 && sonic.Unmarshal(environment, &env) == nil {
			switch {
			case env.ContainerID != "" || strings.HasPrefix(env.Type, "container"):
				return ToolExecutorProvider
			case env.Type == "local":
				return ToolExecutorClient
			}
		}
	}
	return ToolExecutorUnknown
}

func ToolInvocationFromItem(responseID string, item *ResponsesItem) (ToolInvocation, bool) {
	if item == nil || item.ToolCall == nil {
		return ToolInvocation{}, false
	}
	normalized, ok := ResponsesToolCallType(item.Type)
	if !ok {
		return ToolInvocation{}, false
	}
	call := item.ToolCall
	return ToolInvocation{
		API: ToolAPIResponses, ResponseID: responseID, ItemID: item.ID, Type: normalized,
		Executor: call.Executor, Name: call.Name, Namespace: call.Namespace, ServerLabel: call.ServerLabel,
		CallID: cmp.Or(call.CallID, item.ID), ContainerID: call.ContainerID, Status: item.Status,
	}, true
}

// ToolInvocationsFromItems takes the OUTPUT of a model run only; input items are history.
func ToolInvocationsFromItems(responseID string, items []ResponsesItem) []ToolInvocation {
	var out []ToolInvocation
	for i := range items {
		if inv, ok := ToolInvocationFromItem(responseID, &items[i]); ok {
			out = append(out, inv)
		}
	}
	return out
}

// ---------- chat ----------

const (
	ToolStatusCompleted  = "completed"
	ToolStatusIncomplete = "incomplete" // the choice stopped early (length, content_filter) or never finished
)

// chatToolCallStatus is the status of a chat choice's tool calls, from how the choice finished: a call cut
// by the token limit or a content filter has partial arguments.
func chatToolCallStatus(reason FinishReason) string {
	if reason == FinishLength || reason == FinishContentFilter {
		return ToolStatusIncomplete
	}
	return ToolStatusCompleted
}

func chatToolInvocation(responseID string, call *ToolCall) (ToolInvocation, bool) {
	inv := ToolInvocation{API: ToolAPIChat, ResponseID: responseID, Executor: ToolExecutorClient, Status: ToolStatusCompleted}
	if call.ID != nil {
		inv.CallID = *call.ID
	}
	switch {
	case call.Custom != nil:
		inv.Type, inv.Name = "custom", call.Custom.Name
	case call.Function != nil:
		inv.Type = "function"
		if call.Function.Name != nil {
			inv.Name = *call.Function.Name
		}
	case call.Type != nil:
		inv.Type = *call.Type
	default:
		return ToolInvocation{}, false
	}
	return inv, true
}

func ToolInvocationsFromChat(res *DiffractLLMChatCompletionResponse) []ToolInvocation {
	if res == nil {
		return nil
	}
	var out []ToolInvocation
	for c := range res.Choices {
		calls := res.Choices[c].Message.ToolCalls
		for i := range calls {
			if inv, ok := chatToolInvocation(res.ID, &calls[i]); ok {
				if reason := res.Choices[c].FinishReason; reason != nil {
					inv.Status = chatToolCallStatus(*reason)
				}
				out = append(out, inv)
			}
		}
	}
	return out
}

// ChatToolInvocationCollector builds invocations from stream deltas; the name comes in a call's first delta.
// A call is incomplete until Finish sees its choice end, so a stream that breaks leaves it incomplete.
type ChatToolInvocationCollector struct {
	invocations []ToolInvocation
	choices     []int       // the choice index of each invocation
	index       map[int]int // choice index << 16 | tool call index -> position

	KeepAnswer bool
	text       []byte
	inputs     [][]byte
}

// Finish sets the status of a choice's calls from its finish_reason.
func (c *ChatToolInvocationCollector) Finish(choiceIndex int, reason FinishReason) {
	for i, choice := range c.choices {
		if choice == choiceIndex {
			c.invocations[i].Status = chatToolCallStatus(reason)
		}
	}
}

func (c *ChatToolInvocationCollector) Add(responseID string, choiceIndex int, deltas []ToolCall) {
	for i := range deltas {
		delta := &deltas[i]
		callIndex := i
		if delta.Index != nil {
			callIndex = int(*delta.Index)
		}
		key := choiceIndex<<16 | callIndex
		if pos, seen := c.index[key]; seen {
			if inv := &c.invocations[pos]; inv.Name == "" && delta.Function != nil && delta.Function.Name != nil {
				inv.Name = *delta.Function.Name
			}
			c.addInput(pos, delta)
			continue
		}
		inv, ok := chatToolInvocation(responseID, delta)
		if !ok {
			continue
		}
		if c.index == nil {
			c.index = make(map[int]int)
		}
		inv.Status = ToolStatusIncomplete
		c.index[key] = len(c.invocations)
		c.invocations = append(c.invocations, inv)
		c.choices = append(c.choices, choiceIndex)
		c.inputs = append(c.inputs, nil)
		c.addInput(len(c.inputs)-1, delta)
	}
}

func (c *ChatToolInvocationCollector) addInput(pos int, delta *ToolCall) {
	switch {
	case !c.KeepAnswer:
	case delta.Function != nil:
		c.inputs[pos] = append(c.inputs[pos], delta.Function.Arguments...)
	case delta.Custom != nil:
		c.inputs[pos] = append(c.inputs[pos], delta.Custom.Input...)
	}
}

func (c *ChatToolInvocationCollector) AddText(delta *ChatMessageDelta) {
	for _, s := range [...]*string{delta.Content, delta.Refusal} {
		if c.KeepAnswer && s != nil {
			c.text = append(c.text, *s...)
		}
	}
}

func (c *ChatToolInvocationCollector) Answer(reason FinishReason) ChatResponseChoice {
	msg := DiffractLLMChatMessage{Role: RoleAssistant}
	if len(c.text) > 0 {
		text := string(c.text)
		msg.Content = ChatContent{{Type: ContentText, Text: &text}}
	}
	for i := range c.invocations {
		if c.choices[i] != 0 {
			continue
		}
		inv, input := &c.invocations[i], string(c.inputs[i])
		call := ToolCall{ID: &inv.CallID, Type: &inv.Type}
		if inv.Type == "custom" {
			call.Custom = &ToolCustomCall{Name: inv.Name, Input: input}
		} else {
			call.Function = &ToolFunctionCall{Name: &inv.Name, Arguments: input}
		}
		msg.ToolCalls = append(msg.ToolCalls, call)
	}
	if reason == "" {
		return ChatResponseChoice{Message: msg}
	}
	return ChatResponseChoice{Message: msg, FinishReason: &reason}
}

func (c *ChatToolInvocationCollector) Invocations() []ToolInvocation { return c.invocations }

const maxToolResults = 100

// ToolResultIDs returns the call ids of the tool results after the latest user message, oldest first.
func ToolResultIDs(body []byte) []string {
	if !bytes.Contains(body, []byte(`call_id"`)) {
		return nil
	}
	type item struct {
		Type       string `json:"type"`
		Role       Role   `json:"role"`
		CallID     string `json:"call_id"`
		ToolCallID string `json:"tool_call_id"`
	}
	var chat struct {
		Messages []item `json:"messages"`
	}
	var responses struct {
		Input []item `json:"input"`
	}
	// Input can be a plain string, which holds no results: that error is not one.
	if sonic.Unmarshal(body, &chat) != nil || len(chat.Messages) == 0 {
		_ = sonic.Unmarshal(body, &responses)
	}
	items := append(chat.Messages, responses.Input...)

	var ids []string
walk:
	for i := len(items) - 1; i >= 0 && len(ids) < maxToolResults; i-- {
		it := &items[i]
		switch {
		case it.ToolCallID != "":
			ids = append(ids, it.ToolCallID)
		case it.CallID != "" && strings.HasSuffix(it.Type, "_output"):
			ids = append(ids, it.CallID)
		// A user message can follow the results it comes with; an answer before any result ends an older turn.
		case it.Role == RoleUser && len(ids) > 0, it.Role == RoleAssistant && len(ids) == 0:
			break walk
		}
	}
	slices.Reverse(ids)
	return ids
}
