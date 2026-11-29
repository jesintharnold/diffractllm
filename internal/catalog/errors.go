package catalog

import (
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
