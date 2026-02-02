package repository

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"admin_service/internal/models"

	_ "github.com/lib/pq"
)

// TenantRepository handles tenant database operations
type TenantRepository struct {
	db *sql.DB
}

// NewTenantRepository creates a new tenant repository
func NewTenantRepository(db *sql.DB) *TenantRepository {
	return &TenantRepository{db: db}
}

// Create creates a new tenant
func (r *TenantRepository) Create(tenant *models.Tenant) error {
	settingsJSON, err := json.Marshal(tenant.Settings)
	if err != nil {
		return fmt.Errorf("marshal settings: %w", err)
	}

	query := `
		INSERT INTO tenants (id, name, plan, status, settings, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err = r.db.Exec(query,
		tenant.ID,
		tenant.Name,
		tenant.Plan,
		tenant.Status,
		settingsJSON,
		tenant.CreatedAt,
		tenant.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create tenant: %w", err)
	}
	return nil
}

// GetByID retrieves a tenant by ID
func (r *TenantRepository) GetByID(id string) (*models.Tenant, error) {
	query := `
		SELECT id, name, plan, status, settings, created_at, updated_at
		FROM tenants WHERE id = $1
	`
	var tenant models.Tenant
	var settingsJSON []byte
	err := r.db.QueryRow(query, id).Scan(
		&tenant.ID,
		&tenant.Name,
		&tenant.Plan,
		&tenant.Status,
		&settingsJSON,
		&tenant.CreatedAt,
		&tenant.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrTenantNotFound
		}
		return nil, fmt.Errorf("get tenant by id: %w", err)
	}

	if err := json.Unmarshal(settingsJSON, &tenant.Settings); err != nil {
		return nil, fmt.Errorf("unmarshal settings: %w", err)
	}

	return &tenant, nil
}

// Update updates an existing tenant
func (r *TenantRepository) Update(tenant *models.Tenant) error {
	settingsJSON, err := json.Marshal(tenant.Settings)
	if err != nil {
		return fmt.Errorf("marshal settings: %w", err)
	}

	query := `
		UPDATE tenants SET name = $1, plan = $2, status = $3, settings = $4, updated_at = $5
		WHERE id = $6
	`
	tenant.UpdatedAt = tenant.UpdatedAt.UTC()
	_, err = r.db.Exec(query, tenant.Name, tenant.Plan, tenant.Status, settingsJSON, tenant.UpdatedAt, tenant.ID)
	if err != nil {
		return fmt.Errorf("update tenant: %w", err)
	}
	return nil
}

// UpdateStatus updates only the status of a tenant
func (r *TenantRepository) UpdateStatus(id string, status models.TenantStatus) error {
	query := `UPDATE tenants SET status = $1, updated_at = $2 WHERE id = $3`
	_, err := r.db.Exec(query, status, sql.NullString{String: "", Valid: false}, id)
	if err != nil {
		return fmt.Errorf("update tenant status: %w", err)
	}
	return nil
}

// List retrieves all tenants
func (r *TenantRepository) List() ([]*models.Tenant, error) {
	query := `
		SELECT id, name, plan, status, settings, created_at, updated_at
		FROM tenants ORDER BY created_at DESC
	`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("list tenants: %w", err)
	}
	defer rows.Close()

	var tenants []*models.Tenant
	for rows.Next() {
		var tenant models.Tenant
		var settingsJSON []byte
		if err := rows.Scan(
			&tenant.ID,
			&tenant.Name,
			&tenant.Plan,
			&tenant.Status,
			&settingsJSON,
			&tenant.CreatedAt,
			&tenant.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan tenant: %w", err)
		}

		if err := json.Unmarshal(settingsJSON, &tenant.Settings); err != nil {
			return nil, fmt.Errorf("unmarshal settings: %w", err)
		}
		tenants = append(tenants, &tenant)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return tenants, nil
}

// Delete soft-deletes a tenant by setting status to DELETED
func (r *TenantRepository) Delete(id string) error {
	query := `UPDATE tenants SET status = 'DELETED', updated_at = $1 WHERE id = $2`
	_, err := r.db.Exec(query, sql.NullString{String: "", Valid: false}, id)
	if err != nil {
		return fmt.Errorf("delete tenant: %w", err)
	}
	return nil
}
