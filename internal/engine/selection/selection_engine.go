package selection

import (
	rand "math/rand/v2"
	"slices"
	"sync"
	"sync/atomic"

	"go.uber.org/zap"

	"diffractllm/internal/core/errs"
	"diffractllm/internal/core/kinds"
	"diffractllm/internal/core/reqctx"
	"diffractllm/internal/credential"
	"diffractllm/internal/engine/affinity"
	vkeypkg "diffractllm/internal/governance/vkey"
	"diffractllm/internal/logging"
)

type CredentialSource interface {
	Candidates(key kinds.CatalogKey) []*credential.Credential
}

type Selector interface {
	Pick(key kinds.CatalogKey, creds []*credential.Credential) *credential.Credential
}

type SelectionEngine struct {
	providerplane    CredentialSource
	selectors        map[vkeypkg.LBKind]Selector
	affinity         *affinity.Engine
	logger           *zap.Logger
	logWarnedLBKinds sync.Map // LB kinds already warned about; one Warn each, not one per request
}

func NewSelectionEngine(plane CredentialSource, aff *affinity.Engine) *SelectionEngine {
	return &SelectionEngine{
		providerplane: plane,
		selectors: map[vkeypkg.LBKind]Selector{
			vkeypkg.LBRoundRobin: newRoundRobin(),
		},
		affinity: aff,
		logger:   logging.For("dataplane"),
	}
}

func (se *SelectionEngine) kind(kind vkeypkg.LBKind) Selector {
	if selector, ok := se.selectors[kind]; ok {
		return selector
	}
	if _, seen := se.logWarnedLBKinds.LoadOrStore(kind, struct{}{}); !seen {
		se.logger.Warn("load balancer not implemented, using round robin", zap.String("requested", kind.String()))
	}
	return se.selectors[vkeypkg.LBRoundRobin]
}

func (se *SelectionEngine) Resolve(rctx *reqctx.DiffractLLMContext) (*credential.Credential, *errs.DiffractLLMError) {
	if rctx == nil || rctx.VirtualKeyID == "" || rctx.VirtualKeyPolicy == nil {
		return nil, errs.NewAuthFailed("virtual key policy missing ,contact the adminstrator")
	}

	vk := rctx.VirtualKeyPolicy
	if len(vk.ProviderConfigs) == 0 {
		return nil, errs.NewAuthFailed("virtual key policy provider configs are missing ,contact the adminstrator")
	}

	rkey := rctx.Modelkey
	if !rctx.RequestKind.RequiresModel() {
		// A call on a stored response has no model; only the credential that stored it can serve it.
		if rctx.RequestedCredentialID == "" {
			return nil, errs.NewMissingParameter(reqctx.HeaderCredentialID)
		}
	} else if rkey.ModelName == "" {
		return nil, errs.NewMissingParameter("model")
	}

	// Explicit mode: the client named the provider, so no weighting runs and no
	if rkey.Provider != "" {
		return se.resolveExplicit(rctx, rkey, vk)
	}
	return se.resolveWeighted(rctx, rkey, vk)
}

func (se *SelectionEngine) resolveExplicit(rctx *reqctx.DiffractLLMContext, key kinds.CatalogKey, vk *vkeypkg.VirtualKey) (*credential.Credential, *errs.DiffractLLMError) {
	if vk.ProviderConfig(key.Provider) == nil {
		se.logger.Debug("selection rejected", zap.String("virtual_key_id", rctx.VirtualKeyID), zap.String("provider", string(key.Provider)), zap.String("reason", "provider is not configured on this key"))
		return nil, errs.NewForbidden("provider " + string(key.Provider) + " is not permitted for this key")
	}

	creds := se.providerplane.Candidates(key)
	if len(creds) == 0 {
		return nil, noCredential(rctx, key.SlashKey())
	}

	chosen := se.affinity.Resolve(rctx, vk, map[kinds.Provider][]*credential.Credential{key.Provider: creds})
	if chosen == nil {
		chosen = se.pick(rctx, vk, key, creds)
	}
	if chosen == nil {
		return nil, noCredential(rctx, key.SlashKey())
	}
	return se.commit(rctx, key, chosen), nil
}

func (se *SelectionEngine) resolveWeighted(rctx *reqctx.DiffractLLMContext, key kinds.CatalogKey, vk *vkeypkg.VirtualKey) (*credential.Credential, *errs.DiffractLLMError) {
	viable := make(map[kinds.Provider][]*credential.Credential, len(vk.ProviderConfigs))
	for _, cfg := range vk.ProviderConfigs {
		probe := key
		probe.Provider = cfg.Provider
		if rctx.RequestKind.RequiresModel() && !cfg.IsModelAllowed(probe) {
			continue
		}
		creds := se.providerplane.Candidates(probe)
		if len(creds) > 0 {
			viable[cfg.Provider] = creds
		}
	}
	if len(viable) == 0 {
		return nil, noCredential(rctx, key.ModelName)
	}

	if chosen := se.affinity.Resolve(rctx, vk, viable); chosen != nil {
		key.Provider = chosen.Provider
		return se.commit(rctx, key, chosen), nil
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
func (se *SelectionEngine) pick(rctx *reqctx.DiffractLLMContext, vk *vkeypkg.VirtualKey, key kinds.CatalogKey, creds []*credential.Credential) *credential.Credential {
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
func noCredential(rctx *reqctx.DiffractLLMContext, backend string) *errs.DiffractLLMError {
	if rctx.RequestedCredentialID != "" {
		return errs.NewInvalidParameter(reqctx.HeaderCredentialID, "no usable credential with this id for this key and model")
	}
	return errs.NewNoHealthyBackends(backend)
}

func (se *SelectionEngine) pickProvider(rctx *reqctx.DiffractLLMContext, viable map[kinds.Provider][]*credential.Credential, vk *vkeypkg.VirtualKey) kinds.Provider {
	if id := rctx.RequestedCredentialID; id != "" {
		for provider, creds := range viable {
			if slices.ContainsFunc(creds, func(cred *credential.Credential) bool { return cred.ID == id }) {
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
	var last kinds.Provider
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

func (se *SelectionEngine) commit(rctx *reqctx.DiffractLLMContext, key kinds.CatalogKey, cred *credential.Credential) *credential.Credential {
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

func (r *roundRobin) Pick(key kinds.CatalogKey, creds []*credential.Credential) *credential.Credential {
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
