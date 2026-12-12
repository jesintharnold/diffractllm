package errs

import (
	"fmt"
	"net/http"
)

func NewNoHealthyBackends(backendName string) *DiffractLLMError {
	return &DiffractLLMError{
		ErrorCategory: ErrorCategoryGateway,
		Code:          CodeNoHealthyBackends,
		Message:       fmt.Sprintf("No healthy instances available for backend '%s'", backendName),
		Type:          "gateway_error",
		StatusCode:    http.StatusServiceUnavailable,
		Component:     "loadbalancer",
		Backend:       backendName,
	}
}

func NewRouteNotFound(path, method string) *DiffractLLMError {
	return &DiffractLLMError{
		ErrorCategory: ErrorCategoryGateway,
		Code:          CodeRouteNotFound,
		Message:       fmt.Sprintf("No route found for %s %s", method, path),
		Type:          "gateway_error",
		StatusCode:    http.StatusNotFound,
		Component:     "routeengine",
		Details: map[string]interface{}{
			"path":   path,
			"method": method,
		},
	}
}

func NewRouteTableEmpty() *DiffractLLMError {
	return &DiffractLLMError{
		ErrorCategory: ErrorCategoryGateway,
		Code:          CodeRouteTableEmpty,
		Message:       "Routing table is not initialized",
		Type:          "gateway_error",
		StatusCode:    http.StatusServiceUnavailable,
		Component:     "routeengine",
		Details: map[string]interface{}{
			"internal_detail": "Check if policy.yaml is loaded correctly",
		},
	}
}

func NewConfigValidationError(message string, cause error) *DiffractLLMError {
	return &DiffractLLMError{
		ErrorCategory: ErrorCategoryGateway,
		Code:          CodeConfigValidation,
		Message:       "Configuration validation failed",
		Type:          "gateway_error",
		StatusCode:    http.StatusInternalServerError,
		Component:     "configmanager",
		Internal:      cause,
		Details: map[string]interface{}{
			"internal_detail": message,
		},
	}
}

func NewConfigReloadError(message string, cause error) *DiffractLLMError {
	return &DiffractLLMError{
		ErrorCategory: ErrorCategoryGateway,
		Code:          CodeConfigReload,
		Message:       "Failed to reload configuration",
		Type:          "gateway_error",
		StatusCode:    http.StatusInternalServerError,
		Component:     "configmanager",
		Internal:      cause,
		Details: map[string]interface{}{
			"internal_detail": message,
		},
	}
}

func NewProxyError(message string, cause error) *DiffractLLMError {
	return &DiffractLLMError{
		ErrorCategory: ErrorCategoryGateway,
		Code:          CodeProxyError,
		Message:       "Proxy error occurred",
		Type:          "gateway_error",
		StatusCode:    http.StatusBadGateway,
		Component:     "reverseproxy",
		Internal:      cause,
		Details: map[string]interface{}{
			"internal_detail": message,
		},
	}
}

func NewInternalError(component, message string, cause error) *DiffractLLMError {
	return &DiffractLLMError{
		ErrorCategory: ErrorCategoryGateway,
		Code:          CodeInternalError,
		Message:       "Internal server error",
		Type:          "gateway_error",
		StatusCode:    http.StatusInternalServerError,
		Component:     component,
		Internal:      cause,
		Details: map[string]interface{}{
			"internal_detail": message,
		},
	}
}

func NewUpstreamTimeout(provider, backendURL string, cause error) *DiffractLLMError {
	return &DiffractLLMError{
		ErrorCategory: ErrorCategoryProvider,
		Code:          CodeUpstreamTimeout,
		Message:       fmt.Sprintf("Request to %s timed out", provider),
		Type:          "provider_error",
		StatusCode:    http.StatusGatewayTimeout,
		Component:     "provider",
		Provider:      provider,
		BackendURL:    backendURL,
		Internal:      cause,
		Details: map[string]interface{}{
			"internal_detail": fmt.Sprintf("Backend %s did not respond in time", backendURL),
		},
	}
}

