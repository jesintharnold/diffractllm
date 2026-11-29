package kinds

import (
	"encoding/json"
	"math/bits"
)

type Capability uint64

const (
	CapFunctionCalling Capability = 1 << iota
	CapParallelToolCalls
	CapToolChoice
	CapReasoning
	CapVision
	CapImageInput
	CapAudioInput
	CapAudioOutput
	CapPDFInput
	CapVideoInput
	CapPromptCaching
	CapResponseSchema
	CapSystemMessages
	CapStreaming
	CapWebSearch
	CapComputerUse
	CapAssistantPrefill
	CapEmbeddingImageInput
	CapNativeStructuredOutput
	CapToolSearch
	CapCustomTools
	CapToolSchemaDefs
	CapForcedToolChoice
	CapParallelToolUseConfig
	CapCodeExecution
	CapFileSearch
	CapURLContext
	CapLogprobs
	CapSamplingParams
	CapServiceTier
	CapAdaptiveThinking
	CapReasoningWithToolCalls
)

var capabilityMap = map[string]Capability{
	"function_calling":          CapFunctionCalling,     // CapFunctionCalling
	"parallel_tool_calls":       CapParallelToolCalls,   // CapParallelToolCalls
	"tool_choice":               CapToolChoice,          // CapToolChoice
	"reasoning":                 CapReasoning,           // CapReasoning
	"vision":                    CapVision,              // CapVision
	"image_input":               CapImageInput,          // CapImageInput
	"audio_input":               CapAudioInput,          // CapAudioInput
	"audio_output":              CapAudioOutput,         // CapAudioOutput
	"pdf_input":                 CapPDFInput,            // CapPDFInput
	"video_input":               CapVideoInput,          // CapVideoInput
	"prompt_caching":            CapPromptCaching,       // CapPromptCaching
	"response_schema":           CapResponseSchema,      // CapResponseSchema
	"system_messages":           CapSystemMessages,      // CapSystemMessages
	"streaming":                 CapStreaming,           // CapStreaming
	"web_search":                CapWebSearch,           // CapWebSearch
	"computer_use":              CapComputerUse,         // CapComputerUse
	"assistant_prefill":         CapAssistantPrefill,    // CapAssistantPrefill
	"embedding_image_input":     CapEmbeddingImageInput, // CapEmbeddingImageInput
	"native_structured_output":  CapNativeStructuredOutput,
	"tool_search":               CapToolSearch,
	"custom_tools":              CapCustomTools,
	"tool_schema_defs":          CapToolSchemaDefs,
	"forced_tool_choice":        CapForcedToolChoice,
	"parallel_tool_use_config":  CapParallelToolUseConfig,
	"code_execution":            CapCodeExecution,
	"file_search":               CapFileSearch,
	"url_context":               CapURLContext,
	"logprobs":                  CapLogprobs,
	"sampling_params":           CapSamplingParams,
	"service_tier":              CapServiceTier,
	"adaptive_thinking":         CapAdaptiveThinking,
	"reasoning_with_tool_calls": CapReasoningWithToolCalls,
}

var capabilityStrings = [...]string{
	"function_calling",
	"parallel_tool_calls",
	"tool_choice",
	"reasoning",
	"vision",
	"image_input",
	"audio_input",
	"audio_output",
	"pdf_input",
	"video_input",
	"prompt_caching",
	"response_schema",
	"system_messages",
	"streaming",
	"web_search",
	"computer_use",
	"assistant_prefill",
	"embedding_image_input",
	"native_structured_output",
	"tool_search",
	"custom_tools",
	"tool_schema_defs",
	"forced_tool_choice",
	"parallel_tool_use_config",
	"code_execution",
	"file_search",
	"url_context",
	"logprobs",
	"sampling_params",
	"service_tier",
	"adaptive_thinking",
	"reasoning_with_tool_calls",
}

