package catalog

import (
	"encoding/json"
	"fmt"
	"strings"

	"diffractllm/internal/core/kinds"
)

type ModelLimits struct {
	ContextWindow        int32 `json:"context_window,omitempty"`
	MaxInputTokens       int32 `json:"max_input_tokens,omitempty"`
	MaxOutputTokens      int32 `json:"max_output_tokens,omitempty"`
	LongContextThreshold int32 `json:"long_context_threshold,omitempty"`
}

type ModelMetadata struct {
	ID           string           `json:"id,omitempty"`
	Provider     kinds.Provider   `json:"provider"`
	ModelType    kinds.ModelType  `json:"model_type"`
	ModelName    string           `json:"model_name"`
	BaseModel    string           `json:"base_model,omitempty"`
	Capability   kinds.Capability `json:"-"`
	Limits       ModelLimits      `json:"limits"`
	Details      ModelDetails     `json:"details"`
	SourceRawKey string           `json:"source_raw_key,omitempty"`
}

// ModelDetails is what the feed says about a model beyond its limits and capability flags. It is
// stored as one JSON column, so a new detail needs no schema change.
type ModelDetails struct {
	AliasOf string `json:"alias_of,omitempty"`
	Source  string `json:"source,omitempty"`

	IsDeprecated      bool   `json:"is_deprecated,omitempty"`
	DeprecationDate   string `json:"deprecation_date,omitempty"`
	DeprecationSource string `json:"deprecation_source,omitempty"`
	SuccessorModel    string `json:"successor_model,omitempty"`

	SupportedEndpoints        []string `json:"supported_endpoints,omitempty"`
	SupportedModalities       []string `json:"supported_modalities,omitempty"`
	SupportedOutputModalities []string `json:"supported_output_modalities,omitempty"`
	SupportedRegions          []string `json:"supported_regions,omitempty"`
	UnsupportedParams         []string `json:"unsupported_params,omitempty"`

	ReasoningEffortLevels  []string `json:"reasoning_effort_levels,omitempty"`
	DefaultReasoningEffort string   `json:"default_reasoning_effort,omitempty"`
	IsReasoningModel       bool     `json:"is_reasoning_model,omitempty"`
	ThinkingAlwaysOn       bool     `json:"thinking_always_on,omitempty"`

	MinOutputTokens           int32 `json:"min_output_tokens,omitempty"`
	PromptCacheMinTokens      int32 `json:"prompt_cache_min_tokens,omitempty"`
	ToolUseSystemPromptTokens int32 `json:"tool_use_system_prompt_tokens,omitempty"`
	OutputVectorSize          int32 `json:"output_vector_size,omitempty"`
	RPM                       int64 `json:"rpm,omitempty"`
	TPM                       int64 `json:"tpm,omitempty"`
}

func (m ModelMetadata) CatalogKey() kinds.CatalogKey {
	return kinds.CatalogKey{Provider: m.Provider, ModelName: m.ModelName, ModelType: m.ModelType}
}

type SelectorSet struct {
	Key string `json:"key"`
}

const EmptySelectorKey = "{}"

func NewSelectorSet(values map[string]string) (SelectorSet, error) {
	if len(values) == 0 {
		return SelectorSet{Key: EmptySelectorKey}, nil
	}

	for name, value := range values {
		if strings.TrimSpace(name) == "" || strings.TrimSpace(value) == "" {
			return SelectorSet{}, fmt.Errorf("selector name and value are required")
		}
	}
	encoded, err := json.Marshal(values)
	if err != nil {
		return SelectorSet{}, fmt.Errorf("encode selector key: %w", err)
	}
	return SelectorSet{Key: string(encoded)}, nil
}

func (s SelectorSet) IsEmpty() bool { return s.CanonicalKey() == EmptySelectorKey }
func (s SelectorSet) CanonicalKey() string {
	if s.Key == "" {
		return EmptySelectorKey
	}
	return s.Key
}
