package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Config is the top-level configuration struct.
type Config struct {
	Gateway       GatewayConfig       `yaml:"gateway"`
	Auth          AuthConfig          `yaml:"auth"`
	Providers     ProvidersConfig     `yaml:"providers"`
	RateLimit     RateLimitConfig     `yaml:"ratelimit"`
	Cache         CacheConfig         `yaml:"cache"`
	Routing       RoutingConfig       `yaml:"routing"`
	CircuitBreaker CircuitBreakerConfig `yaml:"circuit_breaker"`
	Retry         RetryConfig         `yaml:"retry"`
}

type GatewayConfig struct {
	Port     int    `yaml:"port"`
	LogLevel string `yaml:"log_level"`
}

type AuthConfig struct {
	Keys []APIKey `yaml:"keys"`
}

type APIKey struct {
	Key    string `yaml:"key"`
	UserID string `yaml:"user_id"`
	Tier   string `yaml:"tier"`
}

type ProvidersConfig struct {
	OpenAI    ProviderConfig `yaml:"openai"`
	Anthropic ProviderConfig `yaml:"anthropic"`
	Ollama    ProviderConfig `yaml:"ollama"`
}

type ProviderConfig struct {
	BaseURL string   `yaml:"base_url"`
	APIKey  string   `yaml:"api_key"`
	Models  []string `yaml:"models"`
}

type RateLimitConfig struct {
	Enabled  bool             `yaml:"enabled"`
	DefaultLimit int         `yaml:"default_limit"`
	DefaultWindowSeconds int `yaml:"default_window_seconds"`
	Overrides map[string]RateLimitOverride `yaml:"overrides"`
}

type RateLimitOverride struct {
	Limit         int `yaml:"limit"`
	WindowSeconds int `yaml:"window_seconds"`
}

type CacheConfig struct {
	Enabled             bool    `yaml:"enabled"`
	SimilarityThreshold float64 `yaml:"similarity_threshold"`
	TTLSeconds          int     `yaml:"ttl_seconds"`
	MaxResults          int     `yaml:"max_results"`
}

type RoutingConfig struct {
	DefaultStrategy string        `yaml:"default_strategy"`
	Rules           []RoutingRule `yaml:"rules"`
}

type RoutingRule struct {
	Model    string   `yaml:"model"`
	Fallback []string `yaml:"fallback"`
}

type CircuitBreakerConfig struct {
	FailureThreshold      int `yaml:"failure_threshold"`
	RecoveryTimeoutSeconds int `yaml:"recovery_timeout_seconds"`
	HalfOpenMaxCalls      int `yaml:"half_open_max_calls"`
}

type RetryConfig struct {
	MaxAttempts  int     `yaml:"max_attempts"`
	BaseDelayMs  int     `yaml:"base_delay_ms"`
	MaxDelayMs   int     `yaml:"max_delay_ms"`
	Jitter       float64 `yaml:"jitter"`
}

// Load reads a YAML config file, resolves env vars, and returns a Config.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	// Resolve ${ENV_VAR} patterns
	resolved := os.Expand(string(data), func(key string) string {
		if val, ok := os.LookupEnv(key); ok {
			return val
		}
		return "${" + key + "}" // Leave unresolved if not found
	})

	var cfg Config
	if err := yaml.Unmarshal([]byte(resolved), &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	// Set defaults
	if cfg.Gateway.Port == 0 {
		cfg.Gateway.Port = 8080
	}
	if cfg.Gateway.LogLevel == "" {
		cfg.Gateway.LogLevel = "info"
	}
	if cfg.RateLimit.DefaultLimit == 0 {
		cfg.RateLimit.DefaultLimit = 100
	}
	if cfg.RateLimit.DefaultWindowSeconds == 0 {
		cfg.RateLimit.DefaultWindowSeconds = 60
	}
	if cfg.Cache.TTLSeconds == 0 {
		cfg.Cache.TTLSeconds = 3600
	}
	if cfg.Retry.MaxAttempts == 0 {
		cfg.Retry.MaxAttempts = 3
	}
	if cfg.CircuitBreaker.FailureThreshold == 0 {
		cfg.CircuitBreaker.FailureThreshold = 5
	}

	return &cfg, nil
}

// DBNonce returns a unique string based on the config for migration tracking.
func (c *Config) DBNonce() string {
	return fmt.Sprintf("llm-gateway-%d", c.Gateway.Port)
}

// Validate checks for common config errors.
func (c *Config) Validate() error {
	var errs []string

	if len(c.Auth.Keys) == 0 {
		errs = append(errs, "no API keys configured in auth.keys")
	}

	hasProvider := false
	if c.Providers.OpenAI.BaseURL != "" {
		hasProvider = true
	}
	if c.Providers.Anthropic.BaseURL != "" {
		hasProvider = true
	}
	if c.Providers.Ollama.BaseURL != "" {
		hasProvider = true
	}
	if !hasProvider {
		errs = append(errs, "no providers configured")
	}

	if len(errs) > 0 {
		return fmt.Errorf("config validation errors:\n  - %s", strings.Join(errs, "\n  - "))
	}
	return nil
}

// DefaultConfig returns a Config with sensible defaults for development.
func DefaultConfig() *Config {
	return &Config{
		Gateway: GatewayConfig{
			Port:     8080,
			LogLevel: "debug",
		},
		RateLimit: RateLimitConfig{
			Enabled:              true,
			DefaultLimit:         100,
			DefaultWindowSeconds: 60,
			Overrides:            map[string]RateLimitOverride{},
		},
		Cache: CacheConfig{
			Enabled:             true,
			SimilarityThreshold: 0.92,
			TTLSeconds:          3600,
			MaxResults:          5,
		},
		CircuitBreaker: CircuitBreakerConfig{
			FailureThreshold:      5,
			RecoveryTimeoutSeconds: 30,
			HalfOpenMaxCalls:      3,
		},
		Retry: RetryConfig{
			MaxAttempts: 3,
			BaseDelayMs: 1000,
			MaxDelayMs:  30000,
			Jitter:      0.2,
		},
	}
}

// Provider returns the provider config by name.
func (p ProvidersConfig) Provider(name string) (*ProviderConfig, bool) {
	switch strings.ToLower(name) {
	case "openai":
		return &p.OpenAI, p.OpenAI.BaseURL != ""
	case "anthropic":
		return &p.Anthropic, p.Anthropic.BaseURL != ""
	case "ollama":
		return &p.Ollama, p.Ollama.BaseURL != ""
	default:
		return nil, false
	}
}

// CacheTTL returns the cache TTL as a time.Duration.
func (c *CacheConfig) CacheTTL() time.Duration {
	return time.Duration(c.TTLSeconds) * time.Second
}

// RecoveryTimeout returns the circuit breaker recovery timeout.
func (c *CircuitBreakerConfig) RecoveryTimeout() time.Duration {
	return time.Duration(c.RecoveryTimeoutSeconds) * time.Second
}

// BaseDelay returns the retry base delay.
func (c *RetryConfig) BaseDelay() time.Duration {
	return time.Duration(c.BaseDelayMs) * time.Millisecond
}

// MaxDelay returns the retry max delay.
func (c *RetryConfig) MaxDelay() time.Duration {
	return time.Duration(c.MaxDelayMs) * time.Millisecond
}
