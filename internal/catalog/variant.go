package catalog

import (
	"encoding/json"
	"errors"

	"diffractllm/internal/core/kinds"
)

type PricingVariant struct {
	ID        string          `json:"id,omitempty"`
	RawKey    string          `json:"raw_key"`
	Selectors SelectorSet     `json:"selectors"`
	Provider  kinds.Provider  `json:"provider"`
	ModelType kinds.ModelType `json:"model_type"`
	ModelName string          `json:"model_name"`
	Pricing   Pricing         `json:"pricing"`

	// Raw is the feed entry as sent: stored with the row, never loaded into the price snapshot.
	Raw json.RawMessage `json:"-"`
}

func (v PricingVariant) CatalogKey() kinds.CatalogKey {
	return kinds.CatalogKey{Provider: v.Provider, ModelName: v.ModelName, ModelType: v.ModelType}
}

var (
	ErrVariantRequired    = errors.New("model requires variant parameters")
	ErrUnsupportedVariant = errors.New("no price for the requested variant")
)

func pricingFieldPairs(merged *Pricing, override *Pricing) []struct {
	dst **float64
	src *float64
} {
	return []struct {
		dst **float64
		src *float64
	}{
		{&merged.InputCostPerToken, override.InputCostPerToken},
		{&merged.OutputCostPerToken, override.OutputCostPerToken},
		{&merged.InputCostPerTokenPriority, override.InputCostPerTokenPriority},
		{&merged.OutputCostPerTokenPriority, override.OutputCostPerTokenPriority},
		{&merged.InputCostPerTokenFlex, override.InputCostPerTokenFlex},
		{&merged.OutputCostPerTokenFlex, override.OutputCostPerTokenFlex},
		{&merged.InputCostPerTokenBatches, override.InputCostPerTokenBatches},
		{&merged.OutputCostPerTokenBatches, override.OutputCostPerTokenBatches},
		{&merged.InputCostPerTokenFast, override.InputCostPerTokenFast},
		{&merged.OutputCostPerTokenFast, override.OutputCostPerTokenFast},
		{&merged.InputCostPerTokenAbove128kTokens, override.InputCostPerTokenAbove128kTokens},
		{&merged.OutputCostPerTokenAbove128kTokens, override.OutputCostPerTokenAbove128kTokens},
		{&merged.InputCostPerTokenAbove200kTokens, override.InputCostPerTokenAbove200kTokens},
		{&merged.OutputCostPerTokenAbove200kTokens, override.OutputCostPerTokenAbove200kTokens},
		{&merged.InputCostPerTokenAbove256kTokens, override.InputCostPerTokenAbove256kTokens},
		{&merged.OutputCostPerTokenAbove256kTokens, override.OutputCostPerTokenAbove256kTokens},
		{&merged.InputCostPerTokenAbove272kTokens, override.InputCostPerTokenAbove272kTokens},
		{&merged.OutputCostPerTokenAbove272kTokens, override.OutputCostPerTokenAbove272kTokens},
		{&merged.InputCostPerTokenAbove512kTokens, override.InputCostPerTokenAbove512kTokens},
		{&merged.OutputCostPerTokenAbove512kTokens, override.OutputCostPerTokenAbove512kTokens},
		{&merged.InputCostPerTokenAbove200kTokensPriority, override.InputCostPerTokenAbove200kTokensPriority},
		{&merged.OutputCostPerTokenAbove200kTokensPriority, override.OutputCostPerTokenAbove200kTokensPriority},
		{&merged.InputCostPerTokenAbove272kTokensPriority, override.InputCostPerTokenAbove272kTokensPriority},
		{&merged.OutputCostPerTokenAbove272kTokensPriority, override.OutputCostPerTokenAbove272kTokensPriority},
		{&merged.InputCostPerTokenAbove272kTokensFlex, override.InputCostPerTokenAbove272kTokensFlex},
		{&merged.OutputCostPerTokenAbove272kTokensFlex, override.OutputCostPerTokenAbove272kTokensFlex},
		{&merged.InputCostPerTokenFlexAbove272kTokens, override.InputCostPerTokenFlexAbove272kTokens},
		{&merged.OutputCostPerTokenFlexAbove272kTokens, override.OutputCostPerTokenFlexAbove272kTokens},
		{&merged.InputCostPerTokenBatchesAbove272kTokens, override.InputCostPerTokenBatchesAbove272kTokens},
		{&merged.OutputCostPerTokenBatchesAbove272kTokens, override.OutputCostPerTokenBatchesAbove272kTokens},
		{&merged.CacheReadInputTokenCost, override.CacheReadInputTokenCost},
		{&merged.CacheReadInputTokenCostPriority, override.CacheReadInputTokenCostPriority},
		{&merged.CacheReadInputTokenCostFlex, override.CacheReadInputTokenCostFlex},
		{&merged.CacheReadInputTokenCostBatches, override.CacheReadInputTokenCostBatches},
		{&merged.CacheReadInputTokenCostFast, override.CacheReadInputTokenCostFast},
		{&merged.CacheReadInputTokenCostAbove200kTokens, override.CacheReadInputTokenCostAbove200kTokens},
		{&merged.CacheReadInputTokenCostAbove272kTokens, override.CacheReadInputTokenCostAbove272kTokens},
		{&merged.CacheReadInputTokenCostAbove512kTokens, override.CacheReadInputTokenCostAbove512kTokens},
		{&merged.CacheReadInputTokenCostAbove200kTokensPriority, override.CacheReadInputTokenCostAbove200kTokensPriority},
		{&merged.CacheReadInputTokenCostAbove272kTokensPriority, override.CacheReadInputTokenCostAbove272kTokensPriority},
		{&merged.CacheReadInputTokenCostAbove272kTokensFlex, override.CacheReadInputTokenCostAbove272kTokensFlex},
		{&merged.CacheReadInputTokenCostFlexAbove272kTokens, override.CacheReadInputTokenCostFlexAbove272kTokens},
		{&merged.CacheReadInputTokenCostBatchesAbove272kTokens, override.CacheReadInputTokenCostBatchesAbove272kTokens},
		{&merged.InputCostPerTokenCacheHit, override.InputCostPerTokenCacheHit},
		{&merged.CacheCreationInputTokenCost, override.CacheCreationInputTokenCost},
		{&merged.CacheCreationInputTokenCostPriority, override.CacheCreationInputTokenCostPriority},
		{&merged.CacheCreationInputTokenCostFlex, override.CacheCreationInputTokenCostFlex},
		{&merged.CacheCreationInputTokenCostBatches, override.CacheCreationInputTokenCostBatches},
		{&merged.CacheCreationInputTokenCostFast, override.CacheCreationInputTokenCostFast},
		{&merged.CacheCreationInputTokenCostAbove200kTokens, override.CacheCreationInputTokenCostAbove200kTokens},
		{&merged.CacheCreationInputTokenCostAbove272kTokens, override.CacheCreationInputTokenCostAbove272kTokens},
		{&merged.CacheCreationInputTokenCostAbove272kTokensFlex, override.CacheCreationInputTokenCostAbove272kTokensFlex},
		{&merged.CacheCreationInputTokenCostFlexAbove272kTokens, override.CacheCreationInputTokenCostFlexAbove272kTokens},
		{&merged.CacheCreationInputTokenCostBatchesAbove272kTokens, override.CacheCreationInputTokenCostBatchesAbove272kTokens},
		{&merged.CacheCreationInputTokenCostAbove1hr, override.CacheCreationInputTokenCostAbove1hr},
		{&merged.CacheCreationInputTokenCostAbove1hrAbove200kTokens, override.CacheCreationInputTokenCostAbove1hrAbove200kTokens},
		{&merged.CacheCreationInputTokenCostAbove1hrFast, override.CacheCreationInputTokenCostAbove1hrFast},
		{&merged.CacheCreationInputTokenCostBatches1h, override.CacheCreationInputTokenCostBatches1h},
		{&merged.OutputCostPerReasoningToken, override.OutputCostPerReasoningToken},
		{&merged.CitationCostPerToken, override.CitationCostPerToken},
		{&merged.InputCostPerAudioToken, override.InputCostPerAudioToken},
		{&merged.OutputCostPerAudioToken, override.OutputCostPerAudioToken},
		{&merged.InputCostPerAudioTokenPriority, override.InputCostPerAudioTokenPriority},
		{&merged.CacheReadInputAudioTokenCost, override.CacheReadInputAudioTokenCost},
		{&merged.CacheCreationInputAudioTokenCost, override.CacheCreationInputAudioTokenCost},
		{&merged.InputCostPerAudioPerSecond, override.InputCostPerAudioPerSecond},
		{&merged.InputCostPerAudioPerSecondAbove128kTokens, override.InputCostPerAudioPerSecondAbove128kTokens},
		{&merged.InputCostPerCharacter, override.InputCostPerCharacter},
		{&merged.OutputCostPerCharacter, override.OutputCostPerCharacter},
		{&merged.InputCostPerCharacterAbove128kTokens, override.InputCostPerCharacterAbove128kTokens},
		{&merged.OutputCostPerCharacterAbove128kTokens, override.OutputCostPerCharacterAbove128kTokens},
		{&merged.InputCostPerImage, override.InputCostPerImage},
		{&merged.OutputCostPerImage, override.OutputCostPerImage},
		{&merged.InputCostPerImageAbove128kTokens, override.InputCostPerImageAbove128kTokens},
		{&merged.InputCostPerImageToken, override.InputCostPerImageToken},
		{&merged.OutputCostPerImageToken, override.OutputCostPerImageToken},
		{&merged.InputCostPerPixel, override.InputCostPerPixel},
		{&merged.OutputCostPerPixel, override.OutputCostPerPixel},
		{&merged.OutputCostPerImageLowQuality, override.OutputCostPerImageLowQuality},
		{&merged.OutputCostPerImageMediumQuality, override.OutputCostPerImageMediumQuality},
		{&merged.OutputCostPerImageHighQuality, override.OutputCostPerImageHighQuality},
		{&merged.OutputCostPerImageAutoQuality, override.OutputCostPerImageAutoQuality},
		{&merged.OutputCostPerImageAbove1024And1024Pixels, override.OutputCostPerImageAbove1024And1024Pixels},
		{&merged.OutputCostPerImageAbove2048And2048Pixels, override.OutputCostPerImageAbove2048And2048Pixels},
		{&merged.OutputCostPerImageAbove4096And4096Pixels, override.OutputCostPerImageAbove4096And4096Pixels},
		{&merged.OutputCostPerImageAbove2048Pixels, override.OutputCostPerImageAbove2048Pixels},
		{&merged.OutputCostPerImageAbove4096Pixels, override.OutputCostPerImageAbove4096Pixels},
		{&merged.InputCostPerVideoPerSecond, override.InputCostPerVideoPerSecond},
		{&merged.InputCostPerVideoPerSecondAbove128kTokens, override.InputCostPerVideoPerSecondAbove128kTokens},
		{&merged.InputCostPerVideoPerSecondAbove8sInterval, override.InputCostPerVideoPerSecondAbove8sInterval},
		{&merged.InputCostPerVideoPerSecondAbove15sInterval, override.InputCostPerVideoPerSecondAbove15sInterval},
		{&merged.OutputCostPerVideoPerSecond, override.OutputCostPerVideoPerSecond},
		{&merged.OutputCostPerVideoPerSecond360p, override.OutputCostPerVideoPerSecond360p},
		{&merged.OutputCostPerVideoPerSecond360pAudio, override.OutputCostPerVideoPerSecond360pAudio},
		{&merged.OutputCostPerVideoPerSecond480p, override.OutputCostPerVideoPerSecond480p},
		{&merged.OutputCostPerVideoPerSecond480pVideoIn, override.OutputCostPerVideoPerSecond480pVideoIn},
		{&merged.OutputCostPerVideoPerSecond540p, override.OutputCostPerVideoPerSecond540p},
		{&merged.OutputCostPerVideoPerSecond540pAudio, override.OutputCostPerVideoPerSecond540pAudio},
		{&merged.OutputCostPerVideoPerSecond720p, override.OutputCostPerVideoPerSecond720p},
		{&merged.OutputCostPerVideoPerSecond720pAudio, override.OutputCostPerVideoPerSecond720pAudio},
		{&merged.OutputCostPerVideoPerSecond720pVideoIn, override.OutputCostPerVideoPerSecond720pVideoIn},
		{&merged.OutputCostPerVideoPerSecond1080p, override.OutputCostPerVideoPerSecond1080p},
		{&merged.OutputCostPerVideoPerSecond1080pAudio, override.OutputCostPerVideoPerSecond1080pAudio},
		{&merged.OutputCostPerVideoPerSecond1080pVideoIn, override.OutputCostPerVideoPerSecond1080pVideoIn},
		{&merged.OutputCostPerVideoPerSecond4k, override.OutputCostPerVideoPerSecond4k},
		{&merged.OutputCostPerVideoPerSecond4kAudio, override.OutputCostPerVideoPerSecond4kAudio},
		{&merged.OutputCostPerVideoPerSecond4kVideoIn, override.OutputCostPerVideoPerSecond4kVideoIn},
		{&merged.OutputCostPerVideoPerSecondPro, override.OutputCostPerVideoPerSecondPro},
		{&merged.OutputCostPerVideoPerSecondProAudio, override.OutputCostPerVideoPerSecondProAudio},
		{&merged.OutputCostPerVideoPerSecondStandard, override.OutputCostPerVideoPerSecondStandard},
		{&merged.OutputCostPerVideoPerSecondStandardAudio, override.OutputCostPerVideoPerSecondStandardAudio},
		{&merged.OutputCostPerSecond1080p, override.OutputCostPerSecond1080p},
		{&merged.OutputCostPerVideoToken, override.OutputCostPerVideoToken},
		{&merged.OutputCostPerVideo, override.OutputCostPerVideo},
		{&merged.OutputCostPerVideo768p6s, override.OutputCostPerVideo768p6s},
		{&merged.OutputCostPerVideo768p10s, override.OutputCostPerVideo768p10s},
		{&merged.OutputCostPerVideo1080p6s, override.OutputCostPerVideo1080p6s},
		{&merged.InputCostPerSecond, override.InputCostPerSecond},
		{&merged.OutputCostPerSecond, override.OutputCostPerSecond},
		{&merged.InputCostPerQuery, override.InputCostPerQuery},
		{&merged.SearchContextCostPerQueryLow, override.SearchContextCostPerQueryLow},
		{&merged.SearchContextCostPerQueryMedium, override.SearchContextCostPerQueryMedium},
		{&merged.SearchContextCostPerQueryHigh, override.SearchContextCostPerQueryHigh},
		{&merged.CostPerRequest, override.CostPerRequest},
		{&merged.InputCostPerRequest, override.InputCostPerRequest},
		{&merged.OCRCostPerPage, override.OCRCostPerPage},
		{&merged.OCRCostPerCredit, override.OCRCostPerCredit},
		{&merged.AnnotationCostPerPage, override.AnnotationCostPerPage},
		{&merged.CodeInterpreterCostPerSession, override.CodeInterpreterCostPerSession},
		{&merged.InputDBUCostPerToken, override.InputDBUCostPerToken},
		{&merged.OutputDBUCostPerToken, override.OutputDBUCostPerToken},
		{&merged.OutputCostPerUnit, override.OutputCostPerUnit},
		{&merged.InputCostPerTokenUltrafast, override.InputCostPerTokenUltrafast},
		{&merged.OutputCostPerTokenUltrafast, override.OutputCostPerTokenUltrafast},
		{&merged.CacheReadInputTokenCostUltrafast, override.CacheReadInputTokenCostUltrafast},
		{&merged.CacheCreationInputTokenCostUltrafast, override.CacheCreationInputTokenCostUltrafast},
		{&merged.InputCostPerTokenAbove272kTokensUltrafast, override.InputCostPerTokenAbove272kTokensUltrafast},
		{&merged.OutputCostPerTokenAbove272kTokensUltrafast, override.OutputCostPerTokenAbove272kTokensUltrafast},
		{&merged.CacheReadInputTokenCostAbove272kTokensUltrafast, override.CacheReadInputTokenCostAbove272kTokensUltrafast},
		{&merged.CacheCreationInputTokenCostAbove272kTokensUltrafast, override.CacheCreationInputTokenCostAbove272kTokensUltrafast},
		{&merged.InputCostPerTokenUltrafastAbove272kTokens, override.InputCostPerTokenUltrafastAbove272kTokens},
		{&merged.OutputCostPerTokenUltrafastAbove272kTokens, override.OutputCostPerTokenUltrafastAbove272kTokens},
		{&merged.CacheReadInputTokenCostUltrafastAbove272kTokens, override.CacheReadInputTokenCostUltrafastAbove272kTokens},
		{&merged.CacheCreationInputTokenCostUltrafastAbove272kTokens, override.CacheCreationInputTokenCostUltrafastAbove272kTokens},
		{&merged.InputCostPerTokenBalanced, override.InputCostPerTokenBalanced},
		{&merged.OutputCostPerTokenBalanced, override.OutputCostPerTokenBalanced},
		{&merged.CacheReadInputTokenCostBalanced, override.CacheReadInputTokenCostBalanced},
		{&merged.InputCostPerTokenFastAbove272kTokens, override.InputCostPerTokenFastAbove272kTokens},
		{&merged.OutputCostPerTokenFastAbove272kTokens, override.OutputCostPerTokenFastAbove272kTokens},
		{&merged.CacheReadInputTokenCostFastAbove272kTokens, override.CacheReadInputTokenCostFastAbove272kTokens},
		{&merged.CacheCreationInputTokenCostFastAbove272kTokens, override.CacheCreationInputTokenCostFastAbove272kTokens},
		{&merged.InputCostPerTokenAbove272kTokensFast, override.InputCostPerTokenAbove272kTokensFast},
		{&merged.OutputCostPerTokenAbove272kTokensFast, override.OutputCostPerTokenAbove272kTokensFast},
		{&merged.CacheReadInputTokenCostAbove272kTokensFast, override.CacheReadInputTokenCostAbove272kTokensFast},
		{&merged.CacheCreationInputTokenCostAbove272kTokensFast, override.CacheCreationInputTokenCostAbove272kTokensFast},
		{&merged.InputCostPerTokenPriorityAbove272kTokens, override.InputCostPerTokenPriorityAbove272kTokens},
		{&merged.OutputCostPerTokenPriorityAbove272kTokens, override.OutputCostPerTokenPriorityAbove272kTokens},
		{&merged.CacheReadInputTokenCostPriorityAbove272kTokens, override.CacheReadInputTokenCostPriorityAbove272kTokens},
		{&merged.CacheCreationInputTokenCostPriorityAbove272kTokens, override.CacheCreationInputTokenCostPriorityAbove272kTokens},
		{&merged.CacheCreationInputTokenCostAbove272kTokensPriority, override.CacheCreationInputTokenCostAbove272kTokensPriority},
		{&merged.InputCostPerTokenAbove272kTokensBatches, override.InputCostPerTokenAbove272kTokensBatches},
		{&merged.OutputCostPerTokenAbove272kTokensBatches, override.OutputCostPerTokenAbove272kTokensBatches},
		{&merged.CacheReadInputTokenCostAbove272kTokensBatches, override.CacheReadInputTokenCostAbove272kTokensBatches},
		{&merged.CacheCreationInputTokenCostAbove272kTokensBatches, override.CacheCreationInputTokenCostAbove272kTokensBatches},
		{&merged.InputCostPerTokenAbove200kTokensBatches, override.InputCostPerTokenAbove200kTokensBatches},
		{&merged.OutputCostPerTokenAbove200kTokensBatches, override.OutputCostPerTokenAbove200kTokensBatches},
		{&merged.CacheReadInputTokenCostAbove200kTokensBatches, override.CacheReadInputTokenCostAbove200kTokensBatches},
		{&merged.InputCostPerTokenAbove100kTokensBatches, override.InputCostPerTokenAbove100kTokensBatches},
		{&merged.OutputCostPerTokenAbove100kTokensBatches, override.OutputCostPerTokenAbove100kTokensBatches},
		{&merged.CacheReadInputTokenCostAbove100kTokensBatches, override.CacheReadInputTokenCostAbove100kTokensBatches},
		{&merged.CacheCreationInputTokenCostAbove100kTokensBatches, override.CacheCreationInputTokenCostAbove100kTokensBatches},
		{&merged.InputCostPerTokenBatchesAbove100kTokens, override.InputCostPerTokenBatchesAbove100kTokens},
		{&merged.OutputCostPerTokenBatchesAbove100kTokens, override.OutputCostPerTokenBatchesAbove100kTokens},
		{&merged.InputCostPerTokenAbove200kTokensFlex, override.InputCostPerTokenAbove200kTokensFlex},
		{&merged.OutputCostPerTokenAbove200kTokensFlex, override.OutputCostPerTokenAbove200kTokensFlex},
		{&merged.CacheReadInputTokenCostAbove200kTokensFlex, override.CacheReadInputTokenCostAbove200kTokensFlex},
		{&merged.InputCostPerTokenAbove100kTokens, override.InputCostPerTokenAbove100kTokens},
		{&merged.OutputCostPerTokenAbove100kTokens, override.OutputCostPerTokenAbove100kTokens},
		{&merged.CacheReadInputTokenCostAbove100kTokens, override.CacheReadInputTokenCostAbove100kTokens},
		{&merged.CacheCreationInputTokenCostAbove100kTokens, override.CacheCreationInputTokenCostAbove100kTokens},
		{&merged.CacheCreationInputTokenCostAbove1hrAbove100kTokens, override.CacheCreationInputTokenCostAbove1hrAbove100kTokens},
		{&merged.InputCostPerTokenAbove32kTokens, override.InputCostPerTokenAbove32kTokens},
		{&merged.OutputCostPerTokenAbove32kTokens, override.OutputCostPerTokenAbove32kTokens},
		{&merged.CacheReadInputTokenCostAbove32kTokens, override.CacheReadInputTokenCostAbove32kTokens},
		{&merged.CacheReadInputTokenCostAbove128kTokens, override.CacheReadInputTokenCostAbove128kTokens},
		{&merged.CacheReadInputTokenCostAbove256kTokens, override.CacheReadInputTokenCostAbove256kTokens},
		{&merged.CacheCreationInputTokenCostAbove12hr, override.CacheCreationInputTokenCostAbove12hr},
		{&merged.CacheCreationInputTokenCostAbove12hrAbove272kTokens, override.CacheCreationInputTokenCostAbove12hrAbove272kTokens},
		{&merged.CacheCreationInputTokenCostAbove12hrPriority, override.CacheCreationInputTokenCostAbove12hrPriority},
		{&merged.CacheCreationInputTokenCostAbove12hrAbove272kTokensPriority, override.CacheCreationInputTokenCostAbove12hrAbove272kTokensPriority},
		{&merged.CacheCreationInputTokenCostAbove12hrFlex, override.CacheCreationInputTokenCostAbove12hrFlex},
		{&merged.CacheCreationInputTokenCostAbove12hrAbove272kTokensFlex, override.CacheCreationInputTokenCostAbove12hrAbove272kTokensFlex},
		{&merged.CacheCreationInputTokenCostAbove12hrBatches, override.CacheCreationInputTokenCostAbove12hrBatches},
		{&merged.CacheCreationInputTokenCostAbove12hrAbove272kTokensBatches, override.CacheCreationInputTokenCostAbove12hrAbove272kTokensBatches},
		{&merged.CacheCreationInputTokenCostAbove12hrUltrafast, override.CacheCreationInputTokenCostAbove12hrUltrafast},
		{&merged.CacheCreationInputTokenCostAbove12hrAbove272kTokensUltrafast, override.CacheCreationInputTokenCostAbove12hrAbove272kTokensUltrafast},
		{&merged.CacheCreationInputTokenCostAbove12hrFast, override.CacheCreationInputTokenCostAbove12hrFast},
		{&merged.InputCostPerTokenDecisions, override.InputCostPerTokenDecisions},
		{&merged.OutputCostPerTokenDecisions, override.OutputCostPerTokenDecisions},
		{&merged.CacheReadInputTokenCostDecisions, override.CacheReadInputTokenCostDecisions},
		{&merged.CacheCreationInputTokenCostDecisions, override.CacheCreationInputTokenCostDecisions},
		{&merged.InputCostPerTokenAbove272kTokensDecisions, override.InputCostPerTokenAbove272kTokensDecisions},
		{&merged.OutputCostPerTokenAbove272kTokensDecisions, override.OutputCostPerTokenAbove272kTokensDecisions},
		{&merged.CacheReadInputTokenCostAbove272kTokensDecisions, override.CacheReadInputTokenCostAbove272kTokensDecisions},
		{&merged.CacheCreationInputTokenCostAbove272kTokensDecisions, override.CacheCreationInputTokenCostAbove272kTokensDecisions},
		{&merged.InputCostPerAudioTokenBatches, override.InputCostPerAudioTokenBatches},
		{&merged.InputCostPerAudioTokenFlex, override.InputCostPerAudioTokenFlex},
		{&merged.InputCostPerAudioTokenAbove200kTokens, override.InputCostPerAudioTokenAbove200kTokens},
		{&merged.InputCostPerAudioTokenAbove200kTokensPriority, override.InputCostPerAudioTokenAbove200kTokensPriority},
		{&merged.InputCostPerAudioTokenAbove200kTokensFlex, override.InputCostPerAudioTokenAbove200kTokensFlex},
		{&merged.InputCostPerAudioTokenAbove200kTokensBatches, override.InputCostPerAudioTokenAbove200kTokensBatches},
		{&merged.CacheReadInputAudioTokenCostPriority, override.CacheReadInputAudioTokenCostPriority},
		{&merged.CacheReadInputAudioTokenCostFlex, override.CacheReadInputAudioTokenCostFlex},
		{&merged.CacheReadInputAudioTokenCostBatches, override.CacheReadInputAudioTokenCostBatches},
		{&merged.InputCostPerImageTokenBatches, override.InputCostPerImageTokenBatches},
		{&merged.OutputCostPerImageTokenBatches, override.OutputCostPerImageTokenBatches},
		{&merged.OutputCostPerImageTokenPriority, override.OutputCostPerImageTokenPriority},
		{&merged.OutputCostPerImageTokenFlex, override.OutputCostPerImageTokenFlex},
		{&merged.CacheReadInputImageTokenCost, override.CacheReadInputImageTokenCost},
		{&merged.CacheReadInputImageTokenCostBatches, override.CacheReadInputImageTokenCostBatches},
		{&merged.InputCostPerVideoToken, override.InputCostPerVideoToken},
		{&merged.InputCostPerVideoTokenBatches, override.InputCostPerVideoTokenBatches},
		{&merged.OutputCostPerSecond480p, override.OutputCostPerSecond480p},
		{&merged.OutputCostPerSecond720p, override.OutputCostPerSecond720p},
		{&merged.OutputCostPerSecond768p, override.OutputCostPerSecond768p},
		{&merged.OutputCostPerSecond2k, override.OutputCostPerSecond2k},
		{&merged.OutputCostPerSecond4k, override.OutputCostPerSecond4k},
		{&merged.OutputCostPerVideoPerSecond1024p, override.OutputCostPerVideoPerSecond1024p},
		{&merged.OutputCostPerImageHalfK, override.OutputCostPerImageHalfK},
		{&merged.OutputCostPerImage1K, override.OutputCostPerImage1K},
		{&merged.OutputCostPerImage2K, override.OutputCostPerImage2K},
		{&merged.OutputCostPerImage4K, override.OutputCostPerImage4K},
		{&merged.OutputCostPerImage512, override.OutputCostPerImage512},
		{&merged.OutputCostPerImage1024, override.OutputCostPerImage1024},
		{&merged.OutputCostPerImage1536, override.OutputCostPerImage1536},
		{&merged.WebSearchCostPerRequest, override.WebSearchCostPerRequest},
		{&merged.GoogleMapsGroundingCostPerQuery, override.GoogleMapsGroundingCostPerQuery},
		{&merged.CostPerSecond, override.CostPerSecond},
		{&merged.InputCostPerTextMessage, override.InputCostPerTextMessage},
		{&merged.OutputCostPerBillableUnit, override.OutputCostPerBillableUnit},
		{&merged.OCRCostPerPageBatches, override.OCRCostPerPageBatches},
		{&merged.AnnotationCostPerPageBatches, override.AnnotationCostPerPageBatches},
		{&merged.CacheReadInputTokenDBUCost, override.CacheReadInputTokenDBUCost},
		{&merged.CacheCreationInputTokenDBUCost, override.CacheCreationInputTokenDBUCost},
		{&merged.ExplicitCacheReadInputTokenCost, override.ExplicitCacheReadInputTokenCost},
		{&merged.FedRAMPUpliftMultiplier, override.FedRAMPUpliftMultiplier},
		{&merged.RegionalEndpointUpliftMultiplier, override.RegionalEndpointUpliftMultiplier},
		{&merged.RegionalProcessingUpliftMultiplierEU, override.RegionalProcessingUpliftMultiplierEU},
		{&merged.RegionalProcessingUpliftMultiplierUS, override.RegionalProcessingUpliftMultiplierUS},
		{&merged.InferenceGeoUSMultiplier, override.InferenceGeoUSMultiplier},
		{&merged.OffPeakCostMultiplier, override.OffPeakCostMultiplier},
	}
}

