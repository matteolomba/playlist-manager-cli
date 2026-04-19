package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// AppConfig holds the application configuration loaded from environment variables.
type AppConfig struct {
	LogLevel     string
	GeminiAPIKey string
}

// Load reads environment variables from .env file and returns the application configuration.
// Returns an error if the .env file cannot be loaded or if required configuration is missing.
func Load() (*AppConfig, error) {
	if err := godotenv.Load(); err != nil {
		return nil, fmt.Errorf("failed to load .env file: %w", err)
	}

	config := &AppConfig{
		LogLevel:     getEnv("LOG_LEVEL", "WARN"),
		GeminiAPIKey: os.Getenv("GEMINI_API_KEY"),
	}

	if err := config.Validate(); err != nil {
		return nil, err
	}

	return config, nil
}

// Validate checks that all required configuration fields are present.
// Returns an error describing which required fields are missing.
func (c *AppConfig) Validate() error {
	if c.GeminiAPIKey == "" {
		return fmt.Errorf("missing required environment variable: GEMINI_API_KEY")
	}

	return nil
}

// getEnv returns the value of an environment variable if set, otherwise returns the fallback.
func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
