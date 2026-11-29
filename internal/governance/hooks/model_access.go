package hooks

import (
	"strings"

	"go.uber.org/zap"

	"diffractllm/internal/core/errs"
	"diffractllm/internal/core/kinds"
	"diffractllm/internal/core/reqctx"
	"diffractllm/internal/governance/vkey"
	"diffractllm/internal/logging"
)

type ModelLookup interface {
	Ready() bool
	HasModel(provider kinds.Provider, modelName string) bool
}

type ModelAccessHook struct {
	catalog ModelLookup
	logger  *zap.Logger
}

func NewModelAccessHook(catalog ModelLookup) *ModelAccessHook {
	return &ModelAccessHook{
		catalog: catalog,
		logger:  logging.For("governance"),
	}
}

func (hook *ModelAccessHook) catalogReady() bool {
	return hook.catalog != nil && hook.catalog.Ready()
}

func (hook *ModelAccessHook) modelInCatalog(virtualKey *vkey.VirtualKey, modelName string) bool {
	for _, config := range virtualKey.ProviderConfigs {
		probe := kinds.CatalogKey{Provider: config.Provider, ModelName: modelName}
		if config.IsModelAllowed(probe) && hook.catalog.HasModel(config.Provider, modelName) {
			return true
		}
	}
	return false
}

func (hook *ModelAccessHook) Name() string {
	return "model-access"
}

func (hook *ModelAccessHook) Execute(rctx *reqctx.DiffractLLMContext) *errs.DiffractLLMError {
	virtualKey := rctx.VirtualKeyPolicy
	if virtualKey == nil {
		hook.logger.Debug("model access rejected", zap.String("reason", "virtual key policy missing"))
		return errs.NewAuthFailed("virtual key policy is missing")
	}

	if !rctx.RequestKind.RequiresModel() {
		return nil
	}

	requested := strings.TrimSpace(rctx.RequestedModel)
	if requested == "" {
		hook.logger.Debug("model access rejected", zap.String("virtual_key_id", rctx.VirtualKeyID), zap.String("reason", "model missing"))
		return errs.NewMissingParameter("model")
	}

	if providerName, modelName := kinds.ParseModelString(requested); providerName != "" {
		config := virtualKey.ProviderConfig(providerName)
		if config == nil {
			hook.logger.Debug("model access rejected", zap.String("virtual_key_id", rctx.VirtualKeyID), zap.String("provider", string(providerName)), zap.String("reason", "provider is not configured on this key"))
			return errs.NewForbidden("provider " + string(providerName) + " is not permitted for this key")
		}
		requestedKey := kinds.CatalogKey{Provider: config.Provider, ModelName: modelName, ModelType: rctx.RequestKind.ModelType()}
		if !config.IsModelAllowed(requestedKey) {
			hook.logger.Debug("model access rejected", zap.String("virtual_key_id", rctx.VirtualKeyID), zap.String("provider", string(providerName)), zap.String("model", modelName), zap.String("reason", "model not permitted on requested provider"))
			return errs.NewForbidden("requested provider/model is not permitted")
		}
		if hook.catalogReady() && !hook.catalog.HasModel(config.Provider, modelName) {
			hook.logger.Debug("model access rejected", zap.String("virtual_key_id", rctx.VirtualKeyID), zap.String("provider", string(providerName)), zap.String("model", modelName), zap.String("reason", "model is not in the catalog"))
			return errs.NewInvalidParameter("model", "unknown model "+requestedKey.SlashKey())
		}

		rctx.Modelkey = requestedKey
		hook.logger.Debug("model access allowed", zap.String("virtual_key_id", rctx.VirtualKeyID), zap.String("provider", string(providerName)), zap.String("model", modelName))
		return nil
	}

	requestedKey := kinds.CatalogKey{ModelName: requested, ModelType: rctx.RequestKind.ModelType()}
	if virtualKey.IsModelKeyAllowed(requestedKey) {
		if hook.catalogReady() && !hook.modelInCatalog(virtualKey, requested) {
			hook.logger.Debug("model access rejected", zap.String("virtual_key_id", rctx.VirtualKeyID), zap.String("model", requested), zap.String("reason", "model is not in the catalog for any permitted provider"))
			return errs.NewInvalidParameter("model", "unknown model "+requested)
		}
		rctx.Modelkey = requestedKey
		hook.logger.Debug("model access allowed", zap.String("virtual_key_id", rctx.VirtualKeyID), zap.String("model", requested))
		return nil
	}

	hook.logger.Debug("model access rejected", zap.String("virtual_key_id", rctx.VirtualKeyID), zap.String("model", requested), zap.String("reason", "model not permitted"))
	return errs.NewForbidden("requested model is not permitted")
}
