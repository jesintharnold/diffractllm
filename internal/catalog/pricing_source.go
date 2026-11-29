package catalog

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"regexp"
	"sort"
	"strings"

	"go.uber.org/zap"

	"diffractllm/internal/core/kinds"
	"diffractllm/internal/logging"
)

const pricingURL = "https://getbifrost.ai/datasheet"
const maxFeedInBytes = 32 << 20

// maxInvalidExamples caps the skipped feed keys kept for the sync report.
const maxInvalidExamples = 10

// maxAliasHops stops an alias chain (a -> b -> c) that loops or runs long.
const maxAliasHops = 4

var (
	sizeMarker  = regexp.MustCompile(`^(\d+|max)-x-(\d+|max)$`)
	stepsMarker = regexp.MustCompile(`^(\d+|max)-steps$`)

	// A leading key segment that names a region or data zone, not part of the model name:
	// azure/eu/gpt-4o, azure/us-gov/..., bedrock/us-gov-east-1/..., bedrock_mantle/ap-southeast-2/...
	regionSegment = regexp.MustCompile(`^(us|eu|apac|global|global-standard|us-gov|(?:us|eu|ap|ca|sa|me|af|il|mx)(?:-gov)?-[a-z]+-\d)$`)

	qualityMarkers = map[string]struct{}{
		"low": {}, "medium": {}, "high": {},
		"standard": {}, "hd": {}, "auto": {},
	}
	// providerAliases folds the feed's provider spellings onto ours.
	providerAliases = map[string]kinds.Provider{
		"azure_text":                    "azure",
		"fireworks_ai-embedding-models": "fireworks_ai",
		"text-completion-openai":        "openai",
		"text-completion-inception":     "inception",
		"amazon_nova":                   "amazon-nova",
		"nvidia_nim":                    "nvidia",
	}
	// reasoningLevelFlags are the supports_<level>_reasoning_effort flags, in the order levels are listed.
	reasoningLevelOrder = []string{"none", "minimal", "low", "medium", "high", "xhigh", "max"}
)

var errControlRow = errors.New("feed row is not a model")

// invalidEntryError marks an error from decoding one feed entry. The stream decoder has already
// consumed the entry, so the sync skips it and goes on.
type invalidEntryError struct{ err error }

func (e *invalidEntryError) Error() string { return e.err.Error() }
func (e *invalidEntryError) Unwrap() error { return e.err }

func isQualityMarker(parts []string) bool {
	if len(parts) < 3 {
		return false
	}
	if _, known := qualityMarkers[parts[0]]; !known {
		return false
	}
	return sizeMarker.MatchString(parts[1])
}

// feedInt is a whole number from the feed. It accepts an integer or a float and never fails the
// entry: a value it cannot read is 0 (the field is dropped, the entry kept).
type feedInt int64

func (n *feedInt) UnmarshalJSON(b []byte) error {
	var num json.Number
	if json.Unmarshal(b, &num) != nil {
		*n = 0
		return nil
	}
	if i, err := num.Int64(); err == nil {
		*n = feedInt(i)
		return nil
	}
	if f, err := num.Float64(); err == nil && f >= math.MinInt64 && f <= math.MaxInt64 {
		*n = feedInt(int64(f))
		return nil
	}
	*n = 0
	return nil
}

// limit32 returns the value when it is a plausible token count. The feed once sent max_tokens =
// 524288000000 for a model whose real limit is 524288: such a value is dropped, not stored.
func (n feedInt) limit32() (int32, bool) {
	if n < 0 || n > math.MaxInt32 {
		return 0, false
	}
	return int32(n), true
}

// flagSet is an object of name -> bool; only the true names are kept.
type flagSet []string

