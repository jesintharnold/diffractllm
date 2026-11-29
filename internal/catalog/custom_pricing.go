package catalog

import (
	"time"

	"diffractllm/internal/core/kinds"
)

func (cp CustomPricing) CustomPricingKey() kinds.CatalogKey {
	return kinds.CatalogKey{ModelName: cp.ModelName, ModelType: cp.ModelType}
}

type CustomPricing struct {
	ID        string          `json:"id,omitempty"`
	Name      string          `json:"name"`
	ModelName string          `json:"model_name"`
	ModelType kinds.ModelType `json:"model_type"`

	Pricing Pricing `json:"pricing"`

	ScopeType         ScopeType       `json:"scope_type"`
	ScopeVirtualkeyID *string         `json:"scope_virtual_key_id,omitempty"`
	ScopeProvider     *kinds.Provider `json:"scope_provider,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CustomScopePricing struct {
	Global     *CustomPricing
	Provider   map[kinds.Provider]*CustomPricing
	VirtualKey map[string]*CustomPricing
}

type CustomPricingRequest struct {
	Name      string `json:"name"       binding:"required"`
	ModelName string `json:"model_name" binding:"required"`
	ModelType string `json:"model_type" binding:"required"`

	Pricing Pricing `json:"pricing"`

	ScopeType         ScopeType       `json:"scope_type"             binding:"required,oneof=global provider virtualkey"`
	ScopeVirtualkeyID *string         `json:"scope_virtual_key_id,omitempty"`
	ScopeProvider     *kinds.Provider `json:"scope_provider,omitempty"`
}

type CustomPricingResponse struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	ModelName string `json:"model_name"`
	ModelType string `json:"model_type"`

	Pricing Pricing `json:"pricing"`

	ScopeType         ScopeType       `json:"scope_type"`
	ScopeVirtualkeyID *string         `json:"scope_virtual_key_id,omitempty"`
	ScopeProvider     *kinds.Provider `json:"scope_provider,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ScopeType string

const (
	ScopeGlobal     ScopeType = "global"
	ScopeProvider   ScopeType = "provider"
	ScopeVirtualKey ScopeType = "virtualkey"
)
