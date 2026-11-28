package dataplane

import (
	"diffractllm/internal/core"
	"diffractllm/internal/observability/logging"
	"math/rand/v2"
	"slices"
	"sync"
	"sync/atomic"

	"go.uber.org/zap"
)

type CredentialSource interface {
	Candidates(key core.CatalogKey) []*core.Credential
}

type Selector interface {
	Pick(key core.CatalogKey, creds []*core.Credential) *core.Credential
}

type SelectionEngine struct {
	providerplane    CredentialSource
	selectors        map[core.LBKind]Selector
	logger           *zap.Logger
	logWarnedLBKinds sync.Map // LB kinds already warned about; one Warn each, not one per request
}

func NewSelectionEngine(plane CredentialSource) *SelectionEngine {
	return &SelectionEngine{
		providerplane: plane,
		selectors: map[core.LBKind]Selector{
			core.LBRoundRobin: newRoundRobin(),
		},
		logger: logging.For("dataplane"),
	}
}

func (se *SelectionEngine) kind(kind core.LBKind) Selector {
	if selector, ok := se.selectors[kind]; ok {
		return selector
	}
	if _, seen := se.logWarnedLBKinds.LoadOrStore(kind, struct{}{}); !seen {
		se.logger.Warn("load balancer not implemented, using round robin", zap.String("requested", kind.String()))
	}
	return se.selectors[core.LBRoundRobin]
}

func (se *SelectionEngine) Resolve(rctx *core.DiffractLLMContext) (*core.Credential, *core.DiffractLLMError) {
	if rctx == nil || rctx.VirtualKeyID == "" || rctx.VirtualKeyPolicy == nil {
		return nil, core.NewAuthFailed("virtual key policy missing ,contact the adminstrator")
	}

	vk := rctx.VirtualKeyPolicy
	if len(vk.ProviderConfigs) == 0 {
		return nil, core.NewAuthFailed("virtual key policy provider configs are missing ,contact the adminstrator")
	}

	rkey := rctx.Modelkey
	if !rctx.RequestKind.RequiresModel() {
		// A call on a stored response has no model; only the credential that stored it can serve it.
		if rctx.RequestedCredentialID == "" {
			return nil, core.NewMissingParameter(core.HeaderCredentialID)
		}
	} else if rkey.ModelName == "" {
		return nil, core.NewMissingParameter("model")
	}

	// Explicit mode: the client named the provider, so no weighting runs and no
	if rkey.Provider != "" {
		return se.resolveExplicit(rctx, rkey, vk)
	}
	return se.resolveWeighted(rctx, rkey, vk)
}

func (se *SelectionEngine) resolveExplicit(rctx *core.DiffractLLMContext, key core.CatalogKey, vk *core.VirtualKey) (*core.Credential, *core.DiffractLLMError) {
	if vk.ProviderConfig(key.Provider) == nil {
		se.logger.Debug("selection rejected", zap.String("virtual_key_id", rctx.VirtualKeyID), zap.String("provider", string(key.Provider)), zap.String("reason", "provider is not configured on this key"))
		return nil, core.NewForbidden("provider " + string(key.Provider) + " is not permitted for this key")
	}

	creds := se.providerplane.Candidates(key)
	if len(creds) == 0 {
		return nil, noCredential(rctx, key.SlashKey())
	}

	chosen := se.pick(rctx, vk, key, creds)
	if chosen == nil {
		return nil, noCredential(rctx, key.SlashKey())
	}
	return se.commit(rctx, key, chosen), nil
}

func (se *SelectionEngine) resolveWeighted(rctx *core.DiffractLLMContext, key core.CatalogKey, vk *core.VirtualKey) (*core.Credential, *core.DiffractLLMError) {
	viable := make(map[core.Provider][]*core.Credential, len(vk.ProviderConfigs))
	for _, cfg := range vk.ProviderConfigs {
		creds := se.providerplane.Candidates(core.CatalogKey{
			Provider:  cfg.Provider,
			ModelName: key.ModelName,
			ModelType: key.ModelType,
		})
		if len(creds) > 0 {
			viable[cfg.Provider] = creds
		}
	}
	if len(viable) == 0 {
		return nil, noCredential(rctx, key.ModelName)
	}

	provider := se.pickProvider(rctx, viable, vk)
	if provider == "" {
		return nil, noCredential(rctx, key.ModelName)
	}

	key.Provider = provider
	chosen := se.pick(rctx, vk, key, viable[provider])
	if chosen == nil {
		return nil, noCredential(rctx, key.SlashKey())
	}
	return se.commit(rctx, key, chosen), nil
}

// pick returns the credential the client pinned with HeaderCredentialID, else the load balancer's choice. The pin
// wins over every balancer and never falls back: stored state lives under one credential.
func (se *SelectionEngine) pick(rctx *core.DiffractLLMContext, vk *core.VirtualKey, key core.CatalogKey, creds []*core.Credential) *core.Credential {
	if id := rctx.RequestedCredentialID; id != "" {
		for _, cred := range creds {
			if cred.ID == id {
				return cred
			}
		}
		return nil
	}
	return se.kind(vk.LoadBalancer).Pick(key, creds)
}

// noCredential names the pin when the client gave one, so a wrong pin is a client error, not an outage.
func noCredential(rctx *core.DiffractLLMContext, backend string) *core.DiffractLLMError {
	if rctx.RequestedCredentialID != "" {
		return core.NewInvalidParameter(core.HeaderCredentialID, "no usable credential with this id for this key and model")
	}
	return core.NewNoHealthyBackends(backend)
}

func (se *SelectionEngine) pickProvider(rctx *core.DiffractLLMContext, viable map[core.Provider][]*core.Credential, vk *core.VirtualKey) core.Provider {
	if id := rctx.RequestedCredentialID; id != "" {
		for provider, creds := range viable {
			if slices.ContainsFunc(creds, func(cred *core.Credential) bool { return cred.ID == id }) {
				return provider
			}
		}
		return ""
	}

	var total float64
	for _, cfg := range vk.ProviderConfigs {
		if _, ok := viable[cfg.Provider]; ok {
			total += float64(cfg.Weight)
		}
	}

	target := rand.Float64() * total
	var last core.Provider
	for _, cfg := range vk.ProviderConfigs {
		if _, ok := viable[cfg.Provider]; !ok {
			continue
		}
		last = cfg.Provider
		if target -= float64(cfg.Weight); target < 0 {
			return cfg.Provider
		}
	}
	return last
}

func (se *SelectionEngine) commit(rctx *core.DiffractLLMContext, key core.CatalogKey, cred *core.Credential) *core.Credential {
	rctx.Modelkey = key
	rctx.SelectedCredential = cred
	return cred
}

type roundRobin struct {
	cursors sync.Map
}

func newRoundRobin() *roundRobin {
	return &roundRobin{}
}

func (r *roundRobin) Pick(key core.CatalogKey, creds []*core.Credential) *core.Credential {
	switch len(creds) {
	case 0:
		return nil
	case 1:
		return creds[0]
	}

	value, ok := r.cursors.Load(key)
	if !ok {
		value, _ = r.cursors.LoadOrStore(key, new(atomic.Uint64))
	}

	temp := value.(*atomic.Uint64).Add(1)
	return creds[temp%uint64(len(creds))]
}
