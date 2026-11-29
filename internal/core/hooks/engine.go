package hooks

import (
	"time"

	"go.uber.org/zap"

	"diffractllm/internal/core/errs"
	"diffractllm/internal/core/reqctx"
)

type Hook interface {
	Name() string
	Execute(rctx *reqctx.DiffractLLMContext) *errs.DiffractLLMError
}

type HookEngine struct {
	preCallHooks      [reqctx.MaxHooks]Hook
	preProviderHooks  [reqctx.MaxHooks]Hook
	postProviderHooks [reqctx.MaxHooks]Hook
	postCallHooks     [reqctx.MaxHooks]Hook
	preCallCount      int
	preProviderCount  int
	postProviderCount int
	postCallCount     int
	logger            *zap.Logger
}

func NewHookEngine(logger *zap.Logger) *HookEngine {
	return &HookEngine{
		logger: logger.With(zap.String("component", "hooks")),
	}
}

func (he *HookEngine) Registered() int {
	return he.preCallCount + he.preProviderCount + he.postProviderCount + he.postCallCount
}

func (he *HookEngine) AddPreCallHook(hook Hook) error {
	if he.preCallCount >= reqctx.MaxHooks {
		return errs.NewInternalError("hooks", "pre-call hook limit reached", nil)
	}
	he.preCallHooks[he.preCallCount] = hook
	he.preCallCount++
	he.logger.Info("pre-call hook registered", zap.String("name", hook.Name()))
	return nil
}

func (he *HookEngine) AddPreProviderHook(hook Hook) error {
	if he.preProviderCount >= reqctx.MaxHooks {
		return errs.NewInternalError("hooks", "pre-provider hook limit reached", nil)
	}
	he.preProviderHooks[he.preProviderCount] = hook
	he.preProviderCount++
	he.logger.Info("pre-provider hook registered", zap.String("name", hook.Name()))
	return nil
}

func (he *HookEngine) AddPostProviderHook(hook Hook) error {
	if he.postProviderCount >= reqctx.MaxHooks {
		return errs.NewInternalError("hooks", "post-provider hook limit reached", nil)
	}
	he.postProviderHooks[he.postProviderCount] = hook
	he.postProviderCount++
	he.logger.Info("post-provider hook registered", zap.String("name", hook.Name()))
	return nil
}

func (he *HookEngine) AddPostCallHook(hook Hook) error {
	if he.postCallCount >= reqctx.MaxHooks {
		return errs.NewInternalError("hooks", "post-call hook limit reached", nil)
	}
	he.postCallHooks[he.postCallCount] = hook
	he.postCallCount++
	he.logger.Info("post-call hook registered", zap.String("name", hook.Name()))
	return nil
}

func (he *HookEngine) RunPreCallHooks(rctx *reqctx.DiffractLLMContext) *errs.DiffractLLMError {
	log := &rctx.HookLog

	for i := 0; i < he.preCallCount; i++ {
		hook := he.preCallHooks[i]
		start := time.Now()
		hookErr := hook.Execute(rctx)
		elapsed := time.Since(start)

		result := &log.PreCallResults[log.PreCallCount]
		result.Name = hook.Name()
		result.Duration = elapsed

		log.PreCallCount++
		log.PreCallTotal += elapsed

		if hookErr != nil {
			result.Status = reqctx.HookRejected
			result.Error = hookErr.Message
			he.logger.Warn("pre-call hook rejected", zap.String("hook", hook.Name()), zap.Duration("duration", elapsed), zap.String("error", hookErr.Message))
			return hookErr
		}
		result.Status = reqctx.HookOK
	}

	return nil
}

func (he *HookEngine) RunPreProviderHooks(rctx *reqctx.DiffractLLMContext) *errs.DiffractLLMError {
	log := &rctx.HookLog
	for i := 0; i < he.preProviderCount; i++ {
		hook := he.preProviderHooks[i]
		start := time.Now()
		hookErr := hook.Execute(rctx)
		elapsed := time.Since(start)

		result := &log.PreProviderResults[log.PreProviderCount]
		result.Name = hook.Name()
		result.Duration = elapsed

		log.PreProviderCount++
		log.PreProviderTotal += elapsed

		if hookErr != nil {
			result.Status = reqctx.HookRejected
			result.Error = hookErr.Message
			he.logger.Warn("pre-provider hook rejected", zap.String("hook", hook.Name()), zap.Duration("duration", elapsed), zap.String("error", hookErr.Message))
			return hookErr
		}
		result.Status = reqctx.HookOK
	}
	return nil
}

// Important thing here is post hooks can only log , can't response to client
func (he *HookEngine) RunPostProviderHooks(rctx *reqctx.DiffractLLMContext) {
	log := &rctx.HookLog
	for i := 0; i < he.postProviderCount; i++ {
		hook := he.postProviderHooks[i]
		start := time.Now()
		hookErr := hook.Execute(rctx)
		elapsed := time.Since(start)

		result := &log.PostProviderResults[log.PostProviderCount]
		result.Name = hook.Name()
		result.Duration = elapsed

		log.PostProviderCount++
		log.PostProviderTotal += elapsed

		if hookErr != nil {
			result.Status = reqctx.HookFailed
			result.Error = hookErr.Message
			he.logger.Error("post-provider hook failed",
				zap.String("hook", hook.Name()),
				zap.Duration("duration", elapsed),
				zap.String("error", hookErr.Message))
		} else {
			result.Status = reqctx.HookOK
		}
	}
}

func (he *HookEngine) RunPostCallHooks(rctx *reqctx.DiffractLLMContext) {
	log := &rctx.HookLog
	for i := 0; i < he.postCallCount; i++ {
		hook := he.postCallHooks[i]
		start := time.Now()
		hookErr := hook.Execute(rctx)
		elapsed := time.Since(start)

		result := &log.PostCallResults[log.PostCallCount]
		result.Name = hook.Name()
		result.Duration = elapsed

		log.PostCallCount++
		log.PostCallTotal += elapsed

		if hookErr != nil {
			result.Status = reqctx.HookFailed
			result.Error = hookErr.Message
			he.logger.Warn("post-call hook failed", zap.String("hook", hook.Name()), zap.Duration("duration", elapsed), zap.String("error", hookErr.Message))
		} else {
			result.Status = reqctx.HookOK
		}
	}
}
