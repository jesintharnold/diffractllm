package kinds

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/bytedance/sonic"

	"diffractllm/internal/core/errs"
)

type Role string

const (
	RoleSystem    Role = "system"
	RoleDeveloper Role = "developer"
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
	RoleTool      Role = "tool"
	RoleFunction  Role = "function"
)

type ChatContentType string

const (
	ContentText       ChatContentType = "text"
	ContentImageURL   ChatContentType = "image_url"
	ContentInputAudio ChatContentType = "input_audio"
	ContentRefusal    ChatContentType = "refusal"
	ContentInputFile  ChatContentType = "file"
)

type FinishReason string

const (
	FinishStop          FinishReason = "stop"
	FinishLength        FinishReason = "length"
	FinishToolCalls     FinishReason = "tool_calls"
	FinishContentFilter FinishReason = "content_filter"
	FinishRefusal       FinishReason = "refusal"
)

type ChatImageURL struct {
	URL    string  `json:"url,omitempty"`
	Detail *string `json:"detail,omitempty"`
}

type ChatInputAudio struct {
	Data   string  `json:"data"`
	Format *string `json:"format,omitempty"`
}

type ChatInputFile struct {
	FileID   *string `json:"file_id,omitempty"`
	FileName *string `json:"filename,omitempty"`
	FileData *string `json:"file_data,omitempty"`
	FileType *string `json:"file_type,omitempty"`
}

type ChatPromptCacheBreakpoint struct {
	Mode *string `json:"mode,omitempty"`
}

type ChatContentPart struct {
	Type                  ChatContentType            `json:"type"`
	Text                  *string                    `json:"text,omitempty"`
	ImageURL              *ChatImageURL              `json:"image_url,omitempty"`
	InputAudio            *ChatInputAudio            `json:"input_audio,omitempty"`
	Refusal               *string                    `json:"refusal,omitempty"`
	File                  *ChatInputFile             `json:"file,omitempty"`
	PromptCacheBreakpoint *ChatPromptCacheBreakpoint `json:"prompt_cache_breakpoint,omitempty"`
}

type ChatContent []ChatContentPart

func (c *ChatContent) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if len(b) == 0 || bytes.Equal(b, []byte("null")) {
		return nil
	}
	if b[0] == '"' {
		var s string
		if err := sonic.Unmarshal(b, &s); err != nil {
			return err
		}
		*c = ChatContent{{Type: ContentText, Text: &s}}
		return nil
	}
	var parts []ChatContentPart
	if err := sonic.Unmarshal(b, &parts); err != nil {
		return err
	}
	*c = parts
	return nil
}

func (c ChatContent) MarshalJSON() ([]byte, error) {
	if len(c) == 1 && c[0].isPlainText() {
		return sonic.Marshal(*c[0].Text)
	}
	type parts ChatContent // drops this method, so no recursion
	return sonic.Marshal(parts(c))
}

func (p ChatContentPart) isPlainText() bool {
	return p.Type == ContentText && p.Text != nil && p.ImageURL == nil && p.InputAudio == nil &&
		p.Refusal == nil && p.File == nil && p.PromptCacheBreakpoint == nil
}

type ChatStop []string

func (s *ChatStop) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if len(b) == 0 || bytes.Equal(b, []byte("null")) {
		return nil
	}
	if b[0] == '"' {
		var one string
		if err := sonic.Unmarshal(b, &one); err != nil {
			return err
		}
		*s = ChatStop{one}
		return nil
	}
	var many []string
	if err := sonic.Unmarshal(b, &many); err != nil {
		return err
	}
	*s = many
	return nil
}

type ToolFunctionCall struct {
	Name      *string `json:"name"`
	Arguments string  `json:"arguments"`
}

type ToolCustomCall struct {
	Input string `json:"input"`
	Name  string `json:"name"`
}

type ToolCall struct {
	Index    *uint16           `json:"index,omitempty"`
	Type     *string           `json:"type,omitempty"`
	ID       *string           `json:"id,omitempty"`
	Function *ToolFunctionCall `json:"function,omitempty"`
	Custom   *ToolCustomCall   `json:"custom,omitempty"`
}

