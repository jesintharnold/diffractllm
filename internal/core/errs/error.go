package errs

import (
	"encoding/json"
	"fmt"

	"github.com/bytedance/sonic"
)

type ErrorCategory string

const (
	ErrorCategoryClient   ErrorCategory = "client_error"
	ErrorCategoryGateway  ErrorCategory = "gateway_error"
	ErrorCategoryProvider ErrorCategory = "provider_error"
)

type ErrorCode string

const (
	CodeNoHealthyBackends ErrorCode = "no_healthy_backends"
	CodeRouteNotFound     ErrorCode = "route_not_found"
	CodeRouteTableEmpty   ErrorCode = "route_table_empty"
	CodeConfigValidation  ErrorCode = "config_validation_failed"
	CodeConfigReload      ErrorCode = "config_reload_failed"
	CodeProxyError        ErrorCode = "proxy_error"
	CodeInternalError     ErrorCode = "internal_error"

	CodeUpstreamTimeout     ErrorCode = "upstream_timeout"
	CodeUpstreamError       ErrorCode = "upstream_error"
	CodeUpstreamAuth        ErrorCode = "upstream_auth_error"
	CodeUpstreamRateLimit   ErrorCode = "upstream_rate_limit"
	CodeUpstreamUnavailable ErrorCode = "upstream_unavailable"
	CodeProviderOverloaded  ErrorCode = "provider_overloaded"
	CodeClientCancelled     ErrorCode = "client_cancelled"

	CodeMissingParameter   ErrorCode = "missing_parameter"
	CodeInvalidParameter   ErrorCode = "invalid_parameter"
	CodeInvalidRequestBody ErrorCode = "invalid_request_body"
	CodeAuthFailed         ErrorCode = "auth_failed"
	CodeForbidden          ErrorCode = "forbidden"
	CodeBudgetExceeded     ErrorCode = "budget_exceeded"
	CodeInvalidBudget      ErrorCode = "invalid_budget"
	CodeModelNotFound      ErrorCode = "model_not_found"
	CodeObjectNotFound     ErrorCode = "not_found"
)

type ExtraDetails map[string]interface{}

type DiffractLLMError struct {
	ErrorCategory       ErrorCategory   `json:"error_category"`
	Code                ErrorCode       `json:"error_code"`
	Internal            error           `json:"-"`
	StatusCode          int             `json:"-"`
	Message             string          `json:"message"`
	Type                string          `json:"type"`
	Component           string          `json:"component,omitempty"`
	Provider            string          `json:"provider,omitempty"`
	Backend             string          `json:"backend,omitempty"`
	BackendURL          string          `json:"backend_url,omitempty"`
	RequestID           string          `json:"request_id,omitempty"`
	Parameter           *string         `json:"parameter,omitempty"`
	Details             ExtraDetails    `json:"extra_details,omitempty"`
	RetryAfter          int             `json:"retry_after,omitempty"`
	ProviderErrorCode   string          `json:"provider_error_code,omitempty"`
	ProviderErrorType   string          `json:"provider_error_type,omitempty"`
	ProviderErrorDetail json.RawMessage `json:"provider_error_detail,omitempty"`
}

func (r *DiffractLLMError) Error() string {
	if r.Internal != nil {
		return fmt.Sprintf("[%s] : Status Code - [%d] Message - %s Internal - %v", r.ErrorCategory, r.StatusCode, r.Message, r.Internal)
	}
	return fmt.Sprintf("[%s] : Status Code - [%d] Message - %s", r.ErrorCategory, r.StatusCode, r.Message)
}

func (r *DiffractLLMError) IsGateway() bool {
	return r.ErrorCategory == ErrorCategoryGateway
}

func (r *DiffractLLMError) IsProvider() bool {
	return r.ErrorCategory == ErrorCategoryProvider
}

func (r *DiffractLLMError) IsClient() bool {
	return r.ErrorCategory == ErrorCategoryClient
}

func (r *DiffractLLMError) MarshalJSON() ([]byte, error) {
	type Alias DiffractLLMError
	return sonic.Marshal((*Alias)(r))
}
