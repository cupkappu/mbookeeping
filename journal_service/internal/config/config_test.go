package config

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad(t *testing.T) {
	t.Run("loads config from valid YAML file", func(t *testing.T) {
		// Save and clear env vars that might affect the test
		originalJWT := os.Getenv("JWT_SECRET")
		originalAppPort := os.Getenv("APP_PORT")
		os.Unsetenv("JWT_SECRET")
		os.Unsetenv("APP_PORT")

		// Create a temporary config file
		content := `
app:
  host: "0.0.0.0"
  port: 8080
  env: "test"
clickhouse:
  host: "localhost"
  port: 9000
  database: "testdb"
  username: "user"
  password: "pass"
  dial_timeout: 5s
  max_open_conns: 10
  max_idle_conns: 5
auth:
  jwt_secret: "secret123"
  api_key_header: "X-API-Key"
rateService:
  grpc_endpoint: "localhost:50051"
  http_endpoint: "http://localhost:8081"
  timeout: 10s
  retry_count: 3
`
		tmpFile, err := os.CreateTemp("", "config-*.yaml")
		require.NoError(t, err)
		defer os.Remove(tmpFile.Name())

		_, err = tmpFile.WriteString(content)
		require.NoError(t, err)
		tmpFile.Close()

		cfg, err := Load(tmpFile.Name())

		require.NoError(t, err)
		assert.NotNil(t, cfg)
		assert.Equal(t, "0.0.0.0", cfg.App.Host)
		assert.Equal(t, 8080, cfg.App.Port)
		assert.Equal(t, "test", cfg.App.Env)
		assert.Equal(t, "localhost", cfg.ClickHouse.Host)
		assert.Equal(t, 9000, cfg.ClickHouse.Port)
		assert.Equal(t, "testdb", cfg.ClickHouse.Database)
		assert.Equal(t, 5*time.Second, cfg.ClickHouse.DialTimeout)
		assert.Equal(t, 10, cfg.ClickHouse.MaxOpenConns)
		assert.Equal(t, "secret123", cfg.Auth.JWTSecret)
		assert.Equal(t, "localhost:50051", cfg.RateService.GRPCEndpoint)
		assert.Equal(t, 3, cfg.RateService.RetryCount)

		// Restore env var
		if originalAppPort != "" {
			os.Setenv("APP_PORT", originalAppPort)
		}
		if originalJWT != "" {
			os.Setenv("JWT_SECRET", originalJWT)
		}
	})

	t.Run("returns error when file not found", func(t *testing.T) {
		cfg, err := Load("/non/existent/path.yaml")

		require.Error(t, err)
		assert.Nil(t, cfg)
	})

	t.Run("returns error for invalid YAML", func(t *testing.T) {
		tmpFile, err := os.CreateTemp("", "config-*.yaml")
		require.NoError(t, err)
		defer os.Remove(tmpFile.Name())

		_, err = tmpFile.WriteString("invalid: yaml: content: [")
		require.NoError(t, err)
		tmpFile.Close()

		cfg, err := Load(tmpFile.Name())

		require.Error(t, err)
		assert.Nil(t, cfg)
	})
}

func TestConfig_Structures(t *testing.T) {
	t.Run("AppConfig has correct fields", func(t *testing.T) {
		cfg := AppConfig{
			Host: "localhost",
			Port: 3000,
			Env:  "development",
		}
		assert.Equal(t, "localhost", cfg.Host)
		assert.Equal(t, 3000, cfg.Port)
		assert.Equal(t, "development", cfg.Env)
	})

	t.Run("ClickHouseConfig has correct fields", func(t *testing.T) {
		cfg := ClickHouseConfig{
			Host:         "localhost",
			Port:         9000,
			Database:     "mydb",
			Username:     "user",
			Password:     "pass",
			DialTimeout:  10 * time.Second,
			MaxOpenConns: 20,
			MaxIdleConns: 5,
		}
		assert.Equal(t, "localhost", cfg.Host)
		assert.Equal(t, 9000, cfg.Port)
		assert.Equal(t, "mydb", cfg.Database)
		assert.Equal(t, 20, cfg.MaxOpenConns)
	})

	t.Run("AuthConfig has correct fields", func(t *testing.T) {
		cfg := AuthConfig{
			JWTSecret: "my-secret",
		}
		assert.Equal(t, "my-secret", cfg.JWTSecret)
	})

	t.Run("RateServiceConfig has correct fields", func(t *testing.T) {
		cfg := RateServiceConfig{
			GRPCEndpoint: "localhost:50051",
			HTTPEndpoint: "http://localhost:8081",
			Timeout:      30 * time.Second,
			RetryCount:   5,
		}
		assert.Equal(t, "localhost:50051", cfg.GRPCEndpoint)
		assert.Equal(t, 5, cfg.RetryCount)
	})
}
