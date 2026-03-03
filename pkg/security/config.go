package security

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds all security-related configuration
type Config struct {
	// JWT Configuration
	JWTSecret          string
	JWTAccessTokenTTL  time.Duration
	JWTRefreshTokenTTL time.Duration
	JWTIssuer          string
	JWTAudience        string

	// Rate Limiting
	RateLimitEnabled  bool
	RateLimitRequests int
	RateLimitWindow   time.Duration

	// CORS
	CORSAllowedOrigins   []string
	CORSAllowedMethods   []string
	CORSAllowedHeaders   []string
	CORSAllowCredentials bool

	// Database
	DBMaxOpenConns    int
	DBMaxIdleConns    int
	DBConnMaxLifetime time.Duration

	// Audit
	AuditEnabled  bool
	AuditLogLevel string
}

// LoadConfig loads security configuration from environment variables
func LoadConfig() (*Config, error) {
	config := &Config{
		JWTSecret:            getEnv("JWT_SECRET", ""),
		JWTAccessTokenTTL:    getDurationEnv("JWT_ACCESS_TOKEN_TTL", 24*time.Hour),
		JWTRefreshTokenTTL:   getDurationEnv("JWT_REFRESH_TOKEN_TTL", 7*24*time.Hour),
		JWTIssuer:            getEnv("JWT_ISSUER", "identity_service"),
		JWTAudience:          getEnv("JWT_AUDIENCE", "accounting_services"),
		RateLimitEnabled:     getBoolEnv("RATE_LIMIT_ENABLED", true),
		RateLimitRequests:    getIntEnv("RATE_LIMIT_REQUESTS", 100),
		RateLimitWindow:      getDurationEnv("RATE_LIMIT_WINDOW", time.Minute),
		CORSAllowedOrigins:   getStringSliceEnv("CORS_ALLOWED_ORIGINS", []string{}),
		CORSAllowedMethods:   getStringSliceEnv("CORS_ALLOWED_METHODS", []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}),
		CORSAllowedHeaders:   getStringSliceEnv("CORS_ALLOWED_HEADERS", []string{"Content-Type", "Authorization", "X-API-Key"}),
		CORSAllowCredentials: getBoolEnv("CORS_ALLOW_CREDENTIALS", false),
		DBMaxOpenConns:       getIntEnv("DB_MAX_OPEN_CONNS", 25),
		DBMaxIdleConns:       getIntEnv("DB_MAX_IDLE_CONNS", 10),
		DBConnMaxLifetime:    getDurationEnv("DB_CONN_MAX_LIFETIME", 30*time.Minute),
		AuditEnabled:         getBoolEnv("AUDIT_ENABLED", true),
		AuditLogLevel:        getEnv("AUDIT_LOG_LEVEL", "info"),
	}

	// Validate critical configuration
	if config.JWTSecret == "" {
		return nil, ErrMissingJWTSecret
	}

	if len(config.JWTSecret) < 32 {
		return nil, ErrWeakJWTSecret
	}

	// Check for default/placeholder secrets
	if isDefaultSecret(config.JWTSecret) {
		return nil, ErrDefaultJWTSecret
	}

	return config, nil
}

// Helper functions for environment variable parsing
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getBoolEnv(key string, defaultValue bool) bool {
	value := os.Getenv(key)
	switch value {
	case "true", "1", "yes":
		return true
	case "false", "0", "no":
		return false
	default:
		return defaultValue
	}
}

func getIntEnv(key string, defaultValue int) int {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	if i, err := strconv.Atoi(value); err == nil {
		return i
	}
	return defaultValue
}

func getDurationEnv(key string, defaultValue time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	if d, err := time.ParseDuration(value); err == nil {
		return d
	}
	return defaultValue
}

func getStringSliceEnv(key string, defaultValue []string) []string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	// Parse comma-separated values, trimming whitespace
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

func isDefaultSecret(secret string) bool {
	defaults := []string{
		"your-super-secret-jwt-key-change-in-production",
		"test-jwt-secret-key",
		"secret",
		"jwt-secret",
		"change-me",
	}

	for _, d := range defaults {
		if secret == d {
			return true
		}
	}
	return false
}