type ChatAssistantAudio struct {
	ID         string `json:"id"`
	ExpiresAt  int64  `json:"expires_at"`
	Data       string `json:"data"`
	Transcript string `json:"transcript"`
}

type ChatAudioParams struct {
	Format string `json:"format"`
	Voice  string `json:"voice"`
}

type DiffractLLMChatMessage struct {
	Name       *string             `json:"name,omitempty"`
	Role       Role                `json:"role"`
	Content    ChatContent         `json:"content,omitempty"`
	Refusal    *string             `json:"refusal,omitempty"`
	ToolCallID *string             `json:"tool_call_id,omitempty"`
	ToolCalls  []ToolCall          `json:"tool_calls,omitempty"`
	Audio      *ChatAssistantAudio `json:"audio,omitempty"`
	Reasoning  *string             `json:"reasoning,omitempty"`
}

type ChatPrediction struct {
	Type    string `json:"type"`
	Content any    `json:"content"`
}

type ChatStreamOptions struct {
	IncludeUsage       *bool `json:"include_usage,omitempty"`
	IncludeObfuscation *bool `json:"include_obfuscation,omitempty"`
}

type ChatPromptCacheOptions struct {
	Mode *string `json:"mode,omitempty"`
	TTL  *string `json:"ttl,omitempty"`
}

type ChatToolUserLocation struct {
	Type     *string `json:"type,omitempty"`
	City     *string `json:"city,omitempty"`
	Country  *string `json:"country,omitempty"`
	Region   *string `json:"region,omitempty"`
	Timezone *string `json:"timezone,omitempty"`
}

type ChatWebSearchOptions struct {
	SearchContextSize *string               `json:"search_context_size,omitempty"`
	UserLocation      *ChatToolUserLocation `json:"user_location,omitempty"`
}

type ChatToolChoiceType string

const (
	ToolChoiceNone         ChatToolChoiceType = "none"
	ToolChoiceAuto         ChatToolChoiceType = "auto"
	ToolChoiceRequired     ChatToolChoiceType = "required"
	ToolChoiceFunction     ChatToolChoiceType = "function"
	ToolChoiceCustom       ChatToolChoiceType = "custom"
	ToolChoiceAllowedTools ChatToolChoiceType = "allowed_tools"
)

type ChatToolChoiceFunction struct {
	Name string `json:"name"`
}

type ChatToolChoiceCustom struct {
	Name string `json:"name"`
}

type ChatToolType string

const (
	ToolTypeFunction ChatToolType = "function"
	ToolTypeCustom   ChatToolType = "custom"
)

type ChatToolChoiceAllowedTool struct {
	Type     ChatToolType            `json:"type"`
	Function *ChatToolChoiceFunction `json:"function,omitempty"`
	Custom   *ChatToolChoiceCustom   `json:"custom,omitempty"`
}

type ChatToolChoiceAllowedTools struct {
	Mode  string                      `json:"mode"`
	Tools []ChatToolChoiceAllowedTool `json:"tools"`
}

type ChatToolChoice struct {
	Type         ChatToolChoiceType          `json:"type"`
	Function     *ChatToolChoiceFunction     `json:"function,omitempty"`
	Custom       *ChatToolChoiceCustom       `json:"custom,omitempty"`
	AllowedTools *ChatToolChoiceAllowedTools `json:"allowed_tools,omitempty"`
}

// UnmarshalJSON accepts both forms OpenAI allows: a mode string ("none", "auto", "required") or the object.
func (t *ChatToolChoice) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if len(b) == 0 || bytes.Equal(b, []byte("null")) {
		return nil
	}
	if b[0] == '"' {
		var mode ChatToolChoiceType
		if err := sonic.Unmarshal(b, &mode); err != nil {
			return err
		}
		if !mode.isMode() {
			return fmt.Errorf("tool_choice %q is not none, auto or required", mode)
		}
		*t = ChatToolChoice{Type: mode}
		return nil
	}
	type object ChatToolChoice // drops this method, so no recursion
	return sonic.Unmarshal(b, (*object)(t))
}

