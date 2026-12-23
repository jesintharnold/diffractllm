package config

import (
	"fmt"
	"reflect"
	"sync"
	"time"

	mapstructure "github.com/go-viper/mapstructure/v2"
	"github.com/spf13/viper"
)

const MinSyncInterval = 30 * time.Second

var (
	config   *GatewayConfig
	loadErr  error
	loadOnce sync.Once
)

type ServerConfig struct {
	Port           int      `mapstructure:"port"`
	MaxBodySize    int      `mapstructure:"max_body_size"`
	ConfigSource   string   `mapstructure:"config_source"`
	DBPath         string   `mapstructure:"db_path"`
	MockEnabled    bool     `mapstructure:"mock_enabled"`
	AesPasskey     string   `mapstructure:"aes_pass_key"`
	TrustedProxies []string `mapstructure:"trusted_proxies"`
	UI             bool     `mapstructure:"ui"` // serve the console at /ui/
}

type UpstreamConfig struct {
	MaxIdleConns        int `mapstructure:"max_idle_conns"`
	MaxConnsPerHost     int `mapstructure:"max_conns_per_host"`
	MaxIdleConnsPerHost int `mapstructure:"max_idle_conns_per_host"`

	IdleConnTimeout       time.Duration `mapstructure:"idle_conn_timeout"`
	DialTimeout           time.Duration `mapstructure:"dial_timeout"`
	KeepAlive             time.Duration `mapstructure:"keep_alive"`
	TLSHandshakeTimeout   time.Duration `mapstructure:"tls_handshake_timeout"`
	ResponseHeaderTimeout time.Duration `mapstructure:"response_header_timeout"`
	RequestTimeout        time.Duration `mapstructure:"request_timeout"`
	StreamIdleTimeout     time.Duration `mapstructure:"stream_idle_timeout"`

	MaxRetries   int           `mapstructure:"max_retries"`
	RetryBackoff time.Duration `mapstructure:"retry_backoff"`

	MaxResponseBytesKB int  `mapstructure:"max_response_bytes"`
	WriteBufferSize    int  `mapstructure:"write_buffer_size"`
	ReadBufferSize     int  `mapstructure:"read_buffer_size"`
	DisableCompression bool `mapstructure:"disable_compression"`

	MaxConcurrency int `mapstructure:"max_concurrency"` // per-provider lane: calls running at once (default 5000); 0 = off
}

func (u UpstreamConfig) MaxResponseBytes() int64 {
	return int64(u.MaxResponseBytesKB) << 10
}

type Observability struct {
	LogLevel  string `mapstructure:"log_level"`
	LogFormat string `mapstructure:"log_format"` // console | json
}

type ModelCatalogConfig struct {
	SourceURL    string        `mapstructure:"source_url"`
	SyncInterval time.Duration `mapstructure:"sync_interval"`
}

const (
	PayloadModeNone       = "none"
	PayloadModeErrorsOnly = "errors_only"
	PayloadModeFull       = "full"
)

type MetricsEngineConfig struct {
	Enabled        bool          `mapstructure:"enabled"`
	DSN            string        `mapstructure:"dsn"`
	BufferCapacity int           `mapstructure:"buffer_capacity"`
	FlushInterval  time.Duration `mapstructure:"flush_interval"`
	PruneInterval  time.Duration `mapstructure:"prune_interval"`
	EventsDays     int           `mapstructure:"events_days"`
	PayloadsDays   int           `mapstructure:"payloads_days"`
	QueryTimeout   time.Duration `mapstructure:"query_timeout"`
	MaxPage        int           `mapstructure:"max_page"`
	MaxWindow      time.Duration `mapstructure:"max_window"`
	PayloadMode    string        `mapstructure:"payload_mode"`   // none | errors_only | full; empty means none
	PayloadMaxKB   int           `mapstructure:"payload_max_kb"` // per body; bigger bodies are clipped
}

