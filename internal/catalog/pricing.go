package catalog

import (
	"reflect"
	"strconv"
	"strings"

	"diffractllm/internal/core/kinds"
)

const (
	BandAbove32K  int64 = 32_000
	BandAbove100K int64 = 100_000
	BandAbove128K int64 = 128_000
	BandAbove200K int64 = 200_000
	BandAbove256K int64 = 256_000
	BandAbove272K int64 = 272_000
	BandAbove512K int64 = 512_000
)

const (
	PixelsAbove1024 int64 = 1024 * 1024
	PixelsAbove2048 int64 = 2048 * 2048
	PixelsAbove4096 int64 = 4096 * 4096
)

func PricingFieldNames() map[string]struct{} {
	pricingType := reflect.TypeFor[Pricing]()
	tags := make(map[string]struct{}, pricingType.NumField())
	for i := 0; i < pricingType.NumField(); i++ {
		tag := pricingType.Field(i).Tag.Get("json")
		if name, _, _ := strings.Cut(tag, ","); name != "" && name != "-" {
			tags[name] = struct{}{}
		}
	}
	return tags
}

type Pricing struct {
	// ---------------- text tokens ----------------
	InputCostPerToken  *float64 `json:"input_cost_per_token,omitempty"`
	OutputCostPerToken *float64 `json:"output_cost_per_token,omitempty"`

	InputCostPerTokenPriority  *float64 `json:"input_cost_per_token_priority,omitempty"`
	OutputCostPerTokenPriority *float64 `json:"output_cost_per_token_priority,omitempty"`
	InputCostPerTokenFlex      *float64 `json:"input_cost_per_token_flex,omitempty"`
	OutputCostPerTokenFlex     *float64 `json:"output_cost_per_token_flex,omitempty"`
	InputCostPerTokenBatches   *float64 `json:"input_cost_per_token_batches,omitempty"`
	OutputCostPerTokenBatches  *float64 `json:"output_cost_per_token_batches,omitempty"`
	InputCostPerTokenFast      *float64 `json:"input_cost_per_token_fast,omitempty"`
	OutputCostPerTokenFast     *float64 `json:"output_cost_per_token_fast,omitempty"`

	InputCostPerTokenAbove128kTokens  *float64 `json:"input_cost_per_token_above_128k_tokens,omitempty"`
	OutputCostPerTokenAbove128kTokens *float64 `json:"output_cost_per_token_above_128k_tokens,omitempty"`
	InputCostPerTokenAbove200kTokens  *float64 `json:"input_cost_per_token_above_200k_tokens,omitempty"`
	OutputCostPerTokenAbove200kTokens *float64 `json:"output_cost_per_token_above_200k_tokens,omitempty"`
	InputCostPerTokenAbove256kTokens  *float64 `json:"input_cost_per_token_above_256k_tokens,omitempty"`
	OutputCostPerTokenAbove256kTokens *float64 `json:"output_cost_per_token_above_256k_tokens,omitempty"`
	InputCostPerTokenAbove272kTokens  *float64 `json:"input_cost_per_token_above_272k_tokens,omitempty"`
	OutputCostPerTokenAbove272kTokens *float64 `json:"output_cost_per_token_above_272k_tokens,omitempty"`
	InputCostPerTokenAbove512kTokens  *float64 `json:"input_cost_per_token_above_512k_tokens,omitempty"`
	OutputCostPerTokenAbove512kTokens *float64 `json:"output_cost_per_token_above_512k_tokens,omitempty"`

	InputCostPerTokenAbove200kTokensPriority  *float64 `json:"input_cost_per_token_above_200k_tokens_priority,omitempty"`
	OutputCostPerTokenAbove200kTokensPriority *float64 `json:"output_cost_per_token_above_200k_tokens_priority,omitempty"`
	InputCostPerTokenAbove272kTokensPriority  *float64 `json:"input_cost_per_token_above_272k_tokens_priority,omitempty"`
	OutputCostPerTokenAbove272kTokensPriority *float64 `json:"output_cost_per_token_above_272k_tokens_priority,omitempty"`
	InputCostPerTokenAbove272kTokensFlex      *float64 `json:"input_cost_per_token_above_272k_tokens_flex,omitempty"`
	OutputCostPerTokenAbove272kTokensFlex     *float64 `json:"output_cost_per_token_above_272k_tokens_flex,omitempty"`
	InputCostPerTokenFlexAbove272kTokens      *float64 `json:"input_cost_per_token_flex_above_272k_tokens,omitempty"`
	OutputCostPerTokenFlexAbove272kTokens     *float64 `json:"output_cost_per_token_flex_above_272k_tokens,omitempty"`
	InputCostPerTokenBatchesAbove272kTokens   *float64 `json:"input_cost_per_token_batches_above_272k_tokens,omitempty"`
	OutputCostPerTokenBatchesAbove272kTokens  *float64 `json:"output_cost_per_token_batches_above_272k_tokens,omitempty"`

	// ---------------- cache read ----------------
	CacheReadInputTokenCost                        *float64 `json:"cache_read_input_token_cost,omitempty"`
	CacheReadInputTokenCostPriority                *float64 `json:"cache_read_input_token_cost_priority,omitempty"`
	CacheReadInputTokenCostFlex                    *float64 `json:"cache_read_input_token_cost_flex,omitempty"`
	CacheReadInputTokenCostBatches                 *float64 `json:"cache_read_input_token_cost_batches,omitempty"`
	CacheReadInputTokenCostFast                    *float64 `json:"cache_read_input_token_cost_fast,omitempty"`
	CacheReadInputTokenCostAbove200kTokens         *float64 `json:"cache_read_input_token_cost_above_200k_tokens,omitempty"`
	CacheReadInputTokenCostAbove272kTokens         *float64 `json:"cache_read_input_token_cost_above_272k_tokens,omitempty"`
	CacheReadInputTokenCostAbove512kTokens         *float64 `json:"cache_read_input_token_cost_above_512k_tokens,omitempty"`
	CacheReadInputTokenCostAbove200kTokensPriority *float64 `json:"cache_read_input_token_cost_above_200k_tokens_priority,omitempty"`
	CacheReadInputTokenCostAbove272kTokensPriority *float64 `json:"cache_read_input_token_cost_above_272k_tokens_priority,omitempty"`
	CacheReadInputTokenCostAbove272kTokensFlex     *float64 `json:"cache_read_input_token_cost_above_272k_tokens_flex,omitempty"`
	CacheReadInputTokenCostFlexAbove272kTokens     *float64 `json:"cache_read_input_token_cost_flex_above_272k_tokens,omitempty"`
	CacheReadInputTokenCostBatchesAbove272kTokens  *float64 `json:"cache_read_input_token_cost_batches_above_272k_tokens,omitempty"`

	// DeepSeek spells a cache read this way.
	InputCostPerTokenCacheHit *float64 `json:"input_cost_per_token_cache_hit,omitempty"`

	// ---------------- cache creation ----------------
	CacheCreationInputTokenCost                        *float64 `json:"cache_creation_input_token_cost,omitempty"`
	CacheCreationInputTokenCostPriority                *float64 `json:"cache_creation_input_token_cost_priority,omitempty"`
	CacheCreationInputTokenCostFlex                    *float64 `json:"cache_creation_input_token_cost_flex,omitempty"`
	CacheCreationInputTokenCostBatches                 *float64 `json:"cache_creation_input_token_cost_batches,omitempty"`
	CacheCreationInputTokenCostFast                    *float64 `json:"cache_creation_input_token_cost_fast,omitempty"`
	CacheCreationInputTokenCostAbove200kTokens         *float64 `json:"cache_creation_input_token_cost_above_200k_tokens,omitempty"`
	CacheCreationInputTokenCostAbove272kTokens         *float64 `json:"cache_creation_input_token_cost_above_272k_tokens,omitempty"`
	CacheCreationInputTokenCostAbove272kTokensFlex     *float64 `json:"cache_creation_input_token_cost_above_272k_tokens_flex,omitempty"`
	CacheCreationInputTokenCostFlexAbove272kTokens     *float64 `json:"cache_creation_input_token_cost_flex_above_272k_tokens,omitempty"`
	CacheCreationInputTokenCostBatchesAbove272kTokens  *float64 `json:"cache_creation_input_token_cost_batches_above_272k_tokens,omitempty"`
	CacheCreationInputTokenCostAbove1hr                *float64 `json:"cache_creation_input_token_cost_above_1hr,omitempty"`
	CacheCreationInputTokenCostAbove1hrAbove200kTokens *float64 `json:"cache_creation_input_token_cost_above_1hr_above_200k_tokens,omitempty"`
	CacheCreationInputTokenCostAbove1hrFast            *float64 `json:"cache_creation_input_token_cost_above_1hr_fast,omitempty"`
	CacheCreationInputTokenCostBatches1h               *float64 `json:"cache_creation_input_token_cost_batches_1h,omitempty"`

	// ---------------- reasoning and citations ----------------
	OutputCostPerReasoningToken *float64 `json:"output_cost_per_reasoning_token,omitempty"`
	CitationCostPerToken        *float64 `json:"citation_cost_per_token,omitempty"`

	// ---------------- audio ----------------
	InputCostPerAudioToken                    *float64 `json:"input_cost_per_audio_token,omitempty"`
	OutputCostPerAudioToken                   *float64 `json:"output_cost_per_audio_token,omitempty"`
	InputCostPerAudioTokenPriority            *float64 `json:"input_cost_per_audio_token_priority,omitempty"`
	CacheReadInputAudioTokenCost              *float64 `json:"cache_read_input_audio_token_cost,omitempty"`
	CacheCreationInputAudioTokenCost          *float64 `json:"cache_creation_input_audio_token_cost,omitempty"`
	InputCostPerAudioPerSecond                *float64 `json:"input_cost_per_audio_per_second,omitempty"`
	InputCostPerAudioPerSecondAbove128kTokens *float64 `json:"input_cost_per_audio_per_second_above_128k_tokens,omitempty"`

	// ---------------- characters ----------------
	InputCostPerCharacter                 *float64 `json:"input_cost_per_character,omitempty"`
	OutputCostPerCharacter                *float64 `json:"output_cost_per_character,omitempty"`
	InputCostPerCharacterAbove128kTokens  *float64 `json:"input_cost_per_character_above_128k_tokens,omitempty"`
	OutputCostPerCharacterAbove128kTokens *float64 `json:"output_cost_per_character_above_128k_tokens,omitempty"`

	// ---------------- images ----------------
	InputCostPerImage                *float64 `json:"input_cost_per_image,omitempty"`
	OutputCostPerImage               *float64 `json:"output_cost_per_image,omitempty"`
	InputCostPerImageAbove128kTokens *float64 `json:"input_cost_per_image_above_128k_tokens,omitempty"`
	InputCostPerImageToken           *float64 `json:"input_cost_per_image_token,omitempty"`
	OutputCostPerImageToken          *float64 `json:"output_cost_per_image_token,omitempty"`

	InputCostPerPixel  *float64 `json:"input_cost_per_pixel,omitempty"`
	OutputCostPerPixel *float64 `json:"output_cost_per_pixel,omitempty"`

	// Quality tiers, selected by the request's quality parameter.
	OutputCostPerImageLowQuality    *float64 `json:"output_cost_per_image_low_quality,omitempty"`
	OutputCostPerImageMediumQuality *float64 `json:"output_cost_per_image_medium_quality,omitempty"`
	OutputCostPerImageHighQuality   *float64 `json:"output_cost_per_image_high_quality,omitempty"`
	OutputCostPerImageAutoQuality   *float64 `json:"output_cost_per_image_auto_quality,omitempty"`

	// Pixel bands, applied strictly above the named square. The feed spells
	// some as a single dimension and some as both; both forms are live.
	OutputCostPerImageAbove1024And1024Pixels *float64 `json:"output_cost_per_image_above_1024_and_1024_pixels,omitempty"`
	OutputCostPerImageAbove2048And2048Pixels *float64 `json:"output_cost_per_image_above_2048_and_2048_pixels,omitempty"`
	OutputCostPerImageAbove4096And4096Pixels *float64 `json:"output_cost_per_image_above_4096_and_4096_pixels,omitempty"`
	OutputCostPerImageAbove2048Pixels        *float64 `json:"output_cost_per_image_above_2048_pixels,omitempty"`
	OutputCostPerImageAbove4096Pixels        *float64 `json:"output_cost_per_image_above_4096_pixels,omitempty"`

	// ---------------- video and time ----------------
	InputCostPerVideoPerSecond                *float64 `json:"input_cost_per_video_per_second,omitempty"`
	InputCostPerVideoPerSecondAbove128kTokens *float64 `json:"input_cost_per_video_per_second_above_128k_tokens,omitempty"`
	OutputCostPerVideoPerSecond               *float64 `json:"output_cost_per_video_per_second,omitempty"`
	OutputCostPerVideoToken                   *float64 `json:"output_cost_per_video_token,omitempty"`
	OutputCostPerVideo                        *float64 `json:"output_cost_per_video,omitempty"`
	InputCostPerSecond                        *float64 `json:"input_cost_per_second,omitempty"`
	OutputCostPerSecond                       *float64 `json:"output_cost_per_second,omitempty"`

	// Input video billed by clip length band.
	InputCostPerVideoPerSecondAbove8sInterval  *float64 `json:"input_cost_per_video_per_second_above_8s_interval,omitempty"`
	InputCostPerVideoPerSecondAbove15sInterval *float64 `json:"input_cost_per_video_per_second_above_15s_interval,omitempty"`

	// Output video per second by resolution. _audio and _video_in are
	// surcharged variants of the same resolution, not separate resolutions.
	OutputCostPerVideoPerSecond360p          *float64 `json:"output_cost_per_video_per_second_360p,omitempty"`
	OutputCostPerVideoPerSecond360pAudio     *float64 `json:"output_cost_per_video_per_second_360p_audio,omitempty"`
	OutputCostPerVideoPerSecond480p          *float64 `json:"output_cost_per_video_per_second_480p,omitempty"`
	OutputCostPerVideoPerSecond480pVideoIn   *float64 `json:"output_cost_per_video_per_second_480p_video_in,omitempty"`
	OutputCostPerVideoPerSecond540p          *float64 `json:"output_cost_per_video_per_second_540p,omitempty"`
	OutputCostPerVideoPerSecond540pAudio     *float64 `json:"output_cost_per_video_per_second_540p_audio,omitempty"`
	OutputCostPerVideoPerSecond720p          *float64 `json:"output_cost_per_video_per_second_720p,omitempty"`
	OutputCostPerVideoPerSecond720pAudio     *float64 `json:"output_cost_per_video_per_second_720p_audio,omitempty"`
	OutputCostPerVideoPerSecond720pVideoIn   *float64 `json:"output_cost_per_video_per_second_720p_video_in,omitempty"`
	OutputCostPerVideoPerSecond1080p         *float64 `json:"output_cost_per_video_per_second_1080p,omitempty"`
	OutputCostPerVideoPerSecond1080pAudio    *float64 `json:"output_cost_per_video_per_second_1080p_audio,omitempty"`
	OutputCostPerVideoPerSecond1080pVideoIn  *float64 `json:"output_cost_per_video_per_second_1080p_video_in,omitempty"`
	OutputCostPerVideoPerSecond4k            *float64 `json:"output_cost_per_video_per_second_4k,omitempty"`
	OutputCostPerVideoPerSecond4kAudio       *float64 `json:"output_cost_per_video_per_second_4k_audio,omitempty"`
	OutputCostPerVideoPerSecond4kVideoIn     *float64 `json:"output_cost_per_video_per_second_4k_video_in,omitempty"`
	OutputCostPerVideoPerSecondPro           *float64 `json:"output_cost_per_video_per_second_pro,omitempty"`
	OutputCostPerVideoPerSecondProAudio      *float64 `json:"output_cost_per_video_per_second_pro_audio,omitempty"`
	OutputCostPerVideoPerSecondStandard      *float64 `json:"output_cost_per_video_per_second_standard,omitempty"`
	OutputCostPerVideoPerSecondStandardAudio *float64 `json:"output_cost_per_video_per_second_standard_audio,omitempty"`
	OutputCostPerSecond1080p                 *float64 `json:"output_cost_per_second_1080p,omitempty"`

	// Flat per-video prices for a fixed resolution and duration.
	OutputCostPerVideo768p6s  *float64 `json:"output_cost_per_video_768p_6s,omitempty"`
	OutputCostPerVideo768p10s *float64 `json:"output_cost_per_video_768p_10s,omitempty"`
	OutputCostPerVideo1080p6s *float64 `json:"output_cost_per_video_1080p_6s,omitempty"`

	// ---------------- per-unit ----------------
	InputCostPerQuery               *float64 `json:"input_cost_per_query,omitempty"`
	SearchContextCostPerQueryLow    *float64 `json:"search_context_cost_per_query_low,omitempty"`
	SearchContextCostPerQueryMedium *float64 `json:"search_context_cost_per_query_medium,omitempty"`
	SearchContextCostPerQueryHigh   *float64 `json:"search_context_cost_per_query_high,omitempty"`
	CostPerRequest                  *float64 `json:"cost_per_request,omitempty"`
	InputCostPerRequest             *float64 `json:"input_cost_per_request,omitempty"`
	OCRCostPerPage                  *float64 `json:"ocr_cost_per_page,omitempty"`
	OCRCostPerCredit                *float64 `json:"ocr_cost_per_credit,omitempty"`
	AnnotationCostPerPage           *float64 `json:"annotation_cost_per_page,omitempty"`
	CodeInterpreterCostPerSession   *float64 `json:"code_interpreter_cost_per_session,omitempty"`
	InputDBUCostPerToken            *float64 `json:"input_dbu_cost_per_token,omitempty"`
	OutputDBUCostPerToken           *float64 `json:"output_dbu_cost_per_token,omitempty"`
	OutputCostPerUnit               *float64 `json:"output_cost_per_unit,omitempty"`

	// ---------------- extra tiers (ultrafast, balanced) ----------------
	InputCostPerTokenUltrafast                          *float64 `json:"input_cost_per_token_ultrafast,omitempty"`
	OutputCostPerTokenUltrafast                         *float64 `json:"output_cost_per_token_ultrafast,omitempty"`
	CacheReadInputTokenCostUltrafast                    *float64 `json:"cache_read_input_token_cost_ultrafast,omitempty"`
	CacheCreationInputTokenCostUltrafast                *float64 `json:"cache_creation_input_token_cost_ultrafast,omitempty"`
	InputCostPerTokenAbove272kTokensUltrafast           *float64 `json:"input_cost_per_token_above_272k_tokens_ultrafast,omitempty"`
	OutputCostPerTokenAbove272kTokensUltrafast          *float64 `json:"output_cost_per_token_above_272k_tokens_ultrafast,omitempty"`
	CacheReadInputTokenCostAbove272kTokensUltrafast     *float64 `json:"cache_read_input_token_cost_above_272k_tokens_ultrafast,omitempty"`
	CacheCreationInputTokenCostAbove272kTokensUltrafast *float64 `json:"cache_creation_input_token_cost_above_272k_tokens_ultrafast,omitempty"`
	InputCostPerTokenUltrafastAbove272kTokens           *float64 `json:"input_cost_per_token_ultrafast_above_272k_tokens,omitempty"`
	OutputCostPerTokenUltrafastAbove272kTokens          *float64 `json:"output_cost_per_token_ultrafast_above_272k_tokens,omitempty"`
	CacheReadInputTokenCostUltrafastAbove272kTokens     *float64 `json:"cache_read_input_token_cost_ultrafast_above_272k_tokens,omitempty"`
	CacheCreationInputTokenCostUltrafastAbove272kTokens *float64 `json:"cache_creation_input_token_cost_ultrafast_above_272k_tokens,omitempty"`
	InputCostPerTokenBalanced                           *float64 `json:"input_cost_per_token_balanced,omitempty"`
	OutputCostPerTokenBalanced                          *float64 `json:"output_cost_per_token_balanced,omitempty"`
	CacheReadInputTokenCostBalanced                     *float64 `json:"cache_read_input_token_cost_balanced,omitempty"`

	// ---------------- tier x band (the feed spells some of these two ways) ----------------
	InputCostPerTokenFastAbove272kTokens               *float64 `json:"input_cost_per_token_fast_above_272k_tokens,omitempty"`
	OutputCostPerTokenFastAbove272kTokens              *float64 `json:"output_cost_per_token_fast_above_272k_tokens,omitempty"`
	CacheReadInputTokenCostFastAbove272kTokens         *float64 `json:"cache_read_input_token_cost_fast_above_272k_tokens,omitempty"`
	CacheCreationInputTokenCostFastAbove272kTokens     *float64 `json:"cache_creation_input_token_cost_fast_above_272k_tokens,omitempty"`
	InputCostPerTokenAbove272kTokensFast               *float64 `json:"input_cost_per_token_above_272k_tokens_fast,omitempty"`
	OutputCostPerTokenAbove272kTokensFast              *float64 `json:"output_cost_per_token_above_272k_tokens_fast,omitempty"`
	CacheReadInputTokenCostAbove272kTokensFast         *float64 `json:"cache_read_input_token_cost_above_272k_tokens_fast,omitempty"`
	CacheCreationInputTokenCostAbove272kTokensFast     *float64 `json:"cache_creation_input_token_cost_above_272k_tokens_fast,omitempty"`
	InputCostPerTokenPriorityAbove272kTokens           *float64 `json:"input_cost_per_token_priority_above_272k_tokens,omitempty"`
	OutputCostPerTokenPriorityAbove272kTokens          *float64 `json:"output_cost_per_token_priority_above_272k_tokens,omitempty"`
	CacheReadInputTokenCostPriorityAbove272kTokens     *float64 `json:"cache_read_input_token_cost_priority_above_272k_tokens,omitempty"`
	CacheCreationInputTokenCostPriorityAbove272kTokens *float64 `json:"cache_creation_input_token_cost_priority_above_272k_tokens,omitempty"`
	CacheCreationInputTokenCostAbove272kTokensPriority *float64 `json:"cache_creation_input_token_cost_above_272k_tokens_priority,omitempty"`
	InputCostPerTokenAbove272kTokensBatches            *float64 `json:"input_cost_per_token_above_272k_tokens_batches,omitempty"`
	OutputCostPerTokenAbove272kTokensBatches           *float64 `json:"output_cost_per_token_above_272k_tokens_batches,omitempty"`
	CacheReadInputTokenCostAbove272kTokensBatches      *float64 `json:"cache_read_input_token_cost_above_272k_tokens_batches,omitempty"`
	CacheCreationInputTokenCostAbove272kTokensBatches  *float64 `json:"cache_creation_input_token_cost_above_272k_tokens_batches,omitempty"`
	InputCostPerTokenAbove200kTokensBatches            *float64 `json:"input_cost_per_token_above_200k_tokens_batches,omitempty"`
	OutputCostPerTokenAbove200kTokensBatches           *float64 `json:"output_cost_per_token_above_200k_tokens_batches,omitempty"`
	CacheReadInputTokenCostAbove200kTokensBatches      *float64 `json:"cache_read_input_token_cost_above_200k_tokens_batches,omitempty"`
	InputCostPerTokenAbove100kTokensBatches            *float64 `json:"input_cost_per_token_above_100k_tokens_batches,omitempty"`
	OutputCostPerTokenAbove100kTokensBatches           *float64 `json:"output_cost_per_token_above_100k_tokens_batches,omitempty"`
	CacheReadInputTokenCostAbove100kTokensBatches      *float64 `json:"cache_read_input_token_cost_above_100k_tokens_batches,omitempty"`
	CacheCreationInputTokenCostAbove100kTokensBatches  *float64 `json:"cache_creation_input_token_cost_above_100k_tokens_batches,omitempty"`
	InputCostPerTokenBatchesAbove100kTokens            *float64 `json:"input_cost_per_token_batches_above_100k_tokens,omitempty"`
	OutputCostPerTokenBatchesAbove100kTokens           *float64 `json:"output_cost_per_token_batches_above_100k_tokens,omitempty"`
	InputCostPerTokenAbove200kTokensFlex               *float64 `json:"input_cost_per_token_above_200k_tokens_flex,omitempty"`
	OutputCostPerTokenAbove200kTokensFlex              *float64 `json:"output_cost_per_token_above_200k_tokens_flex,omitempty"`
	CacheReadInputTokenCostAbove200kTokensFlex         *float64 `json:"cache_read_input_token_cost_above_200k_tokens_flex,omitempty"`

	// ---------------- more token bands ----------------
	InputCostPerTokenAbove100kTokens                   *float64 `json:"input_cost_per_token_above_100k_tokens,omitempty"`
	OutputCostPerTokenAbove100kTokens                  *float64 `json:"output_cost_per_token_above_100k_tokens,omitempty"`
	CacheReadInputTokenCostAbove100kTokens             *float64 `json:"cache_read_input_token_cost_above_100k_tokens,omitempty"`
	CacheCreationInputTokenCostAbove100kTokens         *float64 `json:"cache_creation_input_token_cost_above_100k_tokens,omitempty"`
	CacheCreationInputTokenCostAbove1hrAbove100kTokens *float64 `json:"cache_creation_input_token_cost_above_1hr_above_100k_tokens,omitempty"`
	InputCostPerTokenAbove32kTokens                    *float64 `json:"input_cost_per_token_above_32k_tokens,omitempty"`
	OutputCostPerTokenAbove32kTokens                   *float64 `json:"output_cost_per_token_above_32k_tokens,omitempty"`
	CacheReadInputTokenCostAbove32kTokens              *float64 `json:"cache_read_input_token_cost_above_32k_tokens,omitempty"`
	CacheReadInputTokenCostAbove128kTokens             *float64 `json:"cache_read_input_token_cost_above_128k_tokens,omitempty"`
	CacheReadInputTokenCostAbove256kTokens             *float64 `json:"cache_read_input_token_cost_above_256k_tokens,omitempty"`

	// ---------------- 12-hour cache writes ----------------
	CacheCreationInputTokenCostAbove12hr                         *float64 `json:"cache_creation_input_token_cost_above_12hr,omitempty"`
	CacheCreationInputTokenCostAbove12hrAbove272kTokens          *float64 `json:"cache_creation_input_token_cost_above_12hr_above_272k_tokens,omitempty"`
	CacheCreationInputTokenCostAbove12hrPriority                 *float64 `json:"cache_creation_input_token_cost_above_12hr_priority,omitempty"`
	CacheCreationInputTokenCostAbove12hrAbove272kTokensPriority  *float64 `json:"cache_creation_input_token_cost_above_12hr_above_272k_tokens_priority,omitempty"`
	CacheCreationInputTokenCostAbove12hrFlex                     *float64 `json:"cache_creation_input_token_cost_above_12hr_flex,omitempty"`
	CacheCreationInputTokenCostAbove12hrAbove272kTokensFlex      *float64 `json:"cache_creation_input_token_cost_above_12hr_above_272k_tokens_flex,omitempty"`
	CacheCreationInputTokenCostAbove12hrBatches                  *float64 `json:"cache_creation_input_token_cost_above_12hr_batches,omitempty"`
	CacheCreationInputTokenCostAbove12hrAbove272kTokensBatches   *float64 `json:"cache_creation_input_token_cost_above_12hr_above_272k_tokens_batches,omitempty"`
	CacheCreationInputTokenCostAbove12hrUltrafast                *float64 `json:"cache_creation_input_token_cost_above_12hr_ultrafast,omitempty"`
	CacheCreationInputTokenCostAbove12hrAbove272kTokensUltrafast *float64 `json:"cache_creation_input_token_cost_above_12hr_above_272k_tokens_ultrafast,omitempty"`
	CacheCreationInputTokenCostAbove12hrFast                     *float64 `json:"cache_creation_input_token_cost_above_12hr_fast,omitempty"`

	// ---------------- decisions (a chat row served on a decisions endpoint) ----------------
	InputCostPerTokenDecisions                          *float64 `json:"input_cost_per_token_decisions,omitempty"`
	OutputCostPerTokenDecisions                         *float64 `json:"output_cost_per_token_decisions,omitempty"`
	CacheReadInputTokenCostDecisions                    *float64 `json:"cache_read_input_token_cost_decisions,omitempty"`
	CacheCreationInputTokenCostDecisions                *float64 `json:"cache_creation_input_token_cost_decisions,omitempty"`
	InputCostPerTokenAbove272kTokensDecisions           *float64 `json:"input_cost_per_token_above_272k_tokens_decisions,omitempty"`
	OutputCostPerTokenAbove272kTokensDecisions          *float64 `json:"output_cost_per_token_above_272k_tokens_decisions,omitempty"`
	CacheReadInputTokenCostAbove272kTokensDecisions     *float64 `json:"cache_read_input_token_cost_above_272k_tokens_decisions,omitempty"`
	CacheCreationInputTokenCostAbove272kTokensDecisions *float64 `json:"cache_creation_input_token_cost_above_272k_tokens_decisions,omitempty"`

	// ---------------- audio, image and video tokens by tier ----------------
	InputCostPerAudioTokenBatches                 *float64 `json:"input_cost_per_audio_token_batches,omitempty"`
	InputCostPerAudioTokenFlex                    *float64 `json:"input_cost_per_audio_token_flex,omitempty"`
	InputCostPerAudioTokenAbove200kTokens         *float64 `json:"input_cost_per_audio_token_above_200k_tokens,omitempty"`
	InputCostPerAudioTokenAbove200kTokensPriority *float64 `json:"input_cost_per_audio_token_above_200k_tokens_priority,omitempty"`
	InputCostPerAudioTokenAbove200kTokensFlex     *float64 `json:"input_cost_per_audio_token_above_200k_tokens_flex,omitempty"`
	InputCostPerAudioTokenAbove200kTokensBatches  *float64 `json:"input_cost_per_audio_token_above_200k_tokens_batches,omitempty"`
	CacheReadInputAudioTokenCostPriority          *float64 `json:"cache_read_input_audio_token_cost_priority,omitempty"`
	CacheReadInputAudioTokenCostFlex              *float64 `json:"cache_read_input_audio_token_cost_flex,omitempty"`
	CacheReadInputAudioTokenCostBatches           *float64 `json:"cache_read_input_audio_token_cost_batches,omitempty"`
	InputCostPerImageTokenBatches                 *float64 `json:"input_cost_per_image_token_batches,omitempty"`
	OutputCostPerImageTokenBatches                *float64 `json:"output_cost_per_image_token_batches,omitempty"`
	OutputCostPerImageTokenPriority               *float64 `json:"output_cost_per_image_token_priority,omitempty"`
	OutputCostPerImageTokenFlex                   *float64 `json:"output_cost_per_image_token_flex,omitempty"`
	CacheReadInputImageTokenCost                  *float64 `json:"cache_read_input_image_token_cost,omitempty"`
	CacheReadInputImageTokenCostBatches           *float64 `json:"cache_read_input_image_token_cost_batches,omitempty"`
	InputCostPerVideoToken                        *float64 `json:"input_cost_per_video_token,omitempty"`
	InputCostPerVideoTokenBatches                 *float64 `json:"input_cost_per_video_token_batches,omitempty"`

	// ---------------- video and image sizes ----------------
	OutputCostPerSecond480p          *float64 `json:"output_cost_per_second_480p,omitempty"`
	OutputCostPerSecond720p          *float64 `json:"output_cost_per_second_720p,omitempty"`
	OutputCostPerSecond768p          *float64 `json:"output_cost_per_second_768p,omitempty"`
	OutputCostPerSecond2k            *float64 `json:"output_cost_per_second_2k,omitempty"`
	OutputCostPerSecond4k            *float64 `json:"output_cost_per_second_4k,omitempty"`
	OutputCostPerVideoPerSecond1024p *float64 `json:"output_cost_per_video_per_second_1024p,omitempty"`
	OutputCostPerImageHalfK          *float64 `json:"output_cost_per_image_0.5K,omitempty"`
	OutputCostPerImage1K             *float64 `json:"output_cost_per_image_1K,omitempty"`
	OutputCostPerImage2K             *float64 `json:"output_cost_per_image_2K,omitempty"`
	OutputCostPerImage4K             *float64 `json:"output_cost_per_image_4K,omitempty"`
	OutputCostPerImage512            *float64 `json:"output_cost_per_image_512,omitempty"`
	OutputCostPerImage1024           *float64 `json:"output_cost_per_image_1024,omitempty"`
	OutputCostPerImage1536           *float64 `json:"output_cost_per_image_1536,omitempty"`

	// ---------------- more per-unit prices ----------------
	WebSearchCostPerRequest         *float64 `json:"web_search_cost_per_request,omitempty"`
	GoogleMapsGroundingCostPerQuery *float64 `json:"google_maps_grounding_cost_per_query,omitempty"`
	CostPerSecond                   *float64 `json:"cost_per_second,omitempty"`
	InputCostPerTextMessage         *float64 `json:"input_cost_per_text_message,omitempty"`
	OutputCostPerBillableUnit       *float64 `json:"output_cost_per_billable_unit,omitempty"`
	OCRCostPerPageBatches           *float64 `json:"ocr_cost_per_page_batches,omitempty"`
	AnnotationCostPerPageBatches    *float64 `json:"annotation_cost_per_page_batches,omitempty"`
	CacheReadInputTokenDBUCost      *float64 `json:"cache_read_input_token_dbu_cost,omitempty"`
	CacheCreationInputTokenDBUCost  *float64 `json:"cache_creation_input_token_dbu_cost,omitempty"`
	ExplicitCacheReadInputTokenCost *float64 `json:"explicit_cache_read_input_token_cost,omitempty"`

	// ---------------- multipliers (captured; applied once a request carries the context) ----------------
	FedRAMPUpliftMultiplier              *float64 `json:"fedramp_uplift_multiplier,omitempty"`
	RegionalEndpointUpliftMultiplier     *float64 `json:"regional_endpoint_uplift_multiplier,omitempty"`
	RegionalProcessingUpliftMultiplierEU *float64 `json:"regional_processing_uplift_multiplier_eu,omitempty"`
	RegionalProcessingUpliftMultiplierUS *float64 `json:"regional_processing_uplift_multiplier_us,omitempty"`
	InferenceGeoUSMultiplier             *float64 `json:"inference_geo_us_multiplier,omitempty"`
	OffPeakCostMultiplier                *float64 `json:"off_peak_cost_multiplier,omitempty"`

	// ---------------- structured prices ----------------
	TieredPricing          PriceTiers      `json:"tiered_pricing,omitempty"`
	ServiceTiers           StringList      `json:"service_tiers,omitempty"`
	SearchFreeRequests     *FreeRequests   `json:"search_free_requests,omitempty"`
	OutputCostPerVideoClip VideoClipPrices `json:"output_cost_per_video_clip,omitempty"`
	OffPeakPricing         *OffPeakPricing `json:"off_peak_pricing,omitempty"`
	GuardrailCostPerUnit   UnitCosts       `json:"guardrail_cost_per_unit,omitempty"`
	WebSearchBillingUnit   string          `json:"web_search_billing_unit,omitempty"`

	// ImagePriceGrid is built by the feed parser from the output_cost_per_image_above_<w>_and_<h>_pixels[_<q>_quality|_<n>_steps]
	// and output_cost_per_image_above_<n>_megapixels keys; it is not a feed key itself.
	ImagePriceGrid []ImagePrice `json:"image_price_grid,omitempty"`

	// ImageGenTool is set per request, never in the catalog: the image model row for the image_generation tool.
	ImageGenTool *Pricing `json:"image_gen_tool,omitempty"`
}

