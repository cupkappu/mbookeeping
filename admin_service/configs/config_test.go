package configs

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad_DefaultValues(t *testing.T) {
	configContent := `
database:
  host: "localhost"
  port: 5432
  user: "test"
  password: "test"
  name: "test_db"
`
	tmpFile, err := os.CreateTemp("", "config-*.yaml")
	require.NoError(t, err)
	defer os.Remove(tmpFile.Name())
	tmpFile.WriteString(configContent)
	tmpFile.Close()

	cfg, err := Load(tmpFile.Name())
	require.NoError(t, err)
	assert.Equal(t, "localhost", cfg.Database.Host)
	assert.Equal(t, 25, cfg.Database.MaxOpenConns)
	assert.Equal(t, 5, cfg.Database.MaxIdleConns)
	assert.Equal(t, 5*time.Minute, cfg.Database.ConnMaxLifetime)
	assert.Equal(t, "disable", cfg.Database.SSLMode)
	assert.Equal(t, 8080, cfg.HTTP.Port)
	assert.Equal(t, 50056, cfg.GRPC.Port)
}

func TestLoad_CustomValues(t *testing.T) {
	configContent := `
database:
  host: "custom-host"
  port: 5433
  user: "custom_user"
  password: "custom_pass"
  name: "custom_db"
  sslmode: "require"
  max_open_conns: 50
  max_idle_conns: 10
  conn_max_lifetime: 10m

http:
  port: 9090

grpc:
  port: 50060
`
	tmpFile, err := os.CreateTemp("", "config-*.yaml")
	require.NoError(t, err)
	defer os.Remove(tmpFile.Name())
	tmpFile.WriteString(configContent)
	tmpFile.Close()

	cfg, err := Load(tmpFile.Name())
	require.NoError(t, err)
	assert.Equal(t, "custom-host", cfg.Database.Host)
	assert.Equal(t, 5433, cfg.Database.Port)
	assert.Equal(t, "custom_user", cfg.Database.User)
	assert.Equal(t, "custom_pass", cfg.Database.Password)
	assert.Equal(t, "custom_db", cfg.Database.Name)
	assert.Equal(t, "require", cfg.Database.SSLMode)
	assert.Equal(t, 50, cfg.Database.MaxOpenConns)
	assert.Equal(t, 10, cfg.Database.MaxIdleConns)
	assert.Equal(t, 10*time.Minute, cfg.Database.ConnMaxLifetime)
	assert.Equal(t, 9090, cfg.HTTP.Port)
	assert.Equal(t, 50060, cfg.GRPC.Port)
}

func TestLoad_FileNotFound(t *testing.T) {
	_, err := Load("nonexistent.yaml")
	assert.Error(t, err)
}

func TestDatabaseConfig_GetDSN(t *testing.T) {
	cfg := &DatabaseConfig{
		Host:     "localhost",
		Port:     5432,
		User:     "user",
		Password: "pass",
		Name:     "dbname",
		SSLMode:  "disable",
	}
	dsn := cfg.GetDSN()
	expected := "host=localhost port=5432 user=user password=pass dbname=dbname sslmode=disable"
	assert.Equal(t, expected, dsn)
}