func NewUpstreamError(provider, backendURL string, statusCode int, message string, cause error) *DiffractLLMError {
	return &DiffractLLMError{
		ErrorCategory: ErrorCategoryProvider,
		Code:          CodeUpstreamError,
		Message:       fmt.Sprintf("Provider %s returned an error", provider),
		Type:          "provider_error",
		StatusCode:    statusCode,
		Component:     "provider",
		Provider:      provider,
		BackendURL:    backendURL,
		Internal:      cause,
		Details: map[string]interface{}{
			"internal_detail": message,
		},
	}
}

func NewUpstreamAuth(provider, backendURL, message string) *DiffractLLMError {
	return &DiffractLLMError{
		ErrorCategory: ErrorCategoryProvider,
		Code:          CodeUpstreamAuth,
		Message:       fmt.Sprintf("Authentication failed with %s", provider),
		Type:          "provider_error",
		StatusCode:    http.StatusBadGateway,
		Component:     "provider",
		Provider:      provider,
		BackendURL:    backendURL,
		Details: map[string]interface{}{
			"internal_detail": message,
		},
	}
}

func NewUpstreamRateLimit(provider, backendURL string, retryAfter int) *DiffractLLMError {
	return &DiffractLLMError{
		ErrorCategory: ErrorCategoryProvider,
		Code:          CodeUpstreamRateLimit,
		Message:       fmt.Sprintf("Rate limit exceeded on %s", provider),
		Type:          "provider_error",
		StatusCode:    http.StatusTooManyRequests,
		Component:     "provider",
		Provider:      provider,
		BackendURL:    backendURL,
		RetryAfter:    retryAfter,
	}
}

// NewClientCancelled is returned when the client disconnected; nothing is billed unless the provider already reported usage.
func NewClientCancelled(stage string) *DiffractLLMError {
	return &DiffractLLMError{
		ErrorCategory: ErrorCategoryClient,
		Code:          CodeClientCancelled,
		Message:       "Request cancelled: client disconnected",
		Type:          "request_cancelled",
		StatusCode:    StatusClientClosedRequest,
		Component:     stage,
	}
}

// StatusClientClosedRequest is nginx's 499: the client closed the connection before the response finished.
const StatusClientClosedRequest = 499

// NewProviderOverloaded is returned when a provider's lane is full; the request never reached the provider.
func NewProviderOverloaded(provider string, limit int) *DiffractLLMError {
	return &DiffractLLMError{
		ErrorCategory: ErrorCategoryProvider,
		Code:          CodeProviderOverloaded,
		Message:       fmt.Sprintf("%s is at its concurrency limit, retry shortly", provider),
		Type:          "provider_error",
		StatusCode:    http.StatusServiceUnavailable,
		Component:     "transport",
		Provider:      provider,
		RetryAfter:    1,
		Details:       map[string]interface{}{"max_concurrency": limit},
	}
}

func NewUpstreamUnavailable(provider, backendURL string, cause error) *DiffractLLMError {
	return &DiffractLLMError{
		ErrorCategory: ErrorCategoryProvider,
		Code:          CodeUpstreamUnavailable,
		Message:       fmt.Sprintf("Provider %s is currently unavailable", provider),
		Type:          "provider_error",
		StatusCode:    http.StatusBadGateway,
		Component:     "provider",
		Provider:      provider,
		BackendURL:    backendURL,
		Internal:      cause,
		Details: map[string]interface{}{
			"internal_detail": "Service is down or unreachable",
		},
	}
}

func NewMissingParameter(parameter string) *DiffractLLMError {
	return &DiffractLLMError{
		ErrorCategory: ErrorCategoryClient,
		Code:          CodeMissingParameter,
		Message:       fmt.Sprintf("Missing required parameter: %s", parameter),
		Type:          "invalid_request_error",
		StatusCode:    http.StatusBadRequest,
		Component:     "validator",
		Parameter:     &parameter,
	}
}

func NewInvalidParameter(parameter, reason string) *DiffractLLMError {
	return &DiffractLLMError{
		ErrorCategory: ErrorCategoryClient,
		Code:          CodeInvalidParameter,
		Message:       fmt.Sprintf("Invalid parameter '%s': %s", parameter, reason),
		Type:          "invalid_request_error",
		StatusCode:    http.StatusBadRequest,
		Component:     "validator",
		Parameter:     &parameter,
	}
}