func rate(candidates ...*float64) float64 {
	for _, candidate := range candidates {
		if candidate != nil {
			return *candidate
		}
	}
	return 0
}

// The rate functions below try the most specific price first (tier and band), then the band, then the
// tier, then tiered_pricing, then the flat rate. A price the feed does not send is nil and is skipped,
// so a row keeps the rate it had before any newer field existed.
func (p *Pricing) inputRate(totalTokens int64, tier kinds.ServiceTier) float64 {
	switch tier {
	case kinds.TierFast:
		if totalTokens > BandAbove272K {
			if v := rate(p.InputCostPerTokenFastAbove272kTokens, p.InputCostPerTokenAbove272kTokensFast); v != 0 {
				return v
			}
		}
		if p.InputCostPerTokenFast != nil {
			return *p.InputCostPerTokenFast
		}
	case kinds.TierUltrafast:
		if totalTokens > BandAbove272K {
			if v := rate(p.InputCostPerTokenAbove272kTokensUltrafast, p.InputCostPerTokenUltrafastAbove272kTokens); v != 0 {
				return v
			}
		}
		if p.InputCostPerTokenUltrafast != nil {
			return *p.InputCostPerTokenUltrafast
		}
	case kinds.TierBalanced:
		if p.InputCostPerTokenBalanced != nil {
			return *p.InputCostPerTokenBalanced
		}
	case kinds.TierFlex:
		if totalTokens > BandAbove272K {
			if v := rate(p.InputCostPerTokenAbove272kTokensFlex, p.InputCostPerTokenFlexAbove272kTokens); v != 0 {
				return v
			}
		}
		if totalTokens > BandAbove200K && p.InputCostPerTokenAbove200kTokensFlex != nil {
			return *p.InputCostPerTokenAbove200kTokensFlex
		}
		if p.InputCostPerTokenFlex != nil {
			return *p.InputCostPerTokenFlex
		}
	case kinds.TierBatch:
		if totalTokens > BandAbove272K {
			if v := rate(p.InputCostPerTokenBatchesAbove272kTokens, p.InputCostPerTokenAbove272kTokensBatches); v != 0 {
				return v
			}
		}
		if totalTokens > BandAbove200K && p.InputCostPerTokenAbove200kTokensBatches != nil {
			return *p.InputCostPerTokenAbove200kTokensBatches
		}
		if totalTokens > BandAbove100K {
			if v := rate(p.InputCostPerTokenAbove100kTokensBatches, p.InputCostPerTokenBatchesAbove100kTokens); v != 0 {
				return v
			}
		}
		if p.InputCostPerTokenBatches != nil {
			return *p.InputCostPerTokenBatches
		}
	}
	if totalTokens > BandAbove512K && p.InputCostPerTokenAbove512kTokens != nil {
		return *p.InputCostPerTokenAbove512kTokens
	}
	if totalTokens > BandAbove272K {
		if tier == kinds.TierPriority {
			if v := rate(p.InputCostPerTokenAbove272kTokensPriority, p.InputCostPerTokenPriorityAbove272kTokens); v != 0 {
				return v
			}
		}
		if p.InputCostPerTokenAbove272kTokens != nil {
			return *p.InputCostPerTokenAbove272kTokens
		}
	}
	if totalTokens > BandAbove256K && p.InputCostPerTokenAbove256kTokens != nil {
		return *p.InputCostPerTokenAbove256kTokens
	}
	if totalTokens > BandAbove200K {
		if tier == kinds.TierPriority && p.InputCostPerTokenAbove200kTokensPriority != nil {
			return *p.InputCostPerTokenAbove200kTokensPriority
		}
		if p.InputCostPerTokenAbove200kTokens != nil {
			return *p.InputCostPerTokenAbove200kTokens
		}
	}
	if totalTokens > BandAbove128K && p.InputCostPerTokenAbove128kTokens != nil {
		return *p.InputCostPerTokenAbove128kTokens
	}
	if totalTokens > BandAbove100K && p.InputCostPerTokenAbove100kTokens != nil {
		return *p.InputCostPerTokenAbove100kTokens
	}
	if totalTokens > BandAbove32K && p.InputCostPerTokenAbove32kTokens != nil {
		return *p.InputCostPerTokenAbove32kTokens
	}
	if tier == kinds.TierPriority && p.InputCostPerTokenPriority != nil {
		return *p.InputCostPerTokenPriority
	}
	if t := p.TieredPricing.tierFor(totalTokens); t != nil && t.InputCostPerToken != nil {
		return *t.InputCostPerToken
	}
	return rate(p.InputCostPerToken)
}

