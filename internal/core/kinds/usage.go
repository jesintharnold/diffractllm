package kinds

type ServiceTier uint8

const (
	TierStandard ServiceTier = iota
	TierPriority
	TierFlex
	TierBatch
	TierFast
	TierUltrafast
	TierBalanced
)

func (t ServiceTier) String() string {
	switch t {
	case TierPriority:
		return "priority"
	case TierFlex:
		return "flex"
	case TierBatch:
		return "batch"
	case TierFast:
		return "fast"
	case TierUltrafast:
		return "ultrafast"
	case TierBalanced:
		return "balanced"
	default:
		return "standard"
	}
}

func ParseServiceTier(value string) ServiceTier {
	switch value {
	case "priority":
		return TierPriority
	case "flex":
		return TierFlex
	case "batch", "batches":
		return TierBatch
	case "fast":
		return TierFast
	case "ultrafast":
		return TierUltrafast
	case "balanced":
		return TierBalanced
	default:
		return TierStandard
	}
}

type Usage struct {
	Tier              ServiceTier `json:"tier,omitempty"`
	CacheLongTTL      bool        `json:"cache_long_ttl,omitempty"`
	CacheExtendedTTL  bool        `json:"cache_extended_ttl,omitempty"` // 12-hour cache writes
	SearchContextSize string      `json:"search_context_size,omitempty"`
	VideoResolution   string      `json:"video_resolution,omitempty"` // 360p 480p 540p 720p 1080p 4k pro standard
	VideoHasAudio     bool        `json:"video_has_audio,omitempty"`
	VideoFromVideo    bool        `json:"video_from_video,omitempty"`
	ImageQuality      string      `json:"image_quality,omitempty"` // low medium high auto
	ImageSize         string      `json:"image_size,omitempty"`    // 0.5K 1K 2K 4K: a size class some models price by
	ImageSteps        int64       `json:"image_steps,omitempty"`   // diffusion steps, for models priced by steps

	InputTokens         int64 `json:"input_tokens,omitempty"`
	OutputTokens        int64 `json:"output_tokens,omitempty"`
	TotalTokens         int64 `json:"total_tokens,omitempty"`
	ReasoningTokens     int64 `json:"reasoning_tokens,omitempty"`
	CitationTokens      int64 `json:"citation_tokens,omitempty"`
	CachedInputTokens   int64 `json:"cached_input_tokens,omitempty"`
	CacheCreationTokens int64 `json:"cache_creation_tokens,omitempty"`

	AcceptedPredictionTokens int64 `json:"accepted_prediction_tokens,omitempty"`
	RejectedPredictionTokens int64 `json:"rejected_prediction_tokens,omitempty"`

	InputAudioTokens         int64   `json:"input_audio_tokens,omitempty"`
	OutputAudioTokens        int64   `json:"output_audio_tokens,omitempty"`
	CachedAudioTokens        int64   `json:"cached_audio_tokens,omitempty"`
	CacheCreationAudioTokens int64   `json:"cache_creation_audio_tokens,omitempty"`
	InputAudioSeconds        float64 `json:"input_audio_seconds,omitempty"`

	InputTextMessages int64 `json:"input_text_messages,omitempty"`
	InputCharacters   int64 `json:"input_characters,omitempty"`
	OutputCharacters  int64 `json:"output_characters,omitempty"`

	InputImages       int64 `json:"input_images,omitempty"`
	OutputImages      int64 `json:"output_images,omitempty"`
	InputImageTokens  int64 `json:"input_image_tokens,omitempty"`
	OutputImageTokens int64 `json:"output_image_tokens,omitempty"`
	GeneratedPixels   int64 `json:"generated_pixels,omitempty"`
	OutputPixels      int64 `json:"output_pixels,omitempty"`

	InputVideoSeconds  float64 `json:"input_video_seconds,omitempty"`
	OutputVideoSeconds float64 `json:"output_video_seconds,omitempty"`
	OutputVideoTokens  int64   `json:"output_video_tokens,omitempty"`
	OutputVideos       int64   `json:"output_videos,omitempty"`
	InputSeconds       float64 `json:"input_seconds,omitempty"`
	OutputSeconds      float64 `json:"output_seconds,omitempty"`

	Queries         int64 `json:"queries,omitempty"`
	SearchQueries   int64 `json:"search_queries,omitempty"`
	Requests        int64 `json:"requests,omitempty"`
	InputRequests   int64 `json:"input_requests,omitempty"`
	Pages           int64 `json:"pages,omitempty"`
	OCRCredits      int64 `json:"ocr_credits,omitempty"`
	AnnotationPages int64 `json:"annotation_pages,omitempty"`
	CodeSessions    int64 `json:"code_sessions,omitempty"`
	InputDBUs       int64 `json:"input_dbus,omitempty"`
	OutputDBUs      int64 `json:"output_dbus,omitempty"`
	Units           int64 `json:"units,omitempty"`

	ImageGenModel string `json:"image_gen_model,omitempty"`
	ImageGenTool  *Usage `json:"image_gen_tool,omitempty"` // image_generation tool tokens, priced on ImageGenModel
}