type GovernanceConfig struct {
	VKeySyncInterval          time.Duration `mapstructure:"vkey_sync_interval"`
	BudgetSyncInterval        time.Duration `mapstructure:"budget_sync_interval"`
	BudgetFlushInterval       time.Duration `mapstructure:"budget_flush_interval"`
	UsageFlushInterval        time.Duration `mapstructure:"usage_flush_interval"`
	UsageBufferSize           int           `mapstructure:"usage_buffer_size"`
	AllowUnmanagedResponseIDs bool          `mapstructure:"allow_unmanaged_response_ids"`
}

func DefaultGovernance() GovernanceConfig {
	return GovernanceConfig{
		VKeySyncInterval:    10 * time.Second,
		BudgetSyncInterval:  10 * time.Second,
		BudgetFlushInterval: 10 * time.Second,
		UsageFlushInterval:  10 * time.Second,
		UsageBufferSize:     100_000,
	}
}

type GatewayConfig struct {
	ServerConfig *ServerConfig  `mapstructure:"server"`
	Upstream     UpstreamConfig `mapstructure:"upstream"`

	Observability *Observability       `mapstructure:"observability"`
	ModelCatalog  *ModelCatalogConfig  `mapstructure:"modelcatalog"`
	MetricsEngine *MetricsEngineConfig `mapstructure:"metrics_engine"`
	Governance    *GovernanceConfig    `mapstructure:"governance"`
}

func Load() (*GatewayConfig, error) {
	loadOnce.Do(func() {
		config, loadErr = read()
	})
	return config, loadErr
}

func GlobalConfig() *GatewayConfig {
	cfg, _ := Load()
	return cfg
}

func durationHook(from reflect.Type, to reflect.Type, data any) (any, error) {
	if to != reflect.TypeOf(time.Duration(0)) {
		return data, nil
	}
	switch from.Kind() {
	case reflect.String:
		d, err := time.ParseDuration(data.(string))
		if err != nil {
			return nil, fmt.Errorf("parse duration %q: %w", data, err)
		}
		return d, nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return time.Duration(reflect.ValueOf(data).Int()) * time.Second, nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return time.Duration(reflect.ValueOf(data).Uint()) * time.Second, nil
	case reflect.Float32, reflect.Float64:
		return time.Duration(reflect.ValueOf(data).Float() * float64(time.Second)), nil
	default:
		return data, nil
	}
}

