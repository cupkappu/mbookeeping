package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/mbookeeping/journal_service/internal/config"
)

func openClickHouseConn(cfg *config.ClickHouseConfig, settings clickhouse.Settings) (clickhouse.Conn, error) {
	baseOptions := clickhouse.Options{
		Addr: []string{fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)},
		Auth: clickhouse.Auth{
			Database: cfg.Database,
			Username: cfg.Username,
			Password: cfg.Password,
		},
		DialTimeout: cfg.DialTimeout,
		Settings:    settings,
	}

	conn, err := openAndPingClickHouse(baseOptions)
	if err == nil {
		return conn, nil
	}

	if !shouldRetryWithoutPassword(cfg, err) {
		return nil, err
	}

	fallbackOptions := baseOptions
	fallbackOptions.Auth.Password = ""

	fallbackConn, fallbackErr := openAndPingClickHouse(fallbackOptions)
	if fallbackErr == nil {
		return fallbackConn, nil
	}

	return nil, fmt.Errorf("clickhouse auth retry failed after configured password error (%v): %w", err, fallbackErr)
}

func openAndPingClickHouse(options clickhouse.Options) (clickhouse.Conn, error) {
	conn, err := clickhouse.Open(&options)
	if err != nil {
		return nil, fmt.Errorf("open clickhouse connection: %w", err)
	}

	timeout := options.DialTimeout
	if timeout <= 0 {
		timeout = 5 * time.Second
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	if err := conn.Ping(ctx); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("ping clickhouse: %w", err)
	}

	return conn, nil
}

func shouldRetryWithoutPassword(cfg *config.ClickHouseConfig, err error) bool {
	return cfg != nil &&
		cfg.Username == "default" &&
		cfg.Password != "" &&
		isClickHouseAuthError(err)
}

func isClickHouseAuthError(err error) bool {
	if err == nil {
		return false
	}

	message := strings.ToLower(err.Error())
	return strings.Contains(message, "authentication failed") ||
		strings.Contains(message, "authentication_failed") ||
		strings.Contains(message, "password is incorrect")
}
