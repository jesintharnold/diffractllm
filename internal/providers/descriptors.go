package providers

import (
	"diffractllm/internal/core/errs"
	"diffractllm/internal/core/kinds"
	"diffractllm/internal/core/reqctx"
)

type RouteDescriptor struct {
	SDK                kinds.Provider
	Method             string
	Path               string
	RequestKind        kinds.RequestKind
	NewRequest         func() any // nil: the route has no body (GET, DELETE)
	ToDiffract         func(req any, rctx *reqctx.DiffractLLMContext) any
	FromDiffract       func(res any) any
	FromDiffractStream func(chunk any) (event string, payload any)
	FromDiffractError  func(err *errs.DiffractLLMError) (event string, payload any)
	// FromDiffractStreamError builds the error frame inside a stream; nil uses FromDiffractError.
	FromDiffractStreamError func(err *errs.DiffractLLMError) (event string, payload any)
	StreamDone              func() (event string, payload []byte)
	AddToRoute              bool
}

func (d *RouteDescriptor) StreamError(err *errs.DiffractLLMError) (event string, payload any) {
	if d.FromDiffractStreamError != nil {
		return d.FromDiffractStreamError(err)
	}
	return d.FromDiffractError(err)
}
