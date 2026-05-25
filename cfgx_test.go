// cfgx/cfgx_test.go
package cfgx

import (
	"os"
	"testing"
)

type TestConfig struct {
	Host string `json:"host" env:"TEST_HOST" flag:"test-host" default:"localhost"`
	Port int    `json:"port" env:"TEST_PORT" flag:"test-port" default:"8080"`
}

func TestLoadDefaults(t *testing.T) {
	var cfg TestConfig
	err := Load(&cfg, "")
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	if cfg.Host != "localhost" || cfg.Port != 8080 {
		t.Errorf("Expected defaults (localhost:8080), got %s:%d", cfg.Host, cfg.Port)
	}
}

func TestLoadEnvPriority(t *testing.T) {
	os.Setenv("TEST_HOST", "env-host")
	defer os.Unsetenv("TEST_HOST")

	var cfg TestConfig
	_ = Load(&cfg, "")

	if cfg.Host != "env-host" {
		t.Errorf("Expected env-host, got %s", cfg.Host)
	}
}