func read() (*GatewayConfig, error) {
	viper.SetConfigName("server")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./configs")
	viper.AddConfigPath("./")

	viper.SetDefault("server.port", 8080)
	viper.SetDefault("server.config_source", "yaml")
	viper.SetDefault("server.db_path", "./data/diffractllm.db")
	viper.SetDefault("server.max_body_size", 32768)        // KB -> 32MB
	viper.SetDefault("server.trusted_proxies", []string{}) // trust nobody by default
	viper.SetDefault("server.ui", true)

	viper.SetDefault("upstream.max_idle_conns", 1000)
	viper.SetDefault("upstream.max_conns_per_host", 5000) // >= max_concurrency; HTTP/2 opens extra conns only when streams run out
	viper.SetDefault("upstream.max_idle_conns_per_host", 256)
	viper.SetDefault("upstream.idle_conn_timeout", "90s")
	viper.SetDefault("upstream.dial_timeout", "5s")
	viper.SetDefault("upstream.keep_alive", "30s")
	viper.SetDefault("upstream.tls_handshake_timeout", "10s")
	viper.SetDefault("upstream.response_header_timeout", "30s")
	viper.SetDefault("upstream.request_timeout", "60s")
	viper.SetDefault("upstream.stream_idle_timeout", "60s")
	viper.SetDefault("upstream.max_retries", 0)
	viper.SetDefault("upstream.retry_backoff", "250ms")
	viper.SetDefault("upstream.max_response_bytes", 32768) // KB -> 32MB
	viper.SetDefault("upstream.write_buffer_size", 64<<10)
	viper.SetDefault("upstream.read_buffer_size", 16<<10) // large reads bypass bufio; bigger only costs memory
	viper.SetDefault("upstream.disable_compression", true)
	viper.SetDefault("upstream.max_concurrency", 5000) // per-provider lane; 0 turns it off

	viper.SetDefault("observability.log_level", "info")
	viper.SetDefault("observability.log_format", "console")

	viper.SetDefault("modelcatalog.sync_interval", "5m")
	viper.SetDefault("modelcatalog.source_url", "https://getbifrost.ai/datasheet")

	gov := DefaultGovernance()
	viper.SetDefault("governance.vkey_sync_interval", gov.VKeySyncInterval.String())
	viper.SetDefault("governance.budget_sync_interval", gov.BudgetSyncInterval.String())
	viper.SetDefault("governance.budget_flush_interval", gov.BudgetFlushInterval.String())
	viper.SetDefault("governance.usage_flush_interval", gov.UsageFlushInterval.String())
	viper.SetDefault("governance.usage_buffer_size", gov.UsageBufferSize)
	viper.SetDefault("governance.allow_unmanaged_response_ids", gov.AllowUnmanagedResponseIDs)

	viper.SetDefault("metrics_engine.enabled", true)
	viper.SetDefault("metrics_engine.dsn", "./data/diffractllm-metrics.duckdb")
	viper.SetDefault("metrics_engine.buffer_capacity", 5000)
	viper.SetDefault("metrics_engine.flush_interval", "5s")
	viper.SetDefault("metrics_engine.prune_interval", "24h")
	viper.SetDefault("metrics_engine.events_days", 90)
	viper.SetDefault("metrics_engine.payloads_days", 7)
	viper.SetDefault("metrics_engine.query_timeout", "5s")
	viper.SetDefault("metrics_engine.max_page", 200)
	viper.SetDefault("metrics_engine.max_window", "2160h") // 90 days

	if err := viper.ReadInConfig(); err != nil {
		if _, notFound := err.(viper.ConfigFileNotFoundError); !notFound {
			return nil, fmt.Errorf("read server.yaml: %w", err)
		}
		// No file is fine - defaults apply.
	}

	cfg := &GatewayConfig{}

	if err := viper.Unmarshal(cfg, viper.DecodeHook(mapstructure.ComposeDecodeHookFunc(
		mapstructure.DecodeHookFuncType(durationHook),
		mapstructure.StringToSliceHookFunc(","),
	))); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}
	return cfg, nil
}

func (c *GatewayConfig) Validate() error {
	if c.ServerConfig == nil {
		return fmt.Errorf("server section is required")
	}
	if err := c.ServerConfig.Validate(); err != nil {
		return fmt.Errorf("server: %w", err)
	}
	if err := c.Upstream.Validate(); err != nil {
		return fmt.Errorf("upstream: %w", err)
	}
	if c.ModelCatalog != nil {
		if err := c.ModelCatalog.Validate(); err != nil {
			return fmt.Errorf("modelcatalog: %w", err)
		}
	}
	if c.MetricsEngine != nil {
		if err := c.MetricsEngine.Validate(); err != nil {
			return fmt.Errorf("metrics_engine: %w", err)
		}
	}
	if c.Observability != nil {
		switch c.Observability.LogFormat {
		case "", "console", "json":
		default:
			return fmt.Errorf("observability: log_format must be console or json, got %q", c.Observability.LogFormat)
		}
	}
	return nil
}

func (m *MetricsEngineConfig) Validate() error {
	if !m.Enabled {
		return nil
	}
	switch {
	case m.DSN == "":
		return fmt.Errorf("dsn is required")
	case m.BufferCapacity <= 0:
		return fmt.Errorf("buffer_capacity must be positive, got %d", m.BufferCapacity)
	case m.FlushInterval <= 0 || m.PruneInterval <= 0 || m.QueryTimeout <= 0:
		return fmt.Errorf("flush_interval, prune_interval and query_timeout must be positive")
	case m.EventsDays <= 0 || m.PayloadsDays <= 0:
		return fmt.Errorf("events_days and payloads_days must be positive")
	case m.PayloadsDays > m.EventsDays:
		return fmt.Errorf("payloads_days (%d) exceeds events_days (%d); bodies would outlive their events", m.PayloadsDays, m.EventsDays)
	case m.MaxPage <= 0 || m.MaxWindow <= 0:
		return fmt.Errorf("max_page and max_window must be positive")
	case m.PayloadMode != "" && m.PayloadMode != PayloadModeNone && m.PayloadMode != PayloadModeErrorsOnly && m.PayloadMode != PayloadModeFull:
		return fmt.Errorf("payload_mode must be none, errors_only or full, got %q", m.PayloadMode)
	case m.PayloadMode != "" && m.PayloadMode != PayloadModeNone && m.PayloadMaxKB <= 0:
		return fmt.Errorf("payload_max_kb must be positive when payloads are captured")
	}
	return nil
}