// MarshalJSON writes a bare mode back as the string form: providers reject {"type":"auto"}.
func (t ChatToolChoice) MarshalJSON() ([]byte, error) {
	if t.Type.isMode() && t.Function == nil && t.Custom == nil && t.AllowedTools == nil {
		return sonic.Marshal(string(t.Type))
	}
	type object ChatToolChoice
	return sonic.Marshal(object(t))
}

func (m ChatToolChoiceType) isMode() bool {
	return m == ToolChoiceNone || m == ToolChoiceAuto || m == ToolChoiceRequired
}

type ChatToolFunction struct {
	Name        string          `json:"name"`
	Description *string         `json:"description,omitempty"`
	Parameters  json.RawMessage `json:"parameters,omitempty"`
	Strict      *bool           `json:"strict,omitempty"`
}

type ChatToolCustomGrammar struct {
	Syntax     string `json:"syntax"`
	Definition string `json:"definition"`
}

type ChatToolCustomFormat struct {
	Type    string                 `json:"type"`
	Grammar *ChatToolCustomGrammar `json:"grammar,omitempty"`
}

type ChatToolCustom struct {
	Name        string                `json:"name"`
	Description *string               `json:"description,omitempty"`
	Format      *ChatToolCustomFormat `json:"format,omitempty"`
}

type ChatTool struct {
	Type     ChatToolType      `json:"type"`
	Function *ChatToolFunction `json:"function,omitempty"`
	Custom   *ChatToolCustom   `json:"custom,omitempty"`
}

type Mode struct {
	Mode string `json:"mode"`
}

type ChatModerationPolicy struct {
	Input  *Mode `json:"input,omitempty"`
	Output *Mode `json:"output,omitempty"`
}

type ChatModerationRequest struct {
	Model  string                `json:"model"`
	Policy *ChatModerationPolicy `json:"policy,omitempty"`
}

type ChatModerationResult struct {
}

type DiffractLLMChatParameters struct {
	Store                *bool                   `json:"store,omitempty"`
	ReasoningEffort      *string                 `json:"reasoning_effort,omitempty"`
	Metadata             *map[string]any         `json:"metadata,omitempty"`
	FrequencyPenalty     *float64                `json:"frequency_penalty,omitempty"`
	LogitBias            *map[string]float64     `json:"logit_bias,omitempty"`
	LogProbs             *bool                   `json:"logprobs,omitempty"`
	TopLogprobs          *int                    `json:"top_logprobs,omitempty"`
	MaxCompletionTokens  *int                    `json:"max_completion_tokens,omitempty"`
	Modalities           []string                `json:"modalities,omitempty"`
	Moderation           *ChatModerationRequest  `json:"moderation,omitempty"`
	N                    *int                    `json:"n,omitempty"`
	ParallelToolCalls    *bool                   `json:"parallel_tool_calls,omitempty"`
	PresencePenalty      *float64                `json:"presence_penalty,omitempty"`
	Seed                 *int64                  `json:"seed,omitempty"`
	ServiceTier          *string                 `json:"service_tier,omitempty"`
	Stop                 ChatStop                `json:"stop,omitempty"`
	Stream               *bool                   `json:"stream,omitempty"`
	TopP                 *float64                `json:"top_p,omitempty"`
	User                 *string                 `json:"user,omitempty"`
	Prediction           *ChatPrediction         `json:"prediction,omitempty"`
	Audio                *ChatAudioParams        `json:"audio,omitempty"`
	ResponseFormat       any                     `json:"response_format,omitempty"`
	StreamOptions        *ChatStreamOptions      `json:"stream_options,omitempty"`
	Temperature          *float64                `json:"temperature,omitempty"`
	PromptCacheKey       *string                 `json:"prompt_cache_key,omitempty"`
	PromptCacheOptions   *ChatPromptCacheOptions `json:"prompt_cache_options,omitempty"`
	PromptCacheRetention *string                 `json:"prompt_cache_retention,omitempty"`
	WebSearchOptions     *ChatWebSearchOptions   `json:"web_search_options,omitempty"`
	SafetyIdentifier     *string                 `json:"safety_identifier,omitempty"`
	ToolChoice           *ChatToolChoice         `json:"tool_choice,omitempty"`
	Tools                []ChatTool              `json:"tools,omitempty"`
}

