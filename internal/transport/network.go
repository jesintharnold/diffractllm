package transport

import (
	"time"

	"diffractllm/internal/core/kinds"
)

type NetworkConfig struct {
	Headers              map[string]string `json:"headers,omitempty"`
	RequestTimeout       *time.Duration    `json:"request_timeout,omitempty"`
	MaxRetries           *int              `json:"max_retries,omitempty"`
	RetryBackoff         *time.Duration    `json:"retry_backoff,omitempty"`
	MaxConnsPerHost      *int              `json:"max_conns_per_host,omitempty"`
	InsecureSkipVerify   bool              `json:"insecure_skip_verify,omitempty"`
	AllowPrivateNetwork  bool              `json:"allow_private_network,omitempty"`
	RetryAmbiguousStatus *bool             `json:"retry_ambiguous_status,omitempty"`
	MaxResponseBytes     int64             `json:"max_response_bytes,omitempty"`
	StreamIdleTimeout    *time.Duration    `json:"stream_idle_timeout,omitempty"`
	MaxConcurrency       *int              `json:"max_concurrency,omitempty"` // unset or 0 = server.yaml value
}

type ProxyType string

const (
	ProxyHTTP        ProxyType = "http"
	ProxySOCKS5      ProxyType = "socks5"
	ProxyEnvironment ProxyType = "environment"
)

type ProxyConfig struct {
	Type     ProxyType `json:"type"`
	URL      string    `json:"url,omitempty"`
	Username string    `json:"username,omitempty"`
	Password string    `json:"password,omitempty"`
}

type Upstream struct {
	Provider kinds.Provider `json:"provider"`
	Network  NetworkConfig  `json:"network_config"`
	Proxy    *ProxyConfig   `json:"proxy_config,omitempty"`
}

func (n NetworkConfig) IsZero() bool {
	return len(n.Headers) == 0 &&
		n.RequestTimeout == nil && n.MaxRetries == nil &&
		n.RetryBackoff == nil && n.MaxConnsPerHost == nil &&
		n.StreamIdleTimeout == nil && n.RetryAmbiguousStatus == nil &&
		!n.InsecureSkipVerify && !n.AllowPrivateNetwork &&
		n.MaxResponseBytes == 0 && n.MaxConcurrency == nil
}
