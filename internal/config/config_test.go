package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.Gateway.Port != 8080 {
		t.Errorf("expected port 8080, got %d", cfg.Gateway.Port)
	}
	if cfg.RateLimit.DefaultLimit != 100 {
		t.Errorf("expected default limit 100, got %d", cfg.RateLimit.DefaultLimit)
	}
	if cfg.Cache.TTLSeconds != 3600 {
		t.Errorf("expected cache TTL 3600, got %d", cfg.Cache.TTLSeconds)
	}
}

func TestLoadConfig(t *testing.T) {
	// Write temporary config file
	content := `
gateway:
  port: 9090
  log_level: debug

auth:
  keys:
    - key: "sk-gw-test"
      user_id: "user-test"
      tier: "pro"

providers:
  openai:
    base_url: "https://api.openai.com"
    api_key: "test-key"
    models:
      - gpt-4
      - gpt-3.5-turbo

ratelimit:
  enabled: true
  default_limit: 50
  default_window_seconds: 30

cache:
  enabled: true
  similarity_threshold: 0.95
  ttl_seconds: 7200
`
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "config.yaml")
	if err := os.WriteFile(cfgPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if cfg.Gateway.Port != 9090 {
		t.Errorf("expected port 9090, got %d", cfg.Gateway.Port)
	}
	if len(cfg.Auth.Keys) != 1 {
		t.Errorf("expected 1 key, got %d", len(cfg.Auth.Keys))
	}
	if cfg.Cache.SimilarityThreshold != 0.95 {
		t.Errorf("expected threshold 0.95, got %f", cfg.Cache.SimilarityThreshold)
	}
}

func TestConfigEnvVarSubstitution(t *testing.T) {
	os.Setenv("TEST_API_KEY", "sk-env-test")
	defer os.Unsetenv("TEST_API_KEY")

	content := `
providers:
  openai:
    base_url: "https://api.openai.com"
    api_key: "${TEST_API_KEY}"
    models:
      - gpt-4
`
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "config.yaml")
	if err := os.WriteFile(cfgPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if cfg.Providers.OpenAI.APIKey != "sk-env-test" {
		t.Errorf("expected resolved API key 'sk-env-test', got '%s'", cfg.Providers.OpenAI.APIKey)
	}
}

func TestValidateConfig(t *testing.T) {
	cfg := DefaultConfig()
	// No providers set — validation should fail
	if err := cfg.Validate(); err == nil {
		t.Error("expected validation error for empty config, got nil")
	}
}

func TestProviderLookup(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Providers.OpenAI = ProviderConfig{
		BaseURL: "https://api.openai.com",
		Models:  []string{"gpt-4"},
	}

	prov, ok := cfg.Providers.Provider("openai")
	if !ok {
		t.Fatal("expected OpenAI provider to be found")
	}
	if prov.BaseURL != "https://api.openai.com" {
		t.Errorf("expected base URL 'https://api.openai.com', got '%s'", prov.BaseURL)
	}

	_, ok = cfg.Providers.Provider("nonexistent")
	if ok {
		t.Error("expected nonexistent provider to not be found")
	}
}
