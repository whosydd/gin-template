package config

import (
	"os"
	"testing"
)

func TestLoad(t *testing.T) {
	cfg := Load()

	if cfg.Port != "8080" {
		t.Errorf("expected default port 8080, got %s", cfg.Port)
	}

	if cfg.Mode != "debug" {
		t.Errorf("expected default mode debug, got %s", cfg.Mode)
	}

	if cfg.AppName != "gin-template" {
		t.Errorf("expected default app name gin-template, got %s", cfg.AppName)
	}
}

func TestLoad_WithEnvVars(t *testing.T) {
	os.Setenv("PORT", "3000")
	os.Setenv("GIN_MODE", "release")
	os.Setenv("APP_NAME", "my-app")
	defer func() {
		os.Unsetenv("PORT")
		os.Unsetenv("GIN_MODE")
		os.Unsetenv("APP_NAME")
	}()

	cfg := Load()

	if cfg.Port != "3000" {
		t.Errorf("expected port 3000, got %s", cfg.Port)
	}

	if cfg.Mode != "release" {
		t.Errorf("expected mode release, got %s", cfg.Mode)
	}

	if cfg.AppName != "my-app" {
		t.Errorf("expected app name my-app, got %s", cfg.AppName)
	}
}

func TestGetEnv(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		defaultValue string
		envValue     string
		expected     string
	}{
		{"with env value", "TEST_VAR", "default", "custom", "custom"},
		{"without env value", "TEST_VAR_EMPTY", "default", "", "default"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envValue != "" {
				os.Setenv(tt.key, tt.envValue)
				defer os.Unsetenv(tt.key)
			}

			result := getEnv(tt.key, tt.defaultValue)
			if result != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, result)
			}
		})
	}
}
