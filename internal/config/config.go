package config

import (
	"os"
)

// Config holds all configuration for the application
type Config struct {
	// Server settings
	Port string
	Mode string // gin mode: debug, release, test

	// Application settings
	AppName string
}

// Load returns a new Config struct with values from environment variables
func Load() *Config {
	return &Config{
		Port:    getEnv("PORT", "8080"),
		Mode:    getEnv("GIN_MODE", "debug"),
		AppName: getEnv("APP_NAME", "gin-template"),
	}
}

// getEnv returns the value of an environment variable or a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