func (p *Pricing) outputRate(totalTokens int64, tier kinds.ServiceTier) float64 {
	switch tier {
	case kinds.TierFast:
		if totalTokens > BandAbove272K {
			if v := rate(p.OutputCostPerTokenFastAbove272kTokens, p.OutputCostPerTokenAbove272kTokensFast); v != 0 {
				return v
			}
		}
		if p.OutputCostPerTokenFast != nil {
			return *p.OutputCostPerTokenFast
		}
	case kinds.TierUltrafast:
		if totalTokens > BandAbove272K {
			if v := rate(p.OutputCostPerTokenAbove272kTokensUltrafast, p.OutputCostPerTokenUltrafastAbove272kTokens); v != 0 {
				return v
			}
		}
		if p.OutputCostPerTokenUltrafast != nil {
			return *p.OutputCostPerTokenUltrafast
		}
	case kinds.TierBalanced:
		if p.OutputCostPerTokenBalanced != nil {
			return *p.OutputCostPerTokenBalanced
		}
	case kinds.TierFlex:
		if totalTokens > BandAbove272K {
			if v := rate(p.OutputCostPerTokenAbove272kTokensFlex, p.OutputCostPerTokenFlexAbove272kTokens); v != 0 {
				return v
			}
		}
		if totalTokens > BandAbove200K && p.OutputCostPerTokenAbove200kTokensFlex != nil {
			return *p.OutputCostPerTokenAbove200kTokensFlex
		}
		if p.OutputCostPerTokenFlex != nil {
			return *p.OutputCostPerTokenFlex
		}
	case kinds.TierBatch:
		if totalTokens > BandAbove272K {
			if v := rate(p.OutputCostPerTokenBatchesAbove272kTokens, p.OutputCostPerTokenAbove272kTokensBatches); v != 0 {
				return v
			}
		}
		if totalTokens > BandAbove200K && p.OutputCostPerTokenAbove200kTokensBatches != nil {
			return *p.OutputCostPerTokenAbove200kTokensBatches
		}
		if totalTokens > BandAbove100K {
			if v := rate(p.OutputCostPerTokenAbove100kTokensBatches, p.OutputCostPerTokenBatchesAbove100kTokens); v != 0 {
				return v
			}
		}
		if p.OutputCostPerTokenBatches != nil {
			return *p.OutputCostPerTokenBatches
		}
	}
	if totalTokens > BandAbove512K && p.OutputCostPerTokenAbove512kTokens != nil {
		return *p.OutputCostPerTokenAbove512kTokens
	}
	if totalTokens > BandAbove272K {
		if tier == kinds.TierPriority {
			if v := rate(p.OutputCostPerTokenAbove272kTokensPriority, p.OutputCostPerTokenPriorityAbove272kTokens); v != 0 {
				return v
			}
		}
		if p.OutputCostPerTokenAbove272kTokens != nil {
			return *p.OutputCostPerTokenAbove272kTokens
		}
	}
	if totalTokens > BandAbove256K && p.OutputCostPerTokenAbove256kTokens != nil {
		return *p.OutputCostPerTokenAbove256kTokens
	}
	if totalTokens > BandAbove200K {
		if tier == kinds.TierPriority && p.OutputCostPerTokenAbove200kTokensPriority != nil {
			return *p.OutputCostPerTokenAbove200kTokensPriority
		}
		if p.OutputCostPerTokenAbove200kTokens != nil {
			return *p.OutputCostPerTokenAbove200kTokens
		}
	}
	if totalTokens > BandAbove128K && p.OutputCostPerTokenAbove128kTokens != nil {
		return *p.OutputCostPerTokenAbove128kTokens
	}
	if totalTokens > BandAbove100K && p.OutputCostPerTokenAbove100kTokens != nil {
		return *p.OutputCostPerTokenAbove100kTokens
	}
	if totalTokens > BandAbove32K && p.OutputCostPerTokenAbove32kTokens != nil {
		return *p.OutputCostPerTokenAbove32kTokens
	}
	if tier == kinds.TierPriority && p.OutputCostPerTokenPriority != nil {
		return *p.OutputCostPerTokenPriority
	}
	if t := p.TieredPricing.tierFor(totalTokens); t != nil && t.OutputCostPerToken != nil {
		return *t.OutputCostPerToken
	}
	return rate(p.OutputCostPerToken)
}

