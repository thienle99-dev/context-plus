package config

import (
	"os"
	"strconv"
	"strings"
)

// Profile represents the deployment environment
type Profile string

const (
	ProfileDev   Profile = "dev"
	ProfileLocal Profile = "local"
	ProfileProd  Profile = "prod"
)

// Config holds all configuration for the server
type Config struct {
	Profile Profile

	// Server
	APIPort         int
	EnableDashboard bool
	EnableDebug     bool

	// Logging
	LogLevel string
	LogDir   string

	// Security
	EnableSecurityScan bool
	EnableRateLimit    bool
	EnableAuth         bool

	// Features
	EnableEmbeddings bool
	EnableLSP        bool
	EnableGit        bool

	// Database
	DBDir string

	// Version
	Version string
}

// Load loads configuration from environment variables
func Load() *Config {
	profile := Profile(getEnv("CONTEXT_PLUS_PROFILE", "local"))

	cfg := &Config{
		Profile: profile,
		Version: "0.1.0",
	}

	// Set defaults based on profile
	switch profile {
	case ProfileProd:
		cfg.APIPort = getEnvInt("API_PORT", 8080)
		cfg.EnableDashboard = getEnvBool("ENABLE_DASHBOARD", false)
		cfg.EnableDebug = false
		cfg.LogLevel = getEnv("LOG_LEVEL", "info")
		cfg.EnableSecurityScan = true
		cfg.EnableRateLimit = true
		cfg.EnableAuth = getEnvBool("ENABLE_AUTH", true)

	case ProfileDev:
		cfg.APIPort = getEnvInt("API_PORT", 8080)
		cfg.EnableDashboard = getEnvBool("ENABLE_DASHBOARD", true)
		cfg.EnableDebug = getEnvBool("ENABLE_DEBUG", true)
		cfg.LogLevel = getEnv("LOG_LEVEL", "debug")
		cfg.EnableSecurityScan = getEnvBool("ENABLE_SECURITY_SCAN", true)
		cfg.EnableRateLimit = getEnvBool("ENABLE_RATE_LIMIT", false)
		cfg.EnableAuth = getEnvBool("ENABLE_AUTH", false)

	default: // local
		cfg.APIPort = getEnvInt("API_PORT", 8080)
		cfg.EnableDashboard = getEnvBool("ENABLE_DASHBOARD", true)
		cfg.EnableDebug = getEnvBool("ENABLE_DEBUG", true)
		cfg.LogLevel = getEnv("LOG_LEVEL", "info")
		cfg.EnableSecurityScan = getEnvBool("ENABLE_SECURITY_SCAN", false)
		cfg.EnableRateLimit = getEnvBool("ENABLE_RATE_LIMIT", false)
		cfg.EnableAuth = getEnvBool("ENABLE_AUTH", false)
	}

	// Common settings (can be overridden)
	cfg.LogDir = getEnv("LOG_DIR", "")
	cfg.DBDir = getEnv("DB_DIR", "")
	cfg.EnableEmbeddings = getEnvBool("ENABLE_EMBEDDINGS", true)
	cfg.EnableLSP = getEnvBool("ENABLE_LSP", true)
	cfg.EnableGit = getEnvBool("ENABLE_GIT", true)

	return cfg
}

// IsProd returns true if running in production mode
func (c *Config) IsProd() bool {
	return c.Profile == ProfileProd
}

// IsDev returns true if running in development mode
func (c *Config) IsDev() bool {
	return c.Profile == ProfileDev
}

// Helper functions
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		value = strings.ToLower(value)
		return value == "true" || value == "1" || value == "yes"
	}
	return defaultValue
}
