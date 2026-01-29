package repository

import (
	"context"
	"fmt"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/mbookeeping/journal_service/internal/config"
)

type ClickHouseRepo struct {
	db       clickhouse.Conn
	tenantID string
}

func NewClickHouseRepo(cfg *config.ClickHouseConfig, tenantID string) (*ClickHouseRepo, error) {
	conn, err := clickhouse.Open(&clickhouse.Options{
		Addr: []string{fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)},
		Auth: clickhouse.Auth{
			Database: cfg.Database,
			Username: cfg.Username,
			Password: cfg.Password,
		},
		DialTimeout: cfg.DialTimeout,
		Settings: clickhouse.Settings{
			"max_open_conns": cfg.MaxOpenConns,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to clickhouse: %w", err)
	}

	if err := conn.Ping(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to ping clickhouse: %w", err)
	}

	return &ClickHouseRepo{
		db:       conn,
		tenantID: tenantID,
	}, nil
}

func (r *ClickHouseRepo) Close() error {
	return r.db.Close()
}

func (r *ClickHouseRepo) DB() clickhouse.Conn {
	return r.db
}

func (r *ClickHouseRepo) TenantID() string {
	return r.tenantID
}

// Exec 执行 SQL（用于 migrations）
func (r *ClickHouseRepo) Exec(ctx context.Context, query string, args ...interface{}) error {
	return r.db.Exec(ctx, query, args...)
}

// CreateDatabase 创建数据库
func (r *ClickHouseRepo) CreateDatabase(ctx context.Context, dbName string) error {
	return r.db.Exec(ctx, fmt.Sprintf("CREATE DATABASE IF NOT EXISTS %s", dbName))
}
