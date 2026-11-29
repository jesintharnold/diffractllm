package kinds

type RequestKind string

const (
	ChatRequest          RequestKind = "chat"
	CompletionRequest    RequestKind = "completion"
	ResponsesRequest     RequestKind = "responses"
	EmbeddingRequest     RequestKind = "embedding"
	ImageGenRequest      RequestKind = "image_generation"
	ImageEditRequest     RequestKind = "image_edit"
	SpeechRequest        RequestKind = "speech"
	TranscriptionRequest RequestKind = "transcription"
	ModerationRequest    RequestKind = "moderation"
	ModelsRequest        RequestKind = "models"
	ModelRetrieveRequest RequestKind = "model_retrieve"

	ResponsesRetrieveRequest    RequestKind = "responses_retrieve"
	ResponsesDeleteRequest      RequestKind = "responses_delete"
	ResponsesInputItemsRequest  RequestKind = "responses_input_items"
	ResponsesInputTokensRequest RequestKind = "responses_input_tokens"
	ResponsesCompactRequest     RequestKind = "responses_compact"
)

func (k RequestKind) IsMetadata() bool {
	return k == ModelsRequest || k == ModelRetrieveRequest
}

// RequiresModel is false for calls on a stored response: they route by the pinned credential.
func (k RequestKind) RequiresModel() bool {
	switch k {
	case ResponsesRetrieveRequest, ResponsesDeleteRequest, ResponsesInputItemsRequest:
		return false
	}
	return true
}

func (k RequestKind) IsBillable() bool {
	switch k {
	case ResponsesRetrieveRequest, ResponsesDeleteRequest, ResponsesInputItemsRequest, ResponsesInputTokensRequest:
		return false
	}
	return true
}

func (k RequestKind) ModelType() ModelType {
	switch k {
	case ChatRequest:
		return ModelTypeChat
	case CompletionRequest:
		return ModelTypeCompletion
	case ResponsesRequest, ResponsesInputTokensRequest, ResponsesCompactRequest:
		return ModelTypeResponses
	case EmbeddingRequest:
		return ModelTypeEmbedding
	case ImageGenRequest:
		return ModelTypeImageGeneration
	case ImageEditRequest:
		return ModelTypeImageEdit
	case SpeechRequest:
		return ModelTypeAudioSpeech
	case TranscriptionRequest:
		return ModelTypeAudioTranscription
	case ModerationRequest:
		return ModelTypeModeration
	default:
		return ModelTypeUnknown
	}
}

type DiffractLLMContextKey string

const (
	DiffractLLMSDKProvider      DiffractLLMContextKey = "diffract-sdk-provider"
	DiffractLLMProvider         DiffractLLMContextKey = "diffract-provider"
	DiffractLLMResponseProvider DiffractLLMContextKey = "diffract-res-provider"
	DiffractLLMRequestKind      DiffractLLMContextKey = "diffract-req-type"
	DiffractLLMRouteParams      DiffractLLMContextKey = "diffract-route-params"
	DiffractLLMBodyBytes        DiffractLLMContextKey = "diffract-body-bytes"
)
