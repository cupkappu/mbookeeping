package repository

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

// NewDB creates a new database connection
func NewDB(dsn string, maxOpenConns, maxIdleConns int, connMaxLifetime string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	db.SetMaxOpenConns(maxOpenConns)
	db.SetMaxIdleConns(maxIdleConns)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return db, nil
}

// InitDB creates the required tables if they don't exist
func InitDB(db *sql.DB) error {
	// Create tenants table
	tenantsTable := `
		CREATE TABLE IF NOT EXISTS tenants (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			name VARCHAR(255) NOT NULL,
			plan VARCHAR(50) DEFAULT 'free',
			status VARCHAR(50) DEFAULT 'active',
			settings JSONB DEFAULT '{}',
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		)`
	if _, err := db.Exec(tenantsTable); err != nil {
		return fmt.Errorf("create tenants table: %w", err)
	}

	// Create roles table
	rolesTable := `
		CREATE TABLE IF NOT EXISTS roles (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			code VARCHAR(100) NOT NULL,
			name VARCHAR(255) NOT NULL,
			description TEXT,
			tenant_id UUID REFERENCES tenants(id) ON DELETE CASCADE,
			status VARCHAR(50) DEFAULT 'active',
			permissions TEXT[] DEFAULT '{}',
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			UNIQUE(code, tenant_id)
		)`
	if _, err := db.Exec(rolesTable); err != nil {
		return fmt.Errorf("create roles table: %w", err)
	}

	// Create permissions table
	permissionsTable := `
		CREATE TABLE IF NOT EXISTS permissions (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			code VARCHAR(100) NOT NULL UNIQUE,
			name VARCHAR(255) NOT NULL,
			description TEXT,
			resource VARCHAR(100) NOT NULL,
			action VARCHAR(100) NOT NULL,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		)`
	if _, err := db.Exec(permissionsTable); err != nil {
		return fmt.Errorf("create permissions table: %w", err)
	}

	// Create audit_logs table
	auditLogsTable := `
		CREATE TABLE IF NOT EXISTS audit_logs (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id UUID,
			tenant_id UUID REFERENCES tenants(id) ON DELETE CASCADE,
			action VARCHAR(50) NOT NULL,
			resource VARCHAR(100) NOT NULL,
			resource_id VARCHAR(255),
			old_value JSONB,
			new_value JSONB,
			ip_address VARCHAR(45),
			user_agent TEXT,
			metadata JSONB DEFAULT '{}',
			timestamp TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		)`
	if _, err := db.Exec(auditLogsTable); err != nil {
		return fmt.Errorf("create audit_logs table: %w", err)
	}

	// Create indexes
	indexes := []string{
		`CREATE INDEX IF NOT EXISTS idx_roles_tenant ON roles(tenant_id)`,
		`CREATE INDEX IF NOT EXISTS idx_audit_logs_tenant ON audit_logs(tenant_id)`,
		`CREATE INDEX IF NOT EXISTS idx_audit_logs_user ON audit_logs(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_audit_logs_timestamp ON audit_logs(timestamp)`,
		`CREATE INDEX IF NOT EXISTS idx_permissions_resource ON permissions(resource)`,
	}
	for _, idx := range indexes {
		if _, err := db.Exec(idx); err != nil {
			return fmt.Errorf("create index: %w", err)
		}
	}

	return nil
}