func (p *Pricing) cacheReadRate(totalTokens int64, tier kinds.ServiceTier) float64 {
	switch tier {
	case kinds.TierFast:
		if totalTokens > BandAbove272K {
			if v := rate(p.CacheReadInputTokenCostFastAbove272kTokens, p.CacheReadInputTokenCostAbove272kTokensFast); v != 0 {
				return v
			}
		}
		if p.CacheReadInputTokenCostFast != nil {
			return *p.CacheReadInputTokenCostFast
		}
	case kinds.TierUltrafast:
		if totalTokens > BandAbove272K {
			if v := rate(p.CacheReadInputTokenCostAbove272kTokensUltrafast, p.CacheReadInputTokenCostUltrafastAbove272kTokens); v != 0 {
				return v
			}
		}
		if p.CacheReadInputTokenCostUltrafast != nil {
			return *p.CacheReadInputTokenCostUltrafast
		}
	case kinds.TierBalanced:
		if p.CacheReadInputTokenCostBalanced != nil {
			return *p.CacheReadInputTokenCostBalanced
		}
	case kinds.TierFlex:
		if totalTokens > BandAbove272K {
			if v := rate(p.CacheReadInputTokenCostAbove272kTokensFlex, p.CacheReadInputTokenCostFlexAbove272kTokens); v != 0 {
				return v
			}
		}
		if totalTokens > BandAbove200K && p.CacheReadInputTokenCostAbove200kTokensFlex != nil {
			return *p.CacheReadInputTokenCostAbove200kTokensFlex
		}
		if p.CacheReadInputTokenCostFlex != nil {
			return *p.CacheReadInputTokenCostFlex
		}
	case kinds.TierBatch:
		if totalTokens > BandAbove272K {
			if v := rate(p.CacheReadInputTokenCostBatchesAbove272kTokens, p.CacheReadInputTokenCostAbove272kTokensBatches); v != 0 {
				return v
			}
		}
		if totalTokens > BandAbove200K && p.CacheReadInputTokenCostAbove200kTokensBatches != nil {
			return *p.CacheReadInputTokenCostAbove200kTokensBatches
		}
		if totalTokens > BandAbove100K && p.CacheReadInputTokenCostAbove100kTokensBatches != nil {
			return *p.CacheReadInputTokenCostAbove100kTokensBatches
		}
		if p.CacheReadInputTokenCostBatches != nil {
			return *p.CacheReadInputTokenCostBatches
		}
	}
	if totalTokens > BandAbove512K && p.CacheReadInputTokenCostAbove512kTokens != nil {
		return *p.CacheReadInputTokenCostAbove512kTokens
	}
	if totalTokens > BandAbove272K {
		if tier == kinds.TierPriority {
			if v := rate(p.CacheReadInputTokenCostAbove272kTokensPriority, p.CacheReadInputTokenCostPriorityAbove272kTokens); v != 0 {
				return v
			}
		}
		if p.CacheReadInputTokenCostAbove272kTokens != nil {
			return *p.CacheReadInputTokenCostAbove272kTokens
		}
	}
	if totalTokens > BandAbove256K && p.CacheReadInputTokenCostAbove256kTokens != nil {
		return *p.CacheReadInputTokenCostAbove256kTokens
	}
	if totalTokens > BandAbove200K {
		if tier == kinds.TierPriority && p.CacheReadInputTokenCostAbove200kTokensPriority != nil {
			return *p.CacheReadInputTokenCostAbove200kTokensPriority
		}
		if p.CacheReadInputTokenCostAbove200kTokens != nil {
			return *p.CacheReadInputTokenCostAbove200kTokens
		}
	}
	if totalTokens > BandAbove128K && p.CacheReadInputTokenCostAbove128kTokens != nil {
		return *p.CacheReadInputTokenCostAbove128kTokens
	}
	if totalTokens > BandAbove100K && p.CacheReadInputTokenCostAbove100kTokens != nil {
		return *p.CacheReadInputTokenCostAbove100kTokens
	}
	if totalTokens > BandAbove32K && p.CacheReadInputTokenCostAbove32kTokens != nil {
		return *p.CacheReadInputTokenCostAbove32kTokens
	}
	if tier == kinds.TierPriority && p.CacheReadInputTokenCostPriority != nil {
		return *p.CacheReadInputTokenCostPriority
	}
	if t := p.TieredPricing.tierFor(totalTokens); t != nil && t.CacheReadInputTokenCost != nil {
		return *t.CacheReadInputTokenCost
	}
	return rate(p.CacheReadInputTokenCost, p.InputCostPerTokenCacheHit)
}