func NewInvalidRequestBody(message string, cause error) *DiffractLLMError {
	return &DiffractLLMError{
		ErrorCategory: ErrorCategoryClient,
		Code:          CodeInvalidRequestBody,
		Message:       "Invalid request body",
		Type:          "invalid_request_error",
		StatusCode:    http.StatusBadRequest,
		Component:     "validator",
		Internal:      cause,
		Details: map[string]interface{}{
			"internal_detail": message,
		},
	}
}

func NewAuthFailed(message string) *DiffractLLMError {
	return &DiffractLLMError{
		ErrorCategory: ErrorCategoryClient,
		Code:          CodeAuthFailed,
		Message:       "Authentication failed",
		Type:          "authentication_error",
		StatusCode:    http.StatusUnauthorized,
		Component:     "auth",
		Details: map[string]interface{}{
			"internal_detail": message,
		},
	}
}

func NewForbidden(message string) *DiffractLLMError {
	return &DiffractLLMError{
		ErrorCategory: ErrorCategoryClient,
		Code:          CodeForbidden,
		Message:       "Access forbidden",
		Type:          "permission_error",
		StatusCode:    http.StatusForbidden,
		Component:     "auth",
		Details: map[string]interface{}{
			"internal_detail": message,
		},
	}
}

func NewInvalidBudget(message string) *DiffractLLMError {
	return &DiffractLLMError{
		ErrorCategory: ErrorCategoryGateway,
		Code:          CodeInvalidBudget,
		Message:       "Budget configuration error",
		Type:          "budget_error",
		StatusCode:    http.StatusInternalServerError,
		Component:     "budget",
		Details: map[string]interface{}{
			"internal_detail": message,
		},
	}
}

func NewBudgetExceeded(message string) *DiffractLLMError {
	return &DiffractLLMError{
		ErrorCategory: ErrorCategoryClient,
		Code:          CodeBudgetExceeded,
		Message:       "Budget limit reached. Requests resume when the budget window resets.",
		Type:          "budget_error",
		StatusCode:    http.StatusBadRequest,
		Component:     "budget",
		Details: map[string]interface{}{
			"internal_detail": message,
		},
	}
}

func NewPayloadTooLarge(limit int64) *DiffractLLMError {
	return &DiffractLLMError{
		ErrorCategory: ErrorCategoryClient,
		Code:          CodeInvalidRequestBody,
		Message:       "request body exceeds max_body_size",
		Type:          "invalid_request_error",
		StatusCode:    http.StatusRequestEntityTooLarge,
		Component:     "validator",
		Details:       map[string]any{"internal_detail": fmt.Sprintf("body limit is %d bytes", limit)},
	}
}

func NewModelNotFound(id string) *DiffractLLMError {
	param := "model"
	return &DiffractLLMError{
		ErrorCategory: ErrorCategoryClient,
		Code:          CodeModelNotFound,
		Message:       fmt.Sprintf("The model `%s` does not exist or you do not have access to it.", id),
		Type:          "invalid_request_error",
		StatusCode:    http.StatusNotFound,
		Component:     "models",
		Parameter:     &param,
	}
}

func NewObjectNotFound(object, id string) *DiffractLLMError {
	return &DiffractLLMError{
		ErrorCategory: ErrorCategoryClient,
		Code:          CodeObjectNotFound,
		Message:       fmt.Sprintf("%s with id '%s' not found.", object, id),
		Type:          "invalid_request_error",
		StatusCode:    http.StatusNotFound,
		Component:     "ownership",
	}
}

func NewUnmanagedObjectID(parameter, id string) *DiffractLLMError {
	return &DiffractLLMError{
		ErrorCategory: ErrorCategoryClient,
		Code:          CodeForbidden,
		Message:       fmt.Sprintf("'%s' was not issued by this gateway, so its owner cannot be checked. Use the id the gateway returned.", id),
		Type:          "permission_error",
		StatusCode:    http.StatusForbidden,
		Component:     "ownership",
		Parameter:     &parameter,
	}
}
