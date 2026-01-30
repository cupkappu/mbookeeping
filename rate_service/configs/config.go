package configs

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Redis     RedisConfig      `yaml:"redis"`
	HTTP      HTTPConfig       `yaml:"http"`
	GRPC      GRPCConfig       `yaml:"grpc"`
	Providers []ProviderConfig `yaml:"providers"`
}

type RedisConfig struct {
	Addr     string `yaml:"addr"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
	PoolSize int    `yaml:"pool_size"`
}

type HTTPConfig struct {
	Port int `yaml:"port"`
}

type GRPCConfig struct {
	Port int `yaml:"port"`
}

type ProviderConfig struct {
	Name       string                 `yaml:"name"`
	Type       string                 `yaml:"type"`
	Config     map[string]interface{} `yaml:"config"`
	Currencies []string               `yaml:"currencies"`
}

// Load reads and parses the configuration from a YAML file.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config file: %w", err)
	}

	// Set defaults
	if cfg.Redis.PoolSize == 0 {
		cfg.Redis.PoolSize = 10
	}
	if cfg.HTTP.Port == 0 {
		cfg.HTTP.Port = 8080
	}
	if cfg.GRPC.Port == 0 {
		cfg.GRPC.Port = 50051
	}

	return &cfg, nil
}