// cacheExtendedRate is the 12-hour cache-write rate, or 0 when the row has none (the caller then
// falls back to the 1-hour and the plain rates).
func (p *Pricing) cacheExtendedRate(totalTokens int64, tier kinds.ServiceTier) float64 {
	above := totalTokens > BandAbove272K
	pick := func(atBand, base *float64) float64 {
		if above && atBand != nil {
			return *atBand
		}
		return rate(base)
	}
	switch tier {
	case kinds.TierPriority:
		if v := pick(p.CacheCreationInputTokenCostAbove12hrAbove272kTokensPriority, p.CacheCreationInputTokenCostAbove12hrPriority); v != 0 {
			return v
		}
	case kinds.TierFlex:
		if v := pick(p.CacheCreationInputTokenCostAbove12hrAbove272kTokensFlex, p.CacheCreationInputTokenCostAbove12hrFlex); v != 0 {
			return v
		}
	case kinds.TierBatch:
		if v := pick(p.CacheCreationInputTokenCostAbove12hrAbove272kTokensBatches, p.CacheCreationInputTokenCostAbove12hrBatches); v != 0 {
			return v
		}
	case kinds.TierUltrafast:
		if v := pick(p.CacheCreationInputTokenCostAbove12hrAbove272kTokensUltrafast, p.CacheCreationInputTokenCostAbove12hrUltrafast); v != 0 {
			return v
		}
	case kinds.TierFast:
		if p.CacheCreationInputTokenCostAbove12hrFast != nil {
			return *p.CacheCreationInputTokenCostAbove12hrFast
		}
	}
	return pick(p.CacheCreationInputTokenCostAbove12hrAbove272kTokens, p.CacheCreationInputTokenCostAbove12hr)
}

