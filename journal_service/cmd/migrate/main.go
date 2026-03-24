package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"strings"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/mbookeeping/journal_service/internal/config"
)

func main() {
	configPath := flag.String("config", "configs/config.yaml", "path to config file")
	tenantID := flag.String("tenant", "", "tenant ID to create schema for")
	dbName := flag.String("db", "", "database name (default: journal_service)")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	if *dbName == "" {
		*dbName = cfg.ClickHouse.Database
	}

	conn, err := clickhouse.Open(&clickhouse.Options{
		Addr: []string{fmt.Sprintf("%s:%d", cfg.ClickHouse.Host, cfg.ClickHouse.Port)},
		Auth: clickhouse.Auth{
			Database: *dbName,
			Username: cfg.ClickHouse.Username,
			Password: cfg.ClickHouse.Password,
		},
	})
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	ctx := context.Background()

	if *tenantID == "" {
		// 创建 tenants 表
		if err := conn.Exec(ctx, `
			CREATE TABLE IF NOT EXISTS journal_service.tenants (
				id String,
				name String,
				created_at DateTime,
				updated_at DateTime,
				PRIMARY KEY (id)
			) ENGINE = ReplacingMergeTree(updated_at)
			ORDER BY id
		`); err != nil {
			log.Fatalf("Failed to create tenants table: %v", err)
		}
		log.Println("Created tenants table")
	} else {
		// 为指定租户创建 schema
		dbName := fmt.Sprintf("tenants_%s", *tenantID)
		if err := conn.Exec(ctx, fmt.Sprintf("CREATE DATABASE IF NOT EXISTS %s", dbName)); err != nil {
			log.Fatalf("Failed to create tenant database: %v", err)
		}
		log.Printf("Created tenant database: %s", dbName)

		// 创建账户表
		if err := conn.Exec(ctx, fmt.Sprintf(`
			CREATE TABLE IF NOT EXISTS %s.accounts (
				id String,
				tenant_id String,
				code String,
				name String,
				type String,
				currency String,
				balance Decimal(18, 4),
				status String,
				created_at DateTime,
				updated_at DateTime,
				PRIMARY KEY (id),
				INDEX idx_code (code) TYPE bloom_filter,
				INDEX idx_type (type) TYPE set(100)
			) ENGINE = ReplacingMergeTree(updated_at)
			ORDER BY (tenant_id, code)
		`, dbName)); err != nil {
			log.Fatalf("Failed to create accounts table: %v", err)
		}
		log.Printf("Created accounts table in %s", dbName)

		// 创建凭证表
		if err := conn.Exec(ctx, fmt.Sprintf(`
			CREATE TABLE IF NOT EXISTS %s.journal_entries (
				id String,
				tenant_id String,
				date Date,
				description String,
				status String,
				created_at DateTime,
				updated_at DateTime,
				PRIMARY KEY (id),
				INDEX idx_date (date) TYPE minmax,
				INDEX idx_status (status) TYPE set(3)
			) ENGINE = ReplacingMergeTree(updated_at)
			ORDER BY (tenant_id, date, id)
		`, dbName)); err != nil {
			log.Fatalf("Failed to create journal_entries table: %v", err)
		}
		log.Printf("Created journal_entries table in %s", dbName)

		// 创建分录表
		if err := conn.Exec(ctx, fmt.Sprintf(`
			CREATE TABLE IF NOT EXISTS %s.journal_lines (
				id String,
				entry_id String,
				tenant_id String,
				account_id String,
				direction String,
				amount Decimal(18, 4),
				currency String,
				created_at DateTime,
				PRIMARY KEY (entry_id, account_id, direction),
				INDEX idx_entry (entry_id) TYPE bloom_filter,
				INDEX idx_account (account_id) TYPE bloom_filter
			) ENGINE = ReplacingMergeTree(created_at)
			ORDER BY (entry_id, account_id, direction)
		`, dbName)); err != nil {
			log.Fatalf("Failed to create journal_lines table: %v", err)
		}
		log.Printf("Created journal_lines table in %s", dbName)

		// 检查是否有 "all" 关键字用于所有任务
		if strings.Contains(*tenantID, "all") {
			log.Println("Note: Use -tenant <tenant_id> for specific tenant, not 'all'")
		}
	}
}
