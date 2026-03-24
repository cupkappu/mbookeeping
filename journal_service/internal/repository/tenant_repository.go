package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/google/uuid"
	"github.com/mbookeeping/journal_service/internal/models"
)

const (
	tenantsTable = "`%s`.`tenants`"
)

// TenantRepository handles tenant operations in the shared database
type TenantRepository struct {
	db       clickhouse.Conn
	database string
}

// NewTenantRepository creates a new tenant repository
func NewTenantRepository(db clickhouse.Conn, database string) *TenantRepository {
	return &TenantRepository{
		db:       db,
		database: database,
	}
}

// Create creates a new tenant and initializes its database tables
func (r *TenantRepository) Create(ctx context.Context, tenant *models.Tenant) error {
	if tenant.ID == "" {
		tenant.ID = uuid.New().String()
	}
	now := time.Now()
	tenant.CreatedAt = now
	tenant.UpdatedAt = now

	// Insert tenant into the shared tenants table
	query := fmt.Sprintf(`
		INSERT INTO %s (id, name, created_at, updated_at)
		VALUES (?, ?, ?, ?)
	`, fmt.Sprintf(tenantsTable, r.database))

	if err := r.db.Exec(ctx, query, tenant.ID, tenant.Name, tenant.CreatedAt, tenant.UpdatedAt); err != nil {
		return fmt.Errorf("failed to insert tenant: %w", err)
	}

	// Create tenant-specific database and tables
	if err := r.createTenantDatabase(ctx, tenant.ID); err != nil {
		return fmt.Errorf("failed to create tenant database: %w", err)
	}

	return nil
}

// createTenantDatabase creates the tenant's database and tables
func (r *TenantRepository) createTenantDatabase(ctx context.Context, tenantID string) error {
	dbName := fmt.Sprintf("tenants_%s", tenantID)

	// Create database
	if err := r.db.Exec(ctx, fmt.Sprintf("CREATE DATABASE IF NOT EXISTS `%s`", dbName)); err != nil {
		return fmt.Errorf("failed to create database: %w", err)
	}

	// Create accounts table
	accountsTable := fmt.Sprintf("`%s`.`accounts`", dbName)
	if err := r.db.Exec(ctx, fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s (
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
		ORDER BY (tenant_id, code)
		PRIMARY KEY (tenant_id, code)
	`, accountsTable)); err != nil {
		return fmt.Errorf("failed to create accounts table: %w", err)
	}

	// Create journal_entries table
	entriesTable := fmt.Sprintf("`%s`.`journal_entries`", dbName)
	if err := r.db.Exec(ctx, fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s (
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
		PRIMARY KEY (tenant_id, date, id)
	`, entriesTable)); err != nil {
		return fmt.Errorf("failed to create journal_entries table: %w", err)
	}

	// Create journal_lines table
	linesTable := fmt.Sprintf("`%s`.`journal_lines`", dbName)
	if err := r.db.Exec(ctx, fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s (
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
		PRIMARY KEY (entry_id, id)
	`, linesTable)); err != nil {
		return fmt.Errorf("failed to create journal_lines table: %w", err)
	}

	return nil
}

// GetByID retrieves a tenant by ID
func (r *TenantRepository) GetByID(ctx context.Context, id string) (*models.Tenant, error) {
	query := fmt.Sprintf(`
		SELECT id, name, created_at, updated_at
		FROM %s
		WHERE id = ?
	`, fmt.Sprintf(tenantsTable, r.database))

	var tenant models.Tenant
	err := r.db.QueryRow(ctx, query, id).Scan(
		&tenant.ID,
		&tenant.Name,
		&tenant.CreatedAt,
		&tenant.UpdatedAt,
	)
	if err != nil {
		if err.Error() == "sql: no rows in result set" {
			return nil, nil
		}
		return nil, err
	}

	return &tenant, nil
}

// List retrieves all tenants
func (r *TenantRepository) List(ctx context.Context) ([]*models.Tenant, error) {
	query := fmt.Sprintf(`
		SELECT id, name, created_at, updated_at
		FROM %s
		ORDER BY created_at DESC
	`, fmt.Sprintf(tenantsTable, r.database))

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tenants []*models.Tenant
	for rows.Next() {
		var tenant models.Tenant
		if err := rows.Scan(
			&tenant.ID,
			&tenant.Name,
			&tenant.CreatedAt,
			&tenant.UpdatedAt,
		); err != nil {
			return nil, err
		}
		tenants = append(tenants, &tenant)
	}

	return tenants, rows.Err()
}