func (p *Pricing) cacheCreationRate(totalTokens int64, tier kinds.ServiceTier, longTTL, extendedTTL bool) float64 {
	if extendedTTL {
		if v := p.cacheExtendedRate(totalTokens, tier); v != 0 {
			return v
		}
		longTTL = true // no 12-hour price: bill at the 1-hour price, the nearest one the row has
	}
	if longTTL && totalTokens > BandAbove100K && totalTokens <= BandAbove200K && p.CacheCreationInputTokenCostAbove1hrAbove100kTokens != nil {
		return *p.CacheCreationInputTokenCostAbove1hrAbove100kTokens
	}
	if longTTL {
		if tier == kinds.TierFast && p.CacheCreationInputTokenCostAbove1hrFast != nil {
			return *p.CacheCreationInputTokenCostAbove1hrFast
		}
		if tier == kinds.TierBatch && p.CacheCreationInputTokenCostBatches1h != nil {
			return *p.CacheCreationInputTokenCostBatches1h
		}
		if totalTokens > BandAbove200K && p.CacheCreationInputTokenCostAbove1hrAbove200kTokens != nil {
			return *p.CacheCreationInputTokenCostAbove1hrAbove200kTokens
		}
		if p.CacheCreationInputTokenCostAbove1hr != nil {
			return *p.CacheCreationInputTokenCostAbove1hr
		}
	}
	switch tier {
	case kinds.TierFast:
		if totalTokens > BandAbove272K {
			if v := rate(p.CacheCreationInputTokenCostFastAbove272kTokens, p.CacheCreationInputTokenCostAbove272kTokensFast); v != 0 {
				return v
			}
		}
		if p.CacheCreationInputTokenCostFast != nil {
			return *p.CacheCreationInputTokenCostFast
		}
	case kinds.TierUltrafast:
		if totalTokens > BandAbove272K {
			if v := rate(p.CacheCreationInputTokenCostAbove272kTokensUltrafast, p.CacheCreationInputTokenCostUltrafastAbove272kTokens); v != 0 {
				return v
			}
		}
		if p.CacheCreationInputTokenCostUltrafast != nil {
			return *p.CacheCreationInputTokenCostUltrafast
		}
	case kinds.TierFlex:
		if totalTokens > BandAbove272K {
			if v := rate(p.CacheCreationInputTokenCostAbove272kTokensFlex, p.CacheCreationInputTokenCostFlexAbove272kTokens); v != 0 {
				return v
			}
		}
		if p.CacheCreationInputTokenCostFlex != nil {
			return *p.CacheCreationInputTokenCostFlex
		}
	case kinds.TierBatch:
		if totalTokens > BandAbove272K {
			if v := rate(p.CacheCreationInputTokenCostBatchesAbove272kTokens, p.CacheCreationInputTokenCostAbove272kTokensBatches); v != 0 {
				return v
			}
		}
		if totalTokens > BandAbove100K && p.CacheCreationInputTokenCostAbove100kTokensBatches != nil {
			return *p.CacheCreationInputTokenCostAbove100kTokensBatches
		}
		if p.CacheCreationInputTokenCostBatches != nil {
			return *p.CacheCreationInputTokenCostBatches
		}
	}
	if totalTokens > BandAbove272K {
		if tier == kinds.TierPriority {
			if v := rate(p.CacheCreationInputTokenCostAbove272kTokensPriority, p.CacheCreationInputTokenCostPriorityAbove272kTokens); v != 0 {
				return v
			}
		}
		if p.CacheCreationInputTokenCostAbove272kTokens != nil {
			return *p.CacheCreationInputTokenCostAbove272kTokens
		}
	}
	if totalTokens > BandAbove200K && p.CacheCreationInputTokenCostAbove200kTokens != nil {
		return *p.CacheCreationInputTokenCostAbove200kTokens
	}
	if totalTokens > BandAbove100K && p.CacheCreationInputTokenCostAbove100kTokens != nil {
		return *p.CacheCreationInputTokenCostAbove100kTokens
	}
	if tier == kinds.TierPriority && p.CacheCreationInputTokenCostPriority != nil {
		return *p.CacheCreationInputTokenCostPriority
	}
	return rate(p.CacheCreationInputTokenCost)
}