func MergePricing(base, override Pricing) Pricing {
	merged := base
	for _, field := range pricingFieldPairs(&merged, &override) {
		if field.src != nil {
			*field.dst = field.src
		}
	}
	if len(override.TieredPricing) > 0 {
		merged.TieredPricing = override.TieredPricing
	} else {
		merged.TieredPricing = merged.TieredPricing.without(override)
	}
	if len(override.ServiceTiers) > 0 {
		merged.ServiceTiers = override.ServiceTiers
	}
	if override.SearchFreeRequests != nil {
		merged.SearchFreeRequests = override.SearchFreeRequests
	}
	if len(override.OutputCostPerVideoClip) > 0 {
		merged.OutputCostPerVideoClip = override.OutputCostPerVideoClip
	}
	if override.OffPeakPricing != nil {
		merged.OffPeakPricing = override.OffPeakPricing
	}
	if len(override.GuardrailCostPerUnit) > 0 {
		merged.GuardrailCostPerUnit = override.GuardrailCostPerUnit
	}
	if override.WebSearchBillingUnit != "" {
		merged.WebSearchBillingUnit = override.WebSearchBillingUnit
	}
	if len(override.ImagePriceGrid) > 0 {
		merged.ImagePriceGrid = override.ImagePriceGrid
	}
	return merged
}

// decisionsRates returns a copy of a chat row with its _decisions rates in place of the token rates.
// A rate the row does not have keeps the chat rate.
func (p Pricing) decisionsRates() Pricing {
	out := p
	swap := func(dst **float64, src *float64) {
		if src != nil {
			*dst = src
		}
	}
	swap(&out.InputCostPerToken, p.InputCostPerTokenDecisions)
	swap(&out.OutputCostPerToken, p.OutputCostPerTokenDecisions)
	swap(&out.CacheReadInputTokenCost, p.CacheReadInputTokenCostDecisions)
	swap(&out.CacheCreationInputTokenCost, p.CacheCreationInputTokenCostDecisions)
	swap(&out.InputCostPerTokenAbove272kTokens, p.InputCostPerTokenAbove272kTokensDecisions)
	swap(&out.OutputCostPerTokenAbove272kTokens, p.OutputCostPerTokenAbove272kTokensDecisions)
	swap(&out.CacheReadInputTokenCostAbove272kTokens, p.CacheReadInputTokenCostAbove272kTokensDecisions)
	swap(&out.CacheCreationInputTokenCostAbove272kTokens, p.CacheCreationInputTokenCostAbove272kTokensDecisions)
	return out
}
