//go:build e2e
// +build e2e

package e2e

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/mbookeeping/journal_service/internal/config"
	"github.com/mbookeeping/journal_service/internal/repository"
)

var (
	testBaseURL   = resolveTestBaseURL()
	testJWTSecret = resolveTestJWTSecret()
)

// TestMain handles test setup and teardown
func TestMain(m *testing.M) {
	// Check if the server is running
	client := NewClient(testBaseURL)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, testBaseURL+"/health", nil)
	if err != nil {
		fmt.Printf("FATAL: Failed to create request: %v\n", err)
		os.Exit(1)
	}

	resp, err := client.http.Do(req)
	if err != nil || resp == nil || resp.StatusCode != http.StatusOK {
		fmt.Printf("FATAL: Journal service health check failed at %s/health\n", testBaseURL)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
		} else {
			fmt.Printf("HTTP status: %d\n", resp.StatusCode)
		}
		fmt.Println("Set JOURNAL_E2E_BASE_URL if the service is reachable via a non-default address.")
		os.Exit(1)
	}
	if resp != nil {
		resp.Body.Close()
	}

	// Run tests
	code := m.Run()

	os.Exit(code)
}

// setupTestTenant creates a new test tenant with its tables
func setupTestTenant(t *testing.T) (*E2EClient, func()) {
	t.Helper()

	// Generate unique tenant ID
	tenantID := fmt.Sprintf("e2e-test-%d", time.Now().UnixNano())

	// Create client with JWT auth
	client := NewClient(testBaseURL).WithJWT(tenantID, testJWTSecret)

	// Load config for database connection
	cfg, err := config.Load("configs/config_test.yaml")
	if err != nil {
		cfg, _ = config.Load("../../configs/config_test.yaml")
	}
	if cfg == nil {
		// Use defaults
		cfg = &config.Config{
			ClickHouse: config.ClickHouseConfig{
				Host:     defaultClickHouseHost(),
				Port:     9000,
				Database: "journal_service_test",
			},
		}
	}

	// Create tenant tables
	if err := createTenantTables(tenantID, cfg); err != nil {
		t.Fatalf("Failed to create tenant tables: %v", err)
	}

	cleanup := func() {
		dropTenantTables(tenantID, cfg)
	}

	return client, cleanup
}