func (p *Pricing) audioInputTokenRate(totalTokens int64, tier kinds.ServiceTier) float64 {
	if totalTokens > BandAbove200K {
		switch tier {
		case kinds.TierPriority:
			if p.InputCostPerAudioTokenAbove200kTokensPriority != nil {
				return *p.InputCostPerAudioTokenAbove200kTokensPriority
			}
		case kinds.TierFlex:
			if p.InputCostPerAudioTokenAbove200kTokensFlex != nil {
				return *p.InputCostPerAudioTokenAbove200kTokensFlex
			}
		case kinds.TierBatch:
			if p.InputCostPerAudioTokenAbove200kTokensBatches != nil {
				return *p.InputCostPerAudioTokenAbove200kTokensBatches
			}
		}
		if p.InputCostPerAudioTokenAbove200kTokens != nil {
			return *p.InputCostPerAudioTokenAbove200kTokens
		}
	}
	switch tier {
	case kinds.TierPriority:
		if p.InputCostPerAudioTokenPriority != nil {
			return *p.InputCostPerAudioTokenPriority
		}
	case kinds.TierFlex:
		if p.InputCostPerAudioTokenFlex != nil {
			return *p.InputCostPerAudioTokenFlex
		}
	case kinds.TierBatch:
		if p.InputCostPerAudioTokenBatches != nil {
			return *p.InputCostPerAudioTokenBatches
		}
	}
	return rate(p.InputCostPerAudioToken)
}

func (p *Pricing) cacheReadAudioRate(tier kinds.ServiceTier) float64 {
	switch tier {
	case kinds.TierPriority:
		if p.CacheReadInputAudioTokenCostPriority != nil {
			return *p.CacheReadInputAudioTokenCostPriority
		}
	case kinds.TierFlex:
		if p.CacheReadInputAudioTokenCostFlex != nil {
			return *p.CacheReadInputAudioTokenCostFlex
		}
	case kinds.TierBatch:
		if p.CacheReadInputAudioTokenCostBatches != nil {
			return *p.CacheReadInputAudioTokenCostBatches
		}
	}
	return rate(p.CacheReadInputAudioTokenCost)
}

func (p *Pricing) inputImageTokenRate(tier kinds.ServiceTier) float64 {
	if tier == kinds.TierBatch && p.InputCostPerImageTokenBatches != nil {
		return *p.InputCostPerImageTokenBatches
	}
	return rate(p.InputCostPerImageToken)
}

func (p *Pricing) outputImageTokenRate(tier kinds.ServiceTier) float64 {
	switch tier {
	case kinds.TierBatch:
		if p.OutputCostPerImageTokenBatches != nil {
			return *p.OutputCostPerImageTokenBatches
		}
	case kinds.TierPriority:
		if p.OutputCostPerImageTokenPriority != nil {
			return *p.OutputCostPerImageTokenPriority
		}
	case kinds.TierFlex:
		if p.OutputCostPerImageTokenFlex != nil {
			return *p.OutputCostPerImageTokenFlex
		}
	}
	return rate(p.OutputCostPerImageToken)
}

func (p *Pricing) ocrPageRate(tier kinds.ServiceTier) float64 {
	if tier == kinds.TierBatch && p.OCRCostPerPageBatches != nil {
		return *p.OCRCostPerPageBatches
	}
	return rate(p.OCRCostPerPage)
}

func (p *Pricing) annotationPageRate(tier kinds.ServiceTier) float64 {
	if tier == kinds.TierBatch && p.AnnotationCostPerPageBatches != nil {
		return *p.AnnotationCostPerPageBatches
	}
	return rate(p.AnnotationCostPerPage)
}

func (p *Pricing) audioSecondRate(totalTokens int64) float64 {
	if totalTokens > BandAbove128K && p.InputCostPerAudioPerSecondAbove128kTokens != nil {
		return *p.InputCostPerAudioPerSecondAbove128kTokens
	}
	return rate(p.InputCostPerAudioPerSecond)
}

func (p *Pricing) inputCharacterRate(totalTokens int64) float64 {
	if totalTokens > BandAbove128K && p.InputCostPerCharacterAbove128kTokens != nil {
		return *p.InputCostPerCharacterAbove128kTokens
	}
	return rate(p.InputCostPerCharacter)
}

func (p *Pricing) outputCharacterRate(totalTokens int64) float64 {
	if totalTokens > BandAbove128K && p.OutputCostPerCharacterAbove128kTokens != nil {
		return *p.OutputCostPerCharacterAbove128kTokens
	}
	return rate(p.OutputCostPerCharacter)
}

func (p *Pricing) inputImageRate(totalTokens int64) float64 {
	if totalTokens > BandAbove128K && p.InputCostPerImageAbove128kTokens != nil {
		return *p.InputCostPerImageAbove128kTokens
	}
	return rate(p.InputCostPerImage)
}

