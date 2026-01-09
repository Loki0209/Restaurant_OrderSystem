package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// Config holds all configuration for the application
type Config struct {
	MongoURI     string
	JWTSecret    string
	TwilioSID    string
	TwilioToken  string
	RedisURL     string
	Port         string
}

var AppConfig *Config

// LoadConfig loads environment variables and initializes the application configuration
func LoadConfig() error {
	// Load .env file if it exists (ignore error in production where env vars are set directly)
	_ = godotenv.Load()

	AppConfig = &Config{
		MongoURI:    getEnv("MONGO_URI", "mongodb://localhost:27017"),
		JWTSecret:   getEnv("JWT_SECRET", ""),
		TwilioSID:   getEnv("TWILIO_SID", ""),
		TwilioToken: getEnv("TWILIO_TOKEN", ""),
		RedisURL:    getEnv("REDIS_URL", "redis://localhost:6379"),
		Port:        getEnv("PORT", "8080"),
	}

	// Validate required configuration
	if err := validateConfig(AppConfig); err != nil {
		return fmt.Errorf("configuration validation failed: %w", err)
	}

	return nil
}

// validateConfig ensures all required configuration values are present
func validateConfig(cfg *Config) error {
	if cfg.MongoURI == "" {
		return fmt.Errorf("MONGO_URI is required")
	}

	if cfg.JWTSecret == "" {
		return fmt.Errorf("JWT_SECRET is required")
	}

	return nil
}

// getEnv retrieves an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

// GetConfig returns the current application configuration
func GetConfig() *Config {
	return AppConfig
}