func (f *flagSet) UnmarshalJSON(b []byte) error {
	var m map[string]bool
	if json.Unmarshal(b, &m) != nil {
		return nil
	}
	names := make([]string, 0, len(m))
	for name, on := range m {
		if on {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	*f = names
	return nil
}

type SourceSchema struct {
	diffracModelType     kinds.ModelType  `json:"-"`
	diffractProvider     kinds.Provider   `json:"-"`
	diffractSelectorSet  SelectorSet      `json:"-"`
	diffractCapabilities kinds.Capability `json:"-"`
	diffractModelName    string           `json:"-"`
	diffractRawKey       string           `json:"-"`
	raw                  json.RawMessage  `json:"-"`
	droppedLimits        int              `json:"-"`

	Mode      string `json:"mode"`
	Provider  string `json:"provider"`
	BaseModel string `json:"base_model"`
	AliasOf   string `json:"alias_of"`
	Source    string `json:"source"`

	MaxInputTokens       feedInt `json:"max_input_tokens"`
	MaxOutputTokens      feedInt `json:"max_output_tokens"`
	MaxTokens            feedInt `json:"max_tokens"`
	LongContextThreshold feedInt `json:"long_context_threshold"`
	SearchContext        *struct {
		Low    *float64 `json:"search_context_size_low"`
		Medium *float64 `json:"search_context_size_medium"`
		High   *float64 `json:"search_context_size_high"`
	} `json:"search_context_cost_per_query"`

	SupportsFunctionCalling         *bool `json:"supports_function_calling"`
	SupportsParallelFunctionCalling *bool `json:"supports_parallel_function_calling"`
	SupportsToolChoice              *bool `json:"supports_tool_choice"`
	SupportsReasoning               *bool `json:"supports_reasoning"`
	SupportsVision                  *bool `json:"supports_vision"`
	SupportsImageInput              *bool `json:"supports_image_input"`
	SupportsAudioInput              *bool `json:"supports_audio_input"`
	SupportsAudioOutput             *bool `json:"supports_audio_output"`
	SupportsPDFInput                *bool `json:"supports_pdf_input"`
	SupportsVideoInput              *bool `json:"supports_video_input"`
	SupportsPromptCaching           *bool `json:"supports_prompt_caching"`
	SupportsResponseSchema          *bool `json:"supports_response_schema"`
	SupportsSystemMessages          *bool `json:"supports_system_messages"`
	SupportsNativeStreaming         *bool `json:"supports_native_streaming"`
	SupportsWebSearch               *bool `json:"supports_web_search"`
	SupportsComputerUse             *bool `json:"supports_computer_use"`
	SupportsAssistantPrefill        *bool `json:"supports_assistant_prefill"`
	SupportsEmbeddingImageInput     *bool `json:"supports_embedding_image_input"`
	SupportsNativeStructuredOutput  *bool `json:"supports_native_structured_output"`
	SupportsToolSearch              *bool `json:"supports_tool_search"`
	SupportsCustomTools             *bool `json:"supports_custom_tools"`
	SupportsToolSchemaDefs          *bool `json:"supports_tool_schema_defs"`
	SupportsForcedToolUse           *bool `json:"supports_forced_tool_use"`
	SupportsForcedToolChoice        *bool `json:"supports_forced_tool_choice"`
	SupportsParallelToolUseConfig   *bool `json:"supports_parallel_tool_use_config"`
	SupportsCodeExecution           *bool `json:"supports_code_execution"`
	SupportsFileSearch              *bool `json:"supports_file_search"`
	SupportsURLContext              *bool `json:"supports_url_context"`
	SupportsLogprobs                *bool `json:"supports_logprobs"`
	SupportsSamplingParams          *bool `json:"supports_sampling_params"`
	SupportsServiceTier             *bool `json:"supports_service_tier"`
	SupportsAdaptiveThinking        *bool `json:"supports_adaptive_thinking"`
	SupportsReasoningWithToolCalls  *bool `json:"supports_reasoning_with_tool_calls"`

	SupportsNoneReasoningEffort    *bool `json:"supports_none_reasoning_effort"`
	SupportsMinimalReasoningEffort *bool `json:"supports_minimal_reasoning_effort"`
	SupportsLowReasoningEffort     *bool `json:"supports_low_reasoning_effort"`
	SupportsXHighReasoningEffort   *bool `json:"supports_xhigh_reasoning_effort"`
	SupportsMaxReasoningEffort     *bool `json:"supports_max_reasoning_effort"`

	IsDeprecated              *bool      `json:"is_deprecated"`
	DeprecationDate           string     `json:"deprecation_date"`
	DeprecationSource         string     `json:"deprecation_source"`
	SuccessorModel            string     `json:"successor_model"`
	SupportedEndpoints        StringList `json:"supported_endpoints"`
	SupportedModalities       StringList `json:"supported_modalities"`
	SupportedOutputModalities StringList `json:"supported_output_modalities"`
	SupportedRegions          StringList `json:"supported_regions"`
	UnsupportedFields         flagSet    `json:"unsupported_fields"`
	ReasoningEffortLevels     StringList `json:"reasoning_effort_levels"`
	DefaultReasoningEffort    string     `json:"default_reasoning_effort"`
	IsReasoningModel          *bool      `json:"is_reasoning_model"`
	AlwaysReasoning           *bool      `json:"always_reasoning"`
	ThinkingAlwaysOn          *bool      `json:"thinking_always_on"`
	MinOutputTokens           feedInt    `json:"min_output_tokens"`
	PromptCacheMinTokens      feedInt    `json:"prompt_cache_min_tokens"`
	ToolUseSystemPromptTokens feedInt    `json:"tool_use_system_prompt_tokens"`
	OutputVectorSize          feedInt    `json:"output_vector_size"`
	RPM                       feedInt    `json:"rpm"`
	TPM                       feedInt    `json:"tpm"`

	Pricing
}

func isTrue(b *bool) bool { return b != nil && *b }

func (s *SourceSchema) capabilities() kinds.Capability {
	var capability kinds.Capability
	set := func(flag *bool, bit kinds.Capability) {
		if isTrue(flag) {
			capability |= bit
		}
	}

	set(s.SupportsFunctionCalling, kinds.CapFunctionCalling)
	set(s.SupportsParallelFunctionCalling, kinds.CapParallelToolCalls)
	set(s.SupportsToolChoice, kinds.CapToolChoice)
	set(s.SupportsReasoning, kinds.CapReasoning)
	set(s.SupportsVision, kinds.CapVision)
	set(s.SupportsImageInput, kinds.CapImageInput)
	set(s.SupportsAudioInput, kinds.CapAudioInput)
	set(s.SupportsAudioOutput, kinds.CapAudioOutput)
	set(s.SupportsPDFInput, kinds.CapPDFInput)
	set(s.SupportsVideoInput, kinds.CapVideoInput)
	set(s.SupportsPromptCaching, kinds.CapPromptCaching)
	set(s.SupportsResponseSchema, kinds.CapResponseSchema)
	set(s.SupportsSystemMessages, kinds.CapSystemMessages)
	set(s.SupportsNativeStreaming, kinds.CapStreaming)
	set(s.SupportsWebSearch, kinds.CapWebSearch)
	set(s.SupportsComputerUse, kinds.CapComputerUse)
	set(s.SupportsAssistantPrefill, kinds.CapAssistantPrefill)
	set(s.SupportsEmbeddingImageInput, kinds.CapEmbeddingImageInput)
	set(s.SupportsNativeStructuredOutput, kinds.CapNativeStructuredOutput)
	set(s.SupportsToolSearch, kinds.CapToolSearch)
	set(s.SupportsCustomTools, kinds.CapCustomTools)
	set(s.SupportsToolSchemaDefs, kinds.CapToolSchemaDefs)
	set(s.SupportsForcedToolUse, kinds.CapForcedToolChoice)
	set(s.SupportsForcedToolChoice, kinds.CapForcedToolChoice)
	set(s.SupportsParallelToolUseConfig, kinds.CapParallelToolUseConfig)
	set(s.SupportsCodeExecution, kinds.CapCodeExecution)
	set(s.SupportsFileSearch, kinds.CapFileSearch)
	set(s.SupportsURLContext, kinds.CapURLContext)
	set(s.SupportsLogprobs, kinds.CapLogprobs)
	set(s.SupportsSamplingParams, kinds.CapSamplingParams)
	set(s.SupportsServiceTier, kinds.CapServiceTier)
	set(s.SupportsAdaptiveThinking, kinds.CapAdaptiveThinking)
	set(s.SupportsReasoningWithToolCalls, kinds.CapReasoningWithToolCalls)
	return capability
}

// reasoningLevels merges reasoning_effort_levels with the supports_<level>_reasoning_effort flags.
func (s *SourceSchema) reasoningLevels() []string {
	have := make(map[string]bool, len(reasoningLevelOrder))
	for _, level := range s.ReasoningEffortLevels {
		have[strings.ToLower(strings.TrimSpace(level))] = true
	}
	for level, flag := range map[string]*bool{
		"none": s.SupportsNoneReasoningEffort, "minimal": s.SupportsMinimalReasoningEffort,
		"low": s.SupportsLowReasoningEffort, "xhigh": s.SupportsXHighReasoningEffort, "max": s.SupportsMaxReasoningEffort,
	} {
		if isTrue(flag) {
			have[level] = true
		}
	}
	var out []string
	for _, level := range reasoningLevelOrder {
		if have[level] {
			out = append(out, level)
			delete(have, level)
		}
	}
	var extra []string // levels the feed adds that we do not know yet
	for level := range have {
		if level != "" {
			extra = append(extra, level)
		}
	}
	sort.Strings(extra)
	return append(out, extra...)
}

// limit keeps a plausible token count and counts the ones it drops.
func (s *SourceSchema) limit(n feedInt) int32 {
	v, ok := n.limit32()
	if !ok {
		s.droppedLimits++
	}
	return v
}

func (s *SourceSchema) details() ModelDetails {
	return ModelDetails{
		AliasOf:                   s.AliasOf,
		Source:                    s.Source,
		IsDeprecated:              isTrue(s.IsDeprecated),
		DeprecationDate:           s.DeprecationDate,
		DeprecationSource:         s.DeprecationSource,
		SuccessorModel:            s.SuccessorModel,
		SupportedEndpoints:        s.SupportedEndpoints,
		SupportedModalities:       s.SupportedModalities,
		SupportedOutputModalities: s.SupportedOutputModalities,
		SupportedRegions:          s.SupportedRegions,
		UnsupportedParams:         s.UnsupportedFields,
		ReasoningEffortLevels:     s.reasoningLevels(),
		DefaultReasoningEffort:    s.DefaultReasoningEffort,
		IsReasoningModel:          isTrue(s.IsReasoningModel),
		ThinkingAlwaysOn:          isTrue(s.ThinkingAlwaysOn) || isTrue(s.AlwaysReasoning),
		MinOutputTokens:           s.limit(s.MinOutputTokens),
		PromptCacheMinTokens:      s.limit(s.PromptCacheMinTokens),
		ToolUseSystemPromptTokens: s.limit(s.ToolUseSystemPromptTokens),
		OutputVectorSize:          s.limit(s.OutputVectorSize),
		RPM:                       max(int64(s.RPM), 0),
		TPM:                       max(int64(s.TPM), 0),
	}
}

func (s *SourceSchema) UnmarshalJSON(data []byte) error {
	err := s.decodeEntry(data)
	if err == nil || errors.Is(err, errControlRow) {
		return err
	}
	return &invalidEntryError{err: err}
}

func (s *SourceSchema) decodeEntry(data []byte) error {
	type Alias SourceSchema
	var aux Alias
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(&aux); err != nil {
		return fmt.Errorf("decode : %w", err)
	}
	aux.raw = append(json.RawMessage(nil), data...)

	// An alias row (azure/gpt-terra-latest -> azure/gpt-6.1-terra) has no mode of its own; the parser
	// resolves it once every row is read.
	if strings.TrimSpace(aux.Mode) == "" {
		if strings.TrimSpace(aux.AliasOf) != "" {
			*s = SourceSchema(aux)
			return nil
		}
		return errControlRow
	}

	modeltype := kinds.ParseModelType(aux.Mode)
	if modeltype == kinds.ModelTypeUnknown {
		return fmt.Errorf("%w: unknown mode %q", errControlRow, aux.Mode)
	}
	aux.diffracModelType = modeltype
	if raw := strings.TrimSpace(aux.Provider); raw != "" {
		aux.diffractProvider = foldProvider(raw)
	}

	if aux.SearchContext != nil {
		aux.SearchContextCostPerQueryHigh = aux.SearchContext.High
		aux.SearchContextCostPerQueryLow = aux.SearchContext.Low
		aux.SearchContextCostPerQueryMedium = aux.SearchContext.Medium
	}
	if modeltype == kinds.ModelTypeImageGeneration || modeltype == kinds.ModelTypeImageEdit {
		var fields map[string]json.RawMessage
		if json.Unmarshal(data, &fields) == nil {
			aux.ImagePriceGrid = parseImagePriceGrid(fields)
		}
	}
	temp := SourceSchema(aux)
	temp.diffractCapabilities = temp.capabilities()
	*s = temp
	return nil
}

func (s *SourceSchema) isAlias() bool {
	return s.diffracModelType == kinds.ModelTypeUnknown && s.AliasOf != ""
}

type CatalogSource struct {
	URL              string
	ModelsCatalog    []ModelMetadata
	PricingCatalog   []PricingVariant
	TotalModels      int
	TotalUnknown     int      // control rows and modes we do not model
	TotalInvalid     int      // entries skipped: a bad value, no provider, an empty name, a broken alias
	InvalidExamples  []string // the first skipped keys, for the sync report
	TotalAliases     int      // alias names resolved to their target
	TotalFolded      int      // rows dropped because another row has the same provider, model, mode and selectors
	TotalSourceCount int
	DroppedLimits    int // token limits dropped as implausible (the entry is kept)
	Digest           string
}

func (c *CatalogSource) skip(key string, reason error) {
	c.TotalInvalid++
	if len(c.InvalidExamples) < maxInvalidExamples {
		c.InvalidExamples = append(c.InvalidExamples, key)
	}
	logging.For("catalog").Warn("catalog feed entry skipped", zap.String("model", key), zap.Error(reason))
}

func (c *CatalogSource) Fetch(ctx context.Context, client *http.Client) (*[]ModelMetadata, *[]PricingVariant, error) {
	url := c.URL
	if url == "" {
		url = pricingURL
	}

	if client == nil {
		client = http.DefaultClient
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("build request for %s: %w", url, err)
	}

	response, err := client.Do(request)
	if err != nil {
		return nil, nil, fmt.Errorf("fetch %s: %w", url, err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, nil, fmt.Errorf("fetch %s: status %s", url, response.Status)
	}

	limited := io.LimitReader(response.Body, maxFeedInBytes+1)
	hasher := sha256.New()
	counter := &countingReader{reader: io.TeeReader(limited, hasher)}

	parsedSchema, err := c.modelParser(counter)

	if counter.count > maxFeedInBytes {
		return nil, nil, fmt.Errorf("%s exceeds %d bytes", url, maxFeedInBytes)
	}
	if err != nil {
		return nil, nil, err
	}

	c.Digest = hex.EncodeToString(hasher.Sum(nil))
	c.build(parsedSchema)
	return &c.ModelsCatalog, &c.PricingCatalog, nil
}

type countingReader struct {
	reader io.Reader
	count  int64
}

func (r *countingReader) Read(p []byte) (int, error) {
	n, err := r.reader.Read(p)
	r.count += int64(n)
	return n, err
}

// foldKey is the identity of a stored price: two feed rows with the same one describe the same price.
type foldKey struct {
	catalog  kinds.CatalogKey
	selector string
}

// exactProvider reports whether the row's own provider field already is the provider it is stored under
// (azure, not azure_text). Such a row wins a fold, as in Bifrost's resolvePricingRows.
func (s *SourceSchema) exactProvider() bool {
	return strings.TrimSpace(s.Provider) == string(s.diffractProvider)
}

func (c *CatalogSource) build(rows []SourceSchema) {
	// Deterministic order: the same feed always gives the same catalog.
	sort.Slice(rows, func(i, j int) bool { return rows[i].diffractRawKey < rows[j].diffractRawKey })

	winners := make(map[foldKey]int, len(rows))
	for i := range rows {
		row := &rows[i]
		key := foldKey{catalog: kinds.CatalogKey{Provider: row.diffractProvider, ModelName: row.diffractModelName, ModelType: row.diffracModelType}, selector: row.diffractSelectorSet.CanonicalKey()}
		cur, taken := winners[key]
		if !taken {
			winners[key] = i
			continue
		}
		c.TotalFolded++
		if row.exactProvider() && !rows[cur].exactProvider() {
			winners[key] = i // rows are in key order, so a tie keeps the smaller key
		}
	}
	kept := make([]bool, len(rows))
	for _, i := range winners {
		kept[i] = true
	}

	c.ModelsCatalog = make([]ModelMetadata, 0, len(winners))
	c.PricingCatalog = make([]PricingVariant, 0, len(winners))
	modelAt := make(map[kinds.CatalogKey]int, len(winners))
	modelFromBase := make(map[kinds.CatalogKey]bool, len(winners))

	for i := range rows {
		if !kept[i] {
			continue
		}
		row := &rows[i]
		catalogKey := kinds.CatalogKey{Provider: row.diffractProvider, ModelName: row.diffractModelName, ModelType: row.diffracModelType}

		// One model per catalog key; the metadata comes from the base row (no selectors) when there is one.
		isBase := row.diffractSelectorSet.IsEmpty()
		if at, exists := modelAt[catalogKey]; !exists || (isBase && !modelFromBase[catalogKey]) {
			md := c.metadataFor(row)
			if exists {
				c.ModelsCatalog[at] = md
			} else {
				modelAt[catalogKey] = len(c.ModelsCatalog)
				c.ModelsCatalog = append(c.ModelsCatalog, md)
			}
			modelFromBase[catalogKey] = isBase
		}

		c.PricingCatalog = append(c.PricingCatalog, PricingVariant{
			RawKey:    row.diffractRawKey,
			Provider:  row.diffractProvider,
			ModelName: row.diffractModelName,
			ModelType: row.diffracModelType,
			Selectors: row.diffractSelectorSet,
			Pricing:   row.Pricing,
			Raw:       row.raw,
		})
	}

	c.TotalModels = len(c.ModelsCatalog)
}

func (c *CatalogSource) metadataFor(row *SourceSchema) ModelMetadata {
	before := row.droppedLimits
	maxInput, maxOutput := row.limit(row.MaxInputTokens), row.limit(row.MaxOutputTokens)
	maxTokens, threshold := row.limit(row.MaxTokens), row.limit(row.LongContextThreshold)
	// The context window is the input limit. max_tokens is an older field that often means the output
	// limit; it is used only when max_input_tokens is missing.
	window := maxInput
	if window == 0 {
		window = maxTokens
	}
	details := row.details()
	c.DroppedLimits += row.droppedLimits - before
	if row.droppedLimits > before {
		logging.For("catalog").Warn("catalog feed limit dropped as implausible", zap.String("model", row.diffractRawKey))
	}
	return ModelMetadata{
		Provider:   row.diffractProvider,
		ModelType:  row.diffracModelType,
		ModelName:  row.diffractModelName,
		BaseModel:  row.BaseModel,
		Capability: row.diffractCapabilities,
		Limits: ModelLimits{
			ContextWindow:        window,
			MaxInputTokens:       maxInput,
			MaxOutputTokens:      maxOutput,
			LongContextThreshold: threshold,
		},
		Details:      details,
		SourceRawKey: row.diffractRawKey,
	}
}

// providerFor is the entry's folded provider, or the key's first segment when the field is missing
// (elevenlabs/scribe_v2_medical has no provider field).
func providerFor(schema *SourceSchema, rawKey string) (kinds.Provider, bool) {
	if schema.diffractProvider != "" {
		return schema.diffractProvider, true
	}
	if prefix, _, found := strings.Cut(rawKey, "/"); found && strings.TrimSpace(prefix) != "" {
		return foldProvider(prefix), true
	}
	return "", false
}

func foldProvider(raw string) kinds.Provider {
	if folded, ok := providerAliases[raw]; ok {
		return folded
	}
	return kinds.Provider(raw)
}

// splitKey turns a feed key into the model name and its selectors (image size, steps, quality, region).
func splitKey(schema *SourceSchema, rawModelKey string) (string, SelectorSet, error) {
	parts := strings.Split(rawModelKey, "/")
	if len(parts) > 1 && (parts[0] == schema.Provider || parts[0] == string(schema.diffractProvider)) {
		parts = parts[1:]
	}

	values := make(map[string]string, 4)
	if len(parts) > 1 && regionSegment.MatchString(parts[0]) {
		values["region"] = parts[0]
		parts = parts[1:]
	}

	consumed := false
	if schema.diffracModelType == kinds.ModelTypeImageGeneration {
	walk:
		for len(parts) > 1 {
			head := parts[0]
			switch {
			case sizeMarker.MatchString(head):
				if _, exists := values["size"]; exists {
					return "", SelectorSet{}, fmt.Errorf("duplicate size in %q", rawModelKey)
				}
				match := sizeMarker.FindStringSubmatch(head)
				values["size"] = match[1] + "x" + match[2]

			case stepsMarker.MatchString(head):
				if _, exists := values["steps"]; exists {
					return "", SelectorSet{}, fmt.Errorf("duplicate steps in %q", rawModelKey)
				}
				values["steps"] = stepsMarker.FindStringSubmatch(head)[1]

			case isQualityMarker(parts):
				if _, exists := values["quality"]; exists {
					return "", SelectorSet{}, fmt.Errorf("duplicate quality in %q", rawModelKey)
				}
				values["quality"] = head

			default:
				break walk
			}
			parts = parts[1:]
			consumed = true
		}
	}
	if consumed && len(parts) >= 2 && parts[0] == string(schema.diffractProvider) {
		parts = parts[1:]
	}
	modelName := strings.Join(parts, "/")
	if modelName == "" {
		return "", SelectorSet{}, fmt.Errorf("empty model name in %q", rawModelKey)
	}
	selectors, err := NewSelectorSet(values)
	if err != nil {
		return "", SelectorSet{}, fmt.Errorf("selectors for %q: %w", rawModelKey, err)
	}
	return modelName, selectors, nil
}

func (c *CatalogSource) modelParser(data io.Reader) ([]SourceSchema, error) {
	dec := json.NewDecoder(data)
	dec.UseNumber()

	if _, err := dec.Token(); err != nil {
		return nil, fmt.Errorf("failed to read start object wrapper: %w", err)
	}

	results := make([]SourceSchema, 0)
	byKey := make(map[string]int)
	var aliases []SourceSchema
	for dec.More() {
		keyToken, err := dec.Token()
		if err != nil {
			return nil, fmt.Errorf("failed to read map key token: %w", err)
		}

		rawModelKey, ok := keyToken.(string)
		if !ok {
			return nil, fmt.Errorf("expected a string map key, got %T", keyToken)
		}
		c.TotalSourceCount++

		var schema SourceSchema
		if err := dec.Decode(&schema); err != nil {
			if errors.Is(err, errControlRow) {
				c.TotalUnknown++
				continue
			}
			// One bad entry in an external feed must not stop the sync or the first boot: the decoder
			// has already consumed it. A broken stream (syntax, a read error) still fails the sync.
			var bad *invalidEntryError
			if !errors.As(err, &bad) {
				return nil, fmt.Errorf("failed parsing structural entity for %s: %w", rawModelKey, err)
			}
			c.skip(rawModelKey, err)
			continue
		}
		schema.diffractRawKey = rawModelKey
		if schema.isAlias() {
			aliases = append(aliases, schema)
			continue
		}

		provider, ok := providerFor(&schema, rawModelKey)
		if !ok {
			c.skip(rawModelKey, errors.New("no provider in the entry or the key"))
			continue
		}
		schema.diffractProvider = provider

		modelName, selectors, err := splitKey(&schema, rawModelKey)
		if err != nil {
			c.skip(rawModelKey, err)
			continue
		}
		schema.diffractSelectorSet = selectors
		schema.diffractModelName = modelName
		byKey[rawModelKey] = len(results)
		results = append(results, schema)
	}

	if _, err := dec.Token(); err != nil {
		return nil, fmt.Errorf("failed to clear closing object token: %w", err)
	}
	return c.resolveAliases(results, byKey, aliases), nil
}

// lookupAliasTarget finds the alias target's row. The feed sometimes names the target under another
// spelling of the same provider (azure/claude-fable-latest -> azure_ai/claude-fable-5-2, a row keyed
// azure/claude-fable-5-2), so after the exact key it tries the alias's own prefix, then the bare name.
func lookupAliasTarget(byKey map[string]int, aliasKey, target string) (int, bool) {
	if idx, ok := byKey[target]; ok {
		return idx, true
	}
	_, model, hasPrefix := strings.Cut(target, "/")
	if !hasPrefix {
		model = target
	}
	if aliasPrefix, _, ok := strings.Cut(aliasKey, "/"); ok {
		if idx, ok := byKey[aliasPrefix+"/"+model]; ok {
			return idx, true
		}
	}
	idx, ok := byKey[model]
	return idx, ok
}

// resolveAliases adds each alias as a model of its own that carries its target's metadata and prices.
func (c *CatalogSource) resolveAliases(results []SourceSchema, byKey map[string]int, aliases []SourceSchema) []SourceSchema {
	aliasTarget := make(map[string]string, len(aliases))
	for i := range aliases {
		aliasTarget[aliases[i].diffractRawKey] = strings.TrimSpace(aliases[i].AliasOf)
	}
	for i := range aliases {
		alias := &aliases[i]
		target := aliasTarget[alias.diffractRawKey]
		for hop := 0; hop < maxAliasHops; hop++ {
			next, isAlias := aliasTarget[target]
			if !isAlias {
				break
			}
			target = next
		}
		idx, found := lookupAliasTarget(byKey, alias.diffractRawKey, target)
		if !found {
			c.skip(alias.diffractRawKey, fmt.Errorf("alias target %q is not a model in the feed", alias.AliasOf))
			continue
		}
		row := results[idx] // a copy: the alias gets its own name, key and raw entry
		row.diffractRawKey = alias.diffractRawKey
		row.raw = alias.raw
		row.AliasOf = results[idx].diffractRawKey // the row it resolved to, under its stored spelling
		if alias.BaseModel != "" {
			row.BaseModel = alias.BaseModel
		}
		name, _, err := splitKey(&row, alias.diffractRawKey)
		if err != nil {
			c.skip(alias.diffractRawKey, err)
			continue
		}
		row.diffractModelName = name
		byKey[alias.diffractRawKey] = len(results)
		results = append(results, row)
		c.TotalAliases++
	}
	return results
}