// createTenantTables creates the database tables for a tenant
func createTenantTables(tenantID string, cfg *config.Config) error {
	if cfg == nil {
		cfg = &config.Config{
			ClickHouse: config.ClickHouseConfig{
				Host:     defaultClickHouseHost(),
				Port:     9000,
				Database: "journal_service_test",
			},
		}
	}

	db, err := repository.NewClickHouseDB(&cfg.ClickHouse)
	if err != nil {
		return fmt.Errorf("failed to connect to ClickHouse: %w", err)
	}
	defer db.Close()

	ctx := context.Background()

	// Create tenant database
	dbName := fmt.Sprintf("`tenants_%s`", tenantID)
	if err := db.Exec(ctx, fmt.Sprintf("CREATE DATABASE IF NOT EXISTS %s", dbName)); err != nil {
		return fmt.Errorf("failed to create database: %w", err)
	}

	// Verify the database was created
	var count uint64
	plainDBName := fmt.Sprintf("tenants_%s", tenantID)
	if err := db.QueryRow(ctx, "SELECT count() FROM system.databases WHERE name = ?", plainDBName).Scan(&count); err != nil {
		return fmt.Errorf("failed to verify database creation: %w", err)
	}
	if count == 0 {
		return fmt.Errorf("database was not created: %s", dbName)
	}

	// Create accounts table
	accountsTable := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s.accounts (
			id String,
			tenant_id String,
			code String,
			name String,
			type String,
			currency String,
			balance Decimal(18, 4),
			status String,
			created_at DateTime64(3),
			updated_at DateTime64(3)
		) ENGINE = ReplacingMergeTree(updated_at)
		ORDER BY (tenant_id, id)
	`, dbName)

	if err := db.Exec(ctx, accountsTable); err != nil {
		return fmt.Errorf("failed to create accounts table: %w", err)
	}

	// Create journal_entries table
	entriesTable := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s.journal_entries (
			id String,
			tenant_id String,
			date Date,
			description String,
			status String,
			dr_total Decimal(18, 4),
			cr_total Decimal(18, 4),
			created_at DateTime64(3),
			updated_at DateTime64(3)
		) ENGINE = ReplacingMergeTree(updated_at)
		ORDER BY (tenant_id, date, id)
	`, dbName)

	if err := db.Exec(ctx, entriesTable); err != nil {
		return fmt.Errorf("failed to create journal_entries table: %w", err)
	}

	// Create journal_lines table
	linesTable := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s.journal_lines (
			id String,
			entry_id String,
			tenant_id String,
			account_id String,
			direction String,
			amount Decimal(18, 4),
			currency String,
			created_at DateTime64(3)
		) ENGINE = ReplacingMergeTree(created_at)
		ORDER BY (entry_id, id)
	`, dbName)

	if err := db.Exec(ctx, linesTable); err != nil {
		return fmt.Errorf("failed to create journal_lines table: %w", err)
	}

	return nil
}

// dropTenantTables drops the tenant database and tables
func dropTenantTables(tenantID string, cfg *config.Config) {
	if cfg == nil {
		cfg = &config.Config{
			ClickHouse: config.ClickHouseConfig{
				Host:     defaultClickHouseHost(),
				Port:     9000,
				Database: "journal_service_test",
			},
		}
	}

	db, err := repository.NewClickHouseDB(&cfg.ClickHouse)
	if err != nil {
		return
	}
	defer db.Close()

	ctx := context.Background()
	dbName := fmt.Sprintf("`tenants_%s`", tenantID)
	db.Exec(ctx, fmt.Sprintf("DROP DATABASE IF EXISTS %s", dbName))
}

// createMultiTenantClients creates clients for two different tenants
func createMultiTenantClients(t *testing.T) (*E2EClient, *E2EClient, func()) {
	t.Helper()

	tenantA := fmt.Sprintf("e2e-tenant-a-%d", time.Now().UnixNano())
	tenantB := fmt.Sprintf("e2e-tenant-b-%d", time.Now().UnixNano())

	clientA := NewClient(testBaseURL).WithJWT(tenantA, testJWTSecret)
	clientB := NewClient(testBaseURL).WithJWT(tenantB, testJWTSecret)

	// Load config
	cfg, err := config.Load("configs/config_test.yaml")
	if err != nil {
		cfg, _ = config.Load("../../configs/config_test.yaml")
	}
	if cfg == nil {
		cfg = &config.Config{
			ClickHouse: config.ClickHouseConfig{
				Host:     defaultClickHouseHost(),
				Port:     9000,
				Database: "journal_service_test",
			},
		}
	}

	// Create tables for both tenants
	createTenantTables(tenantA, cfg)
	createTenantTables(tenantB, cfg)

	cleanup := func() {
		dropTenantTables(tenantA, cfg)
		dropTenantTables(tenantB, cfg)
	}

	return clientA, clientB, cleanup
}

func defaultClickHouseHost() string {
	if host := os.Getenv("CLICKHOUSE_HOST"); host != "" {
		return host
	}
	if os.Getenv("CI") != "" {
		return "localhost"
	}
	return "localhost"
}

func resolveTestBaseURL() string {
	if baseURL := strings.TrimSpace(os.Getenv("JOURNAL_E2E_BASE_URL")); baseURL != "" {
		return strings.TrimRight(baseURL, "/")
	}
	return "http://localhost:8081"
}

func resolveTestJWTSecret() string {
	if secret := strings.TrimSpace(os.Getenv("JOURNAL_E2E_JWT_SECRET")); secret != "" {
		return secret
	}
	if secret := strings.TrimSpace(os.Getenv("JWT_SECRET")); secret != "" {
		return secret
	}
	return "test-jwt-secret-key"
}
