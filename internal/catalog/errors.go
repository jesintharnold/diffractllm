package catalog

import (
	"fmt"
	"net/http"

	"diffractllm/internal/core/errs"
	"diffractllm/internal/core/kinds"
)

func NewUnpricedModel(key kinds.CatalogKey) *errs.DiffractLLMError {
	return &errs.DiffractLLMError{
		ErrorCategory: errs.ErrorCategoryClient,
		Code:          errs.CodeInvalidRequestBody,
		Message:       "model has no pricing configured",
		Type:          "invalid_request_error",
		StatusCode:    http.StatusBadRequest,
		Component:     "pricing",
		Details:       map[string]any{"model": key.SlashKey()},
	}
}

func NewEndpointNotSupported(key kinds.CatalogKey, endpoint string) *errs.DiffractLLMError {
	return errs.NewInvalidParameter("model",
		fmt.Sprintf("model %s does not support %s; use /v1/chat/completions", key.SlashKey(), endpoint))
}
