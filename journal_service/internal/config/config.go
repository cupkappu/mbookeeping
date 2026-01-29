package config

import (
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
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
	Env  string `yaml:"env"`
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

	return &cfg, nil
}