func (p *Pricing) inputVideoSecondRate(totalTokens int64) float64 {
	if totalTokens > BandAbove128K && p.InputCostPerVideoPerSecondAbove128kTokens != nil {
		return *p.InputCostPerVideoPerSecondAbove128kTokens
	}
	return rate(p.InputCostPerVideoPerSecond)
}

func (p *Pricing) outputVideoSecondRate(resolution string, hasAudio, fromVideo bool) float64 {
	switch resolution {
	case "360p":
		if hasAudio && p.OutputCostPerVideoPerSecond360pAudio != nil {
			return *p.OutputCostPerVideoPerSecond360pAudio
		}
		if p.OutputCostPerVideoPerSecond360p != nil {
			return *p.OutputCostPerVideoPerSecond360p
		}
	case "480p":
		if fromVideo && p.OutputCostPerVideoPerSecond480pVideoIn != nil {
			return *p.OutputCostPerVideoPerSecond480pVideoIn
		}
		if v := rate(p.OutputCostPerVideoPerSecond480p, p.OutputCostPerSecond480p); v != 0 {
			return v
		}
	case "540p":
		if hasAudio && p.OutputCostPerVideoPerSecond540pAudio != nil {
			return *p.OutputCostPerVideoPerSecond540pAudio
		}
		if p.OutputCostPerVideoPerSecond540p != nil {
			return *p.OutputCostPerVideoPerSecond540p
		}
	case "720p":
		if hasAudio && p.OutputCostPerVideoPerSecond720pAudio != nil {
			return *p.OutputCostPerVideoPerSecond720pAudio
		}
		if fromVideo && p.OutputCostPerVideoPerSecond720pVideoIn != nil {
			return *p.OutputCostPerVideoPerSecond720pVideoIn
		}
		if v := rate(p.OutputCostPerVideoPerSecond720p, p.OutputCostPerSecond720p); v != 0 {
			return v
		}
	case "768p":
		if p.OutputCostPerSecond768p != nil {
			return *p.OutputCostPerSecond768p
		}
	case "1024p":
		if p.OutputCostPerVideoPerSecond1024p != nil {
			return *p.OutputCostPerVideoPerSecond1024p
		}
	case "2k":
		if p.OutputCostPerSecond2k != nil {
			return *p.OutputCostPerSecond2k
		}
	case "1080p":
		if hasAudio && p.OutputCostPerVideoPerSecond1080pAudio != nil {
			return *p.OutputCostPerVideoPerSecond1080pAudio
		}
		if fromVideo && p.OutputCostPerVideoPerSecond1080pVideoIn != nil {
			return *p.OutputCostPerVideoPerSecond1080pVideoIn
		}
		if v := rate(p.OutputCostPerVideoPerSecond1080p, p.OutputCostPerSecond1080p); v != 0 {
			return v
		}
	case "4k":
		if hasAudio && p.OutputCostPerVideoPerSecond4kAudio != nil {
			return *p.OutputCostPerVideoPerSecond4kAudio
		}
		if fromVideo && p.OutputCostPerVideoPerSecond4kVideoIn != nil {
			return *p.OutputCostPerVideoPerSecond4kVideoIn
		}
		if v := rate(p.OutputCostPerVideoPerSecond4k, p.OutputCostPerSecond4k); v != 0 {
			return v
		}
	case "pro":
		if hasAudio && p.OutputCostPerVideoPerSecondProAudio != nil {
			return *p.OutputCostPerVideoPerSecondProAudio
		}
		if p.OutputCostPerVideoPerSecondPro != nil {
			return *p.OutputCostPerVideoPerSecondPro
		}
	case "standard":
		if hasAudio && p.OutputCostPerVideoPerSecondStandardAudio != nil {
			return *p.OutputCostPerVideoPerSecondStandardAudio
		}
		if p.OutputCostPerVideoPerSecondStandard != nil {
			return *p.OutputCostPerVideoPerSecondStandard
		}
	}
	return rate(p.OutputCostPerVideoPerSecond)
}

// outputImageRate prefers the price grid cell (size with quality or steps), then an explicit quality
// tier, then the named size class, then the pixel band the image falls into, then the flat per-image
// rate. The typed bands apply strictly above their threshold, matching the token bands.
func (p *Pricing) outputImageRate(quality, size string, steps int64, pixels int64) float64 {
	stepKey := ""
	if steps > 0 {
		stepKey = strconv.FormatInt(steps, 10)
	}
	if v, ok := gridRate(p.ImagePriceGrid, quality, stepKey, pixels); ok {
		return v
	}
	switch quality {
	case "low":
		if p.OutputCostPerImageLowQuality != nil {
			return *p.OutputCostPerImageLowQuality
		}
	case "medium":
		if p.OutputCostPerImageMediumQuality != nil {
			return *p.OutputCostPerImageMediumQuality
		}
	case "high":
		if p.OutputCostPerImageHighQuality != nil {
			return *p.OutputCostPerImageHighQuality
		}
	case "auto":
		if p.OutputCostPerImageAutoQuality != nil {
			return *p.OutputCostPerImageAutoQuality
		}
	}
	switch size {
	case "0.5K":
		if p.OutputCostPerImageHalfK != nil {
			return *p.OutputCostPerImageHalfK
		}
	case "1K":
		if p.OutputCostPerImage1K != nil {
			return *p.OutputCostPerImage1K
		}
	case "2K":
		if p.OutputCostPerImage2K != nil {
			return *p.OutputCostPerImage2K
		}
	case "4K":
		if p.OutputCostPerImage4K != nil {
			return *p.OutputCostPerImage4K
		}
	case "512":
		if p.OutputCostPerImage512 != nil {
			return *p.OutputCostPerImage512
		}
	case "1024":
		if p.OutputCostPerImage1024 != nil {
			return *p.OutputCostPerImage1024
		}
	case "1536":
		if p.OutputCostPerImage1536 != nil {
			return *p.OutputCostPerImage1536
		}
	}

	if pixels > PixelsAbove4096 {
		if v := rate(p.OutputCostPerImageAbove4096And4096Pixels, p.OutputCostPerImageAbove4096Pixels); v != 0 {
			return v
		}
	}
	if pixels > PixelsAbove2048 {
		if v := rate(p.OutputCostPerImageAbove2048And2048Pixels, p.OutputCostPerImageAbove2048Pixels); v != 0 {
			return v
		}
	}
	if pixels > PixelsAbove1024 && p.OutputCostPerImageAbove1024And1024Pixels != nil {
		return *p.OutputCostPerImageAbove1024And1024Pixels
	}
	return rate(p.OutputCostPerImage)
}

// inputVideoSecondRateForClip bills a whole input clip by its duration band.
func (p *Pricing) inputVideoSecondRateForClip(seconds float64, totalTokens int64) float64 {
	if seconds > 15 && p.InputCostPerVideoPerSecondAbove15sInterval != nil {
		return *p.InputCostPerVideoPerSecondAbove15sInterval
	}
	if seconds > 8 && p.InputCostPerVideoPerSecondAbove8sInterval != nil {
		return *p.InputCostPerVideoPerSecondAbove8sInterval
	}
	return p.inputVideoSecondRate(totalTokens)
}

// outputVideoRate covers models priced per finished video at a fixed
// resolution and duration rather than per second.
func (p *Pricing) outputVideoRate(resolution string, seconds float64) float64 {
	if v, ok := p.OutputCostPerVideoClip.price(resolution, seconds); ok {
		return v
	}
	switch resolution {
	case "768p":
		if seconds > 6 && p.OutputCostPerVideo768p10s != nil {
			return *p.OutputCostPerVideo768p10s
		}
		if p.OutputCostPerVideo768p6s != nil {
			return *p.OutputCostPerVideo768p6s
		}
	case "1080p":
		if p.OutputCostPerVideo1080p6s != nil {
			return *p.OutputCostPerVideo1080p6s
		}
	}
	return rate(p.OutputCostPerVideo)
}

func (p *Pricing) searchQueryRate(contextSize string) float64 {
	switch contextSize {
	case "low":
		if p.SearchContextCostPerQueryLow != nil {
			return *p.SearchContextCostPerQueryLow
		}
	case "high":
		if p.SearchContextCostPerQueryHigh != nil {
			return *p.SearchContextCostPerQueryHigh
		}
	case "medium":
		if p.SearchContextCostPerQueryMedium != nil {
			return *p.SearchContextCostPerQueryMedium
		}
	}
	// Rows without per-context rates may carry one per-request rate (as Bifrost reads them).
	return rate(p.SearchContextCostPerQueryMedium, p.SearchContextCostPerQueryHigh, p.SearchContextCostPerQueryLow, p.WebSearchCostPerRequest)
}
