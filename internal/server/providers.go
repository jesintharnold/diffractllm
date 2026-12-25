package server

import (
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"sync"

	"github.com/gin-gonic/gin"

	"diffractllm/internal/core/kinds"
	"diffractllm/internal/transport"
)

// ---------- providers ----------

var providerWriteMu sync.Mutex

type updateProviderRequest struct {
	Network       *transport.NetworkConfig `json:"network_config"` // {} removes every setting
	Proxy         *transport.ProxyConfig   `json:"proxy_config,omitempty"`
	ConfirmUnsafe bool                     `json:"confirm_unsafe,omitempty"`
}

func (ds *DiffractLLMServer) listProviders(c *gin.Context) {
	rows, err := ds.dbStore.ListProvidersRedacted()
	if err != nil {
		adminErr(c, http.StatusInternalServerError, "listing providers")
		return
	}
	for i := range rows {
		ds.annotate(&rows[i])
	}
	c.JSON(http.StatusOK, rows)
}

func (ds *DiffractLLMServer) getProvider(c *gin.Context) {
	row, err := ds.dbStore.GetProviderRedacted(kinds.Provider(c.Param("providername")))
	if err != nil {
		adminErr(c, http.StatusNotFound, "provider not found")
		return
	}
	ds.annotate(row)
	c.JSON(http.StatusOK, row)
}

func (ds *DiffractLLMServer) getProviderSettings(c *gin.Context) {
	row, err := ds.dbStore.GetProviderRedacted(kinds.Provider(c.Param("providername")))
	if err != nil {
		adminErr(c, http.StatusNotFound, "provider not found")
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"network_config": ds.Transport.EffectiveNetwork(row.Network),
		"proxy_config":   row.Proxy,
		"overrides":      row.Network,
	})
}

func (ds *DiffractLLMServer) updateProvider(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, adminMaxBody)

	var payload updateProviderRequest
	if err := c.ShouldBindJSON(&payload); err != nil {
		adminErr(c, http.StatusBadRequest, err.Error())
		return
	}

	provider := kinds.Provider(c.Param("providername"))
	if !ds.ProviderRegistry.Has(provider) {
		adminErr(c, http.StatusBadRequest, "provider has no registered adapter in this build")
		return
	}

	// A misspelled key must not remove everything, so removing all settings takes an explicit {}.
	if payload.Network == nil {
		if payload.Proxy == nil {
			adminErr(c, http.StatusBadRequest, "send network_config; {} removes every setting of the provider")
			return
		}
		payload.Network = &transport.NetworkConfig{}
	}

	if payload.Network.AllowPrivateNetwork || payload.Network.InsecureSkipVerify {
		if !payload.ConfirmUnsafe {
			adminErr(c, http.StatusBadRequest,
				"allow_private_network and insecure_skip_verify require confirm_unsafe")
			return
		}
	}

	if err := validateProviderSettings(payload); err != nil {
		adminErr(c, http.StatusBadRequest, err.Error())
		return
	}

	providerWriteMu.Lock()
	defer providerWriteMu.Unlock()

	if err := ds.dbStore.UpdateProviderConfig(provider, *payload.Network, payload.Proxy); err != nil {
		adminErr(c, http.StatusBadRequest, err.Error())
		return
	}

	rows, err := ds.dbStore.ListProviders()
	if err != nil {
		adminErr(c, http.StatusInternalServerError, "stored, not yet live")
		return
	}
	upstreams := make(map[kinds.Provider]*transport.Upstream, len(rows))
	for i := range rows {
		upstreams[kinds.Provider(rows[i].Name)] = rows[i].ToUpstream()
	}
	if slices.Contains(ds.Transport.Replace(upstreams), provider) {
		adminErr(c, http.StatusInternalServerError, "stored, still running the previous config")
		return
	}

	row, err := ds.dbStore.GetProviderRedacted(provider)
	if err != nil {
		adminErr(c, http.StatusInternalServerError, "updated, could not render")
		return
	}
	ds.annotate(row)
	c.JSON(http.StatusOK, row)
}

func validateProviderSettings(payload updateProviderRequest) error {
	if payload.Network.RequestTimeout != nil && *payload.Network.RequestTimeout <= 0 {
		return fmt.Errorf("request_timeout must be positive")
	}
	if payload.Network.MaxRetries != nil && *payload.Network.MaxRetries < 0 {
		return fmt.Errorf("max_retries cannot be negative; 0 means no retries")
	}
	if payload.Network.RetryBackoff != nil && *payload.Network.RetryBackoff <= 0 {
		return fmt.Errorf("retry_backoff must be positive")
	}
	if payload.Network.MaxConnsPerHost != nil && *payload.Network.MaxConnsPerHost <= 0 {
		return fmt.Errorf("max_conns_per_host must be positive")
	}
	if payload.Proxy == nil {
		return nil
	}
	switch payload.Proxy.Type {
	case transport.ProxyHTTP, transport.ProxySOCKS5:
		if _, err := url.Parse(payload.Proxy.URL); err != nil || payload.Proxy.URL == "" {
			return fmt.Errorf("proxy url is required and must parse for type %q", payload.Proxy.Type)
		}
	case transport.ProxyEnvironment:
		if payload.Proxy.URL != "" {
			return fmt.Errorf("proxy url must be empty for type environment")
		}
	default:
		return fmt.Errorf("unknown proxy type %q", payload.Proxy.Type)
	}
	return nil
}

func (ds *DiffractLLMServer) runnableProviders() map[kinds.Provider]struct{} {
	out := make(map[kinds.Provider]struct{})
	for _, provider := range ds.ProviderRegistry.Providers() {
		out[provider] = struct{}{}
	}
	return out
}