type DiffractLLMChatCompletionRequest struct {
	Model      string                     `json:"model"`
	Messages   []DiffractLLMChatMessage   `json:"messages"`
	Parameters *DiffractLLMChatParameters `json:"parameters,omitempty"`
	Raw        json.RawMessage            `json:"-"`
}

func (r *DiffractLLMChatCompletionRequest) IsStreaming() bool {
	return r.Parameters != nil && r.Parameters.Stream != nil && *r.Parameters.Stream
}

// IncludeUsage reports whether the client asked for a stream's final usage chunk (stream_options.include_usage).
// The gateway always asks the provider for it, for billing; the client gets it only when it asked.
func (r *DiffractLLMChatCompletionRequest) IncludeUsage() bool {
	p := r.Parameters
	return p != nil && p.StreamOptions != nil && p.StreamOptions.IncludeUsage != nil && *p.StreamOptions.IncludeUsage
}

type ChatLogProb struct {
	Token   string  `json:"token"`
	LogProb float64 `json:"logprob"`
	Bytes   []int   `json:"bytes"`
}

type ChatContentLogProb struct {
	Bytes       []int         `json:"bytes"`
	LogProb     float64       `json:"logprob"`
	Token       string        `json:"token"`
	TopLogProbs []ChatLogProb `json:"top_logprobs"`
}

type ChatLogProbs struct {
	Content []ChatContentLogProb `json:"content,omitempty"`
	Refusal []ChatContentLogProb `json:"refusal,omitempty"`
}

type ChatResponseChoice struct {
	Index        int                    `json:"index"`
	Message      DiffractLLMChatMessage `json:"message"`
	FinishReason *FinishReason          `json:"finish_reason,omitempty"`
	LogProbs     *ChatLogProbs          `json:"logprobs,omitempty"`
}

type ChatResponseEnvelope struct {
	ID                string          `json:"id"`
	Object            string          `json:"object"`
	Created           int             `json:"created"`
	Model             string          `json:"model"`
	ServiceTier       *string         `json:"service_tier,omitempty"`
	SystemFingerprint string          `json:"system_fingerprint,omitempty"`
	Metadata          *map[string]any `json:"metadata,omitempty"`
	Moderation        any             `json:"moderation,omitempty"`
	Usage             *Usage          `json:"usage,omitempty"`
	Raw               json.RawMessage `json:"-"`
}

type DiffractLLMChatCompletionResponse struct {
	ChatResponseEnvelope
	Choices []ChatResponseChoice `json:"choices"`
}

type ChatMessageDelta struct {
	Role      *Role               `json:"role,omitempty"`
	Content   *string             `json:"content,omitempty"`
	Refusal   *string             `json:"refusal,omitempty"`
	Reasoning *string             `json:"reasoning,omitempty"`
	ToolCalls []ToolCall          `json:"tool_calls,omitempty"`
	Audio     *ChatAssistantAudio `json:"audio,omitempty"`
}

type ChatStreamChoice struct {
	Index        int              `json:"index"`
	Delta        ChatMessageDelta `json:"delta"`
	FinishReason *FinishReason    `json:"finish_reason,omitempty"`
	LogProbs     *ChatLogProbs    `json:"logprobs,omitempty"`
}

type ChatStreamEventType string

const (
	StreamEventDelta    ChatStreamEventType = "delta"
	StreamEventComplete ChatStreamEventType = "complete"
	StreamEventError    ChatStreamEventType = "error"
)

type DiffractLLMChatCompletionStreamResponse struct {
	ChatResponseEnvelope
	Type        ChatStreamEventType    `json:"-"`
	Choices     []ChatStreamChoice     `json:"choices"`
	Error       *errs.DiffractLLMError `json:"error,omitempty"`
	Obfuscation *string                `json:"obfuscation,omitempty"`
}
