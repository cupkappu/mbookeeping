package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config represents the application configuration
type Config struct {
	App      AppConfig      `yaml:"app"`
	Database DatabaseConfig `yaml:"database"`
	Journal  JournalConfig  `yaml:"journal"`
	Rate     RateConfig     `yaml:"rate"`
	Logging  LoggingConfig  `yaml:"logging"`
}

// AppConfig contains application settings
type AppConfig struct {
	HTTPPort int `yaml:"http_port"`
	GRPCPort int `yaml:"grpc_port"`
}

// DatabaseConfig contains database connection settings
type DatabaseConfig struct {
	Host        string `yaml:"host"`
	Port        int    `yaml:"port"`
	Username    string `yaml:"username"`
	Password    string `yaml:"password"`
	Name        string `yaml:"name"`
	TablePrefix string `yaml:"table_prefix"`
	SSLMode     string `yaml:"sslmode"`
}

// JournalConfig contains journal service connection settings
type JournalConfig struct {
	GRPCAddr string `yaml:"grpc_addr"`
}

// RateConfig contains rate service connection settings
type RateConfig struct {
	GRPCAddr string `yaml:"grpc_addr"`
}

// LoggingConfig contains logging settings
type LoggingConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
}

// Load loads configuration from a YAML file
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

// applyEnvOverrides applies environment variable overrides to the configuration
func (c *Config) applyEnvOverrides() {
	if host := os.Getenv("DB_HOST"); host != "" {
		c.Database.Host = host
	}
	if port := os.Getenv("DB_PORT"); port != "" {
		var p int
		if _, err := fmt.Sscanf(port, "%d", &p); err == nil {
			c.Database.Port = p
		}
	}
	if user := os.Getenv("DB_USER"); user != "" {
		c.Database.Username = user
	}
	if pass := os.Getenv("DB_PASSWORD"); pass != "" {
		c.Database.Password = pass
	}
	if name := os.Getenv("DB_NAME"); name != "" {
		c.Database.Name = name
	}
	if prefix := os.Getenv("DB_TABLE_PREFIX"); prefix != "" {
		c.Database.TablePrefix = prefix
	}
	if journalAddr := os.Getenv("JOURNAL_GRPC_ADDR"); journalAddr != "" {
		c.Journal.GRPCAddr = journalAddr
	} else if journalAddr := os.Getenv("JOURNAL_SERVICE_ADDR"); journalAddr != "" {
		c.Journal.GRPCAddr = journalAddr
	}
	if rateAddr := os.Getenv("RATE_GRPC_ADDR"); rateAddr != "" {
		c.Rate.GRPCAddr = rateAddr
	} else if rateAddr := os.Getenv("RATE_SERVICE_ADDR"); rateAddr != "" {
		c.Rate.GRPCAddr = rateAddr
	}
}
