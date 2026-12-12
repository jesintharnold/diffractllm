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
	RerankRequest        RequestKind = "rerank"
	ModelsRequest        RequestKind = "models"
	ModelRetrieveRequest RequestKind = "model_retrieve"

	ResponsesRetrieveRequest    RequestKind = "responses_retrieve"
	ResponsesDeleteRequest      RequestKind = "responses_delete"
	ResponsesInputItemsRequest  RequestKind = "responses_input_items"
	ResponsesInputTokensRequest RequestKind = "responses_input_tokens"
	ResponsesCompactRequest     RequestKind = "responses_compact"
	ResponsesCancelRequest      RequestKind = "responses_cancel"
	ResponsesStreamGetRequest   RequestKind = "responses_stream_get"

	ChatStoreListRequest     RequestKind = "chat_store_list"
	ChatStoreRetrieveRequest RequestKind = "chat_store_retrieve"
	ChatStoreUpdateRequest   RequestKind = "chat_store_update"
	ChatStoreDeleteRequest   RequestKind = "chat_store_delete"
	ChatStoreMessagesRequest RequestKind = "chat_store_messages"

	ConversationCreateRequest       RequestKind = "conversation_create"
	ConversationRetrieveRequest     RequestKind = "conversation_retrieve"
	ConversationUpdateRequest       RequestKind = "conversation_update"
	ConversationDeleteRequest       RequestKind = "conversation_delete"
	ConversationItemsListRequest    RequestKind = "conversation_items_list"
	ConversationItemCreateRequest   RequestKind = "conversation_item_create"
	ConversationItemRetrieveRequest RequestKind = "conversation_item_retrieve"
	ConversationItemDeleteRequest   RequestKind = "conversation_item_delete"
)

// AllRequestKinds lists every kind; the flags test fails for a kind it does not cover.
var AllRequestKinds = []RequestKind{
	ChatRequest, CompletionRequest, ResponsesRequest, EmbeddingRequest, ImageGenRequest, ImageEditRequest,
	SpeechRequest, TranscriptionRequest, ModerationRequest, RerankRequest, ModelsRequest, ModelRetrieveRequest,
	ResponsesRetrieveRequest, ResponsesDeleteRequest, ResponsesInputItemsRequest, ResponsesInputTokensRequest,
	ResponsesCompactRequest, ResponsesCancelRequest, ResponsesStreamGetRequest,
	ChatStoreListRequest, ChatStoreRetrieveRequest, ChatStoreUpdateRequest, ChatStoreDeleteRequest, ChatStoreMessagesRequest,
	ConversationCreateRequest, ConversationRetrieveRequest, ConversationUpdateRequest, ConversationDeleteRequest,
	ConversationItemsListRequest, ConversationItemCreateRequest, ConversationItemRetrieveRequest, ConversationItemDeleteRequest,
}

func (k RequestKind) IsMetadata() bool {
	return k == ModelsRequest || k == ModelRetrieveRequest
}

// IsStoredObject is true for calls on state the provider stores: they run no model and route by the pinned credential.
func (k RequestKind) IsStoredObject() bool {
	switch k {
	case ResponsesRetrieveRequest, ResponsesDeleteRequest, ResponsesInputItemsRequest, ResponsesCancelRequest, ResponsesStreamGetRequest,
		ChatStoreListRequest, ChatStoreRetrieveRequest, ChatStoreUpdateRequest, ChatStoreDeleteRequest, ChatStoreMessagesRequest,
		ConversationCreateRequest, ConversationRetrieveRequest, ConversationUpdateRequest, ConversationDeleteRequest,
		ConversationItemsListRequest, ConversationItemCreateRequest, ConversationItemRetrieveRequest, ConversationItemDeleteRequest:
		return true
	}
	return false
}

func (k RequestKind) RequiresModel() bool {
	return !k.IsStoredObject()
}

func (k RequestKind) IsBillable() bool {
	return !k.IsStoredObject() && k != ResponsesInputTokensRequest && k != ModerationRequest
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
	case RerankRequest:
		return ModelTypeRerank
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
