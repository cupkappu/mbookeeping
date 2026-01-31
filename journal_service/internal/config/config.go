package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	App          AppConfig          `yaml:"app"`
	ClickHouse   ClickHouseConfig   `yaml:"clickhouse"`
	Auth         AuthConfig         `yaml:"auth"`
	RateService  RateServiceConfig  `yaml:"rateService"`
}

type AppConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	GRPCPort int    `yaml:"grpc_port"`
	Env      string `yaml:"env"`
}

type ClickHouseConfig struct {
	Host         string        `yaml:"host"`
	Port         int           `yaml:"port"`
	Database     string        `yaml:"database"`
	Username     string        `yaml:"username"`
	Password     string        `yaml:"password"`
	DialTimeout  time.Duration `yaml:"dial_timeout"`
	MaxOpenConns int           `yaml:"max_open_conns"`
	MaxIdleConns int           `yaml:"max_idle_conns"`
}

type AuthConfig struct {
	JWTSecret    string `yaml:"jwt_secret"`
	APIKeyHeader string `yaml:"api_key_header"`
}

type RateServiceConfig struct {
	GRPCEndpoint string        `yaml:"grpc_endpoint"`
	HTTPEndpoint string        `yaml:"http_endpoint"`
	Timeout      time.Duration `yaml:"timeout"`
	RetryCount   int           `yaml:"retry_count"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	// Apply environment variable overrides
	cfg.applyEnvOverrides()

	return &cfg, nil
}

// applyEnvOverrides overrides config values from environment variables
func (c *Config) applyEnvOverrides() {
	// App config
	if v := os.Getenv("APP_HOST"); v != "" {
		c.App.Host = v
	}
	if v := os.Getenv("APP_PORT"); v != "" {
		fmt.Sscanf(v, "%d", &c.App.Port)
	}
	if v := os.Getenv("APP_ENV"); v != "" {
		c.App.Env = v
	}

	// ClickHouse config
	if v := os.Getenv("CLICKHOUSE_HOST"); v != "" {
		c.ClickHouse.Host = v
	}
	if v := os.Getenv("CLICKHOUSE_PORT"); v != "" {
		fmt.Sscanf(v, "%d", &c.ClickHouse.Port)
	}
	if v := os.Getenv("CLICKHOUSE_DATABASE"); v != "" {
		c.ClickHouse.Database = v
	}
	if v := os.Getenv("CLICKHOUSE_USERNAME"); v != "" {
		c.ClickHouse.Username = v
	}
	if v := os.Getenv("CLICKHOUSE_PASSWORD"); v != "" {
		c.ClickHouse.Password = v
	}

	// Auth config
	if v := os.Getenv("JWT_SECRET"); v != "" {
		c.Auth.JWTSecret = v
	}
	if v := os.Getenv("API_KEY_HEADER"); v != "" {
		c.Auth.APIKeyHeader = v
	}

	// Rate service config
	if v := os.Getenv("RATE_SERVICE_GRPC_ENDPOINT"); v != "" {
		c.RateService.GRPCEndpoint = v
	}
	if v := os.Getenv("RATE_SERVICE_HTTP_ENDPOINT"); v != "" {
		c.RateService.HTTPEndpoint = v
	}
}
