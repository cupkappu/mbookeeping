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
	// Note: connMaxLifetime parsing would go here in production

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return db, nil
}

// InitDB creates the required tables if they don't exist
func InitDB(db *sql.DB) error {
	// Create tenants table (no prefix for identity_service)
	tenantsTable := `
		CREATE TABLE IF NOT EXISTS tenants (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			name VARCHAR(255) NOT NULL,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		)`

	if _, err := db.Exec(tenantsTable); err != nil {
		return fmt.Errorf("create tenants table: %w", err)
	}

	// Create users table (no prefix for identity_service)
	usersTable := `
		CREATE TABLE IF NOT EXISTS users (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			tenant_id UUID REFERENCES tenants(id) ON DELETE CASCADE,
			email VARCHAR(255) NOT NULL UNIQUE,
			name VARCHAR(255) NOT NULL DEFAULT '',
			preferred_currency VARCHAR(3) NOT NULL DEFAULT 'HKD',
			password_hash VARCHAR(255) NOT NULL,
			status VARCHAR(50) DEFAULT 'ACTIVE',
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		)`

	if _, err := db.Exec(usersTable); err != nil {
		return fmt.Errorf("create users table: %w", err)
	}

	return nil
}