func (c Capability) Has(f Capability) bool                { return c&f != 0 }
func (c Capability) SupportsAll(required Capability) bool { return c&required == required }

func (c Capability) Empty() bool { return c == 0 }

func (c Capability) String() []string {
	out := make([]string, 0, bits.OnesCount64(uint64(c)))
	for i := 0; i < len(capabilityStrings); i++ {
		if c&(Capability(1)<<i) != 0 {
			out = append(out, capabilityStrings[i])
		}
	}
	return out
}

func ParseCapabilityStrings(cap []string) Capability {
	var c Capability
	for _, n := range cap {
		if bit, ok := capabilityMap[n]; ok {
			c |= bit
		}
	}
	return c
}

type ModelType uint8

func (t ModelType) MarshalJSON() ([]byte, error) { return json.Marshal(t.String()) }

const (
	ModelTypeUnknown ModelType = iota
	ModelTypeChat
	ModelTypeCompletion
	ModelTypeResponses
	ModelTypeEmbedding
	ModelTypeImageGeneration
	ModelTypeAudioTranscription
	ModelTypeAudioSpeech
	ModelTypeModeration
	ModelTypeRerank
	ModelTypeSearch
	ModelTypeVideoGeneration
	ModelTypeImageEdit
	ModelTypeRealtime
	ModelTypeOCR
	ModelTypeVectorStore
	ModelType3D
	ModelTypeDecisions
	ModelTypeEvaluation
	ModelTypeGuardrail
	ModelTypeExtraction
)

func (t ModelType) String() string {
	switch t {
	case ModelTypeChat:
		return "chat"
	case ModelTypeCompletion:
		return "completion"
	case ModelTypeResponses:
		return "responses"
	case ModelTypeEmbedding:
		return "embedding"
	case ModelTypeImageGeneration:
		return "image_generation"
	case ModelTypeAudioTranscription:
		return "audio_transcription"
	case ModelTypeAudioSpeech:
		return "audio_speech"
	case ModelTypeModeration:
		return "moderation"
	case ModelTypeRerank:
		return "rerank"
	case ModelTypeSearch:
		return "search"
	case ModelTypeVideoGeneration:
		return "video_generation"
	case ModelTypeImageEdit:
		return "image_edit"
	case ModelTypeRealtime:
		return "realtime"
	case ModelTypeOCR:
		return "ocr"
	case ModelTypeVectorStore:
		return "vector_store"
	case ModelType3D:
		return "3d"
	case ModelTypeDecisions:
		return "decisions"
	case ModelTypeEvaluation:
		return "evaluation"
	case ModelTypeGuardrail:
		return "guardrail"
	case ModelTypeExtraction:
		return "extraction"
	default:
		return "unknown"
	}
}

func ParseModelType(mode string) ModelType {
	switch mode {
	case "chat":
		return ModelTypeChat
	case "completion":
		return ModelTypeCompletion
	case "responses":
		return ModelTypeResponses
	case "embedding":
		return ModelTypeEmbedding
	case "image_generation":
		return ModelTypeImageGeneration
	case "audio_transcription":
		return ModelTypeAudioTranscription
	case "audio_speech":
		return ModelTypeAudioSpeech
	case "moderation":
		return ModelTypeModeration
	case "rerank":
		return ModelTypeRerank
	case "search":
		return ModelTypeSearch
	case "video_generation":
		return ModelTypeVideoGeneration
	case "image_edit":
		return ModelTypeImageEdit
	case "realtime":
		return ModelTypeRealtime
	case "ocr":
		return ModelTypeOCR
	case "vector_store":
		return ModelTypeVectorStore
	case "3d":
		return ModelType3D
	case "decisions":
		return ModelTypeDecisions
	case "evaluation":
		return ModelTypeEvaluation
	case "guardrail":
		return ModelTypeGuardrail
	case "extraction":
		return ModelTypeExtraction
	default:
		return ModelTypeUnknown
	}
}