func (s *ServerConfig) Validate() error {
	if s.Port <= 0 || s.Port > 65535 {
		return fmt.Errorf("port must be in 1-65535, got %d", s.Port)
	}
	if s.DBPath == "" {
		return fmt.Errorf("db_path is required")
	}
	if s.MaxBodySize <= 0 {
		return fmt.Errorf("max_body_size must be positive, got %d", s.MaxBodySize)
	}
	return nil
}

func (u UpstreamConfig) Validate() error {
	if u.MaxConnsPerHost > 0 && u.MaxIdleConnsPerHost > u.MaxConnsPerHost {
		return fmt.Errorf(
			"max_idle_conns_per_host (%d) exceeds max_conns_per_host (%d); the idle limit is unreachable",
			u.MaxIdleConnsPerHost, u.MaxConnsPerHost)
	}

	counts := []struct {
		name  string
		value int
	}{
		{"max_idle_conns", u.MaxIdleConns},
		{"max_conns_per_host", u.MaxConnsPerHost},
		{"max_idle_conns_per_host", u.MaxIdleConnsPerHost},
		{"max_response_bytes", u.MaxResponseBytesKB},
		{"write_buffer_size", u.WriteBufferSize},
		{"read_buffer_size", u.ReadBufferSize},
	}
	for _, f := range counts {
		if f.value <= 0 {
			return fmt.Errorf("%s must be positive, got %d", f.name, f.value)
		}
	}

	if u.MaxRetries < 0 {
		return fmt.Errorf("max_retries cannot be negative, got %d", u.MaxRetries)
	}

	durations := []struct {
		name  string
		value time.Duration
	}{
		{"idle_conn_timeout", u.IdleConnTimeout},
		{"dial_timeout", u.DialTimeout},
		{"keep_alive", u.KeepAlive},
		{"tls_handshake_timeout", u.TLSHandshakeTimeout},
		{"response_header_timeout", u.ResponseHeaderTimeout},
		{"request_timeout", u.RequestTimeout},
		{"stream_idle_timeout", u.StreamIdleTimeout},
		{"retry_backoff", u.RetryBackoff},
	}
	for _, f := range durations {
		if f.value <= 0 {
			return fmt.Errorf("%s must be positive, got %s", f.name, f.value)
		}
	}

	if u.MaxConcurrency < 0 || u.MaxConcurrency > 100_000 {
		return fmt.Errorf("max_concurrency must be 0 (off) to 100000, got %d", u.MaxConcurrency)
	}
	if u.MaxConcurrency > u.MaxConnsPerHost {
		return fmt.Errorf("max_concurrency (%d) exceeds max_conns_per_host (%d); raise max_conns_per_host too (on HTTP/1.1 extra calls would wait for a connection, past the lane)",
			u.MaxConcurrency, u.MaxConnsPerHost)
	}
	return nil
}

func (m *ModelCatalogConfig) Validate() error {
	if err := checkInterval("sync_interval", m.SyncInterval); err != nil {
		return err
	}

	if m.SourceURL == "" {
		return fmt.Errorf("source_url is required when enabled")
	}

	return nil
}

func checkInterval(name string, d time.Duration) error {
	if d <= 0 {
		return fmt.Errorf("%s must be positive, got %s", name, d)
	}
	if d < MinSyncInterval {
		return fmt.Errorf("%s must be at least %s, got %s", name, MinSyncInterval, d)
	}
	return nil
}
