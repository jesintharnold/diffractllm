package kinds

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRequestKindFlags(t *testing.T) {
	type flags struct {
		requiresModel, billable bool
		modelType               ModelType
	}
	model := func(mt ModelType) flags { return flags{true, true, mt} }
	stored := flags{false, false, ModelTypeUnknown}

	want := map[RequestKind]flags{
		ChatRequest:                 model(ModelTypeChat),
		CompletionRequest:           model(ModelTypeCompletion),
		ResponsesRequest:            model(ModelTypeResponses),
		ResponsesCompactRequest:     model(ModelTypeResponses),
		ResponsesInputTokensRequest: {true, false, ModelTypeResponses},
		EmbeddingRequest:            model(ModelTypeEmbedding),
		ImageGenRequest:             model(ModelTypeImageGeneration),
		ImageEditRequest:            model(ModelTypeImageEdit),
		SpeechRequest:               model(ModelTypeAudioSpeech),
		TranscriptionRequest:        model(ModelTypeAudioTranscription),
		ModerationRequest:           {true, false, ModelTypeModeration},
		RerankRequest:               model(ModelTypeRerank),
		ModelsRequest:               model(ModelTypeUnknown),
		ModelRetrieveRequest:        model(ModelTypeUnknown),

		ResponsesRetrieveRequest:   stored,
		ResponsesDeleteRequest:     stored,
		ResponsesInputItemsRequest: stored,
		ResponsesCancelRequest:     stored,
		ResponsesStreamGetRequest:  stored,

		ChatStoreListRequest:     stored,
		ChatStoreRetrieveRequest: stored,
		ChatStoreUpdateRequest:   stored,
		ChatStoreDeleteRequest:   stored,
		ChatStoreMessagesRequest: stored,

		ConversationCreateRequest:       stored,
		ConversationRetrieveRequest:     stored,
		ConversationUpdateRequest:       stored,
		ConversationDeleteRequest:       stored,
		ConversationItemsListRequest:    stored,
		ConversationItemCreateRequest:   stored,
		ConversationItemRetrieveRequest: stored,
		ConversationItemDeleteRequest:   stored,
	}

	assert.Len(t, AllRequestKinds, len(want), "every kind is in AllRequestKinds and in this table")
	for _, k := range AllRequestKinds {
		w, ok := want[k]
		if !assert.True(t, ok, "kind %q has no row here: decide its flags", k) {
			continue
		}
		got := flags{k.RequiresModel(), k.IsBillable(), k.ModelType()}
		assert.Equal(t, w, got, "kind %q", k)
	}
}
