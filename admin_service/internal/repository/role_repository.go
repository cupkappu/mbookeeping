package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"admin_service/internal/models"

	_ "github.com/lib/pq"
)

// RoleRepository handles role database operations
type RoleRepository struct {
	db *sql.DB
}

// NewRoleRepository creates a new role repository
func NewRoleRepository(db *sql.DB) *RoleRepository {
	return &RoleRepository{db: db}
}

// Create creates a new role
func (r *RoleRepository) Create(role *models.Role) error {
	query := `
		INSERT INTO roles (id, code, name, description, tenant_id, status, permissions, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	_, err := r.db.Exec(query,
		role.ID,
		role.Code,
		role.Name,
		role.Description,
		role.TenantID,
		role.Status,
		role.Permissions,
		role.CreatedAt,
		role.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create role: %w", err)
	}
	return nil
}

// GetByID retrieves a role by ID
func (r *RoleRepository) GetByID(id string) (*models.Role, error) {
	query := `
		SELECT id, code, name, description, tenant_id, status, permissions, created_at, updated_at
		FROM roles WHERE id = $1 AND status != 'DELETED'
	`
	var role models.Role
	err := r.db.QueryRow(query, id).Scan(
		&role.ID,
		&role.Code,
		&role.Name,
		&role.Description,
		&role.TenantID,
		&role.Status,
		&role.Permissions,
		&role.CreatedAt,
		&role.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrRoleNotFound
		}
		return nil, fmt.Errorf("get role by id: %w", err)
	}
	return &role, nil
}

// GetByCode retrieves a role by code and tenant ID
func (r *RoleRepository) GetByCode(code, tenantID string) (*models.Role, error) {
	query := `
		SELECT id, code, name, description, tenant_id, status, permissions, created_at, updated_at
		FROM roles WHERE code = $1 AND tenant_id = $2 AND status != 'DELETED'
	`
	var role models.Role
	err := r.db.QueryRow(query, code, tenantID).Scan(
		&role.ID,
		&role.Code,
		&role.Name,
		&role.Description,
		&role.TenantID,
		&role.Status,
		&role.Permissions,
		&role.CreatedAt,
		&role.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrRoleNotFound
		}
		return nil, fmt.Errorf("get role by code: %w", err)
	}
	return &role, nil
}

// ListByTenant retrieves all roles for a tenant
func (r *RoleRepository) ListByTenant(tenantID string) ([]*models.Role, error) {
	query := `
		SELECT id, code, name, description, tenant_id, status, permissions, created_at, updated_at
		FROM roles WHERE tenant_id = $1 AND status != 'DELETED'
		ORDER BY name ASC
	`
	rows, err := r.db.Query(query, tenantID)
	if err != nil {
		return nil, fmt.Errorf("list roles by tenant: %w", err)
	}
	defer rows.Close()

	var roles []*models.Role
	for rows.Next() {
		var role models.Role
		if err := rows.Scan(
			&role.ID,
			&role.Code,
			&role.Name,
			&role.Description,
			&role.TenantID,
			&role.Status,
			&role.Permissions,
			&role.CreatedAt,
			&role.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan role: %w", err)
		}
		roles = append(roles, &role)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return roles, nil
}

// Update updates an existing role
func (r *RoleRepository) Update(role *models.Role) error {
	query := `
		UPDATE roles SET name = $1, description = $2, status = $3, permissions = $4, updated_at = $5
		WHERE id = $6
	`
	role.UpdatedAt = role.UpdatedAt.UTC()
	_, err := r.db.Exec(query, role.Name, role.Description, role.Status, role.Permissions, role.UpdatedAt, role.ID)
	if err != nil {
		return fmt.Errorf("update role: %w", err)
	}
	return nil
}

// Delete soft-deletes a role by setting status to DELETED
func (r *RoleRepository) Delete(id string) error {
	query := `UPDATE roles SET status = 'DELETED', updated_at = $1 WHERE id = $2`
	_, err := r.db.Exec(query, sql.NullString{String: "", Valid: false}, id)
	if err != nil {
		return fmt.Errorf("delete role: %w", err)
	}
	return nil
}

// AddPermission adds a single permission to a role
func (r *RoleRepository) AddPermission(roleID, permission string) error {
	query := `
		UPDATE roles SET permissions = array_append(permissions, $1), updated_at = $2
		WHERE id = $3 AND NOT ($1 = ANY(permissions))
	`
	_, err := r.db.Exec(query, permission, sql.NullString{String: "", Valid: false}, roleID)
	if err != nil {
		return fmt.Errorf("add permission to role: %w", err)
	}
	return nil
}

// RemovePermission removes a single permission from a role
func (r *RoleRepository) RemovePermission(roleID, permission string) error {
	query := `
		UPDATE roles SET permissions = array_remove(permissions, $1), updated_at = $2
		WHERE id = $3
	`
	_, err := r.db.Exec(query, permission, sql.NullString{String: "", Valid: false}, roleID)
	if err != nil {
		return fmt.Errorf("remove permission from role: %w", err)
	}
	return nil
}

// SetPermissions replaces all permissions for a role
func (r *RoleRepository) SetPermissions(roleID string, permissions []string) error {
	query := `
		UPDATE roles SET permissions = $1, updated_at = $2 WHERE id = $3
	`
	_, err := r.db.Exec(query, permissions, sql.NullString{String: "", Valid: false}, roleID)
	if err != nil {
		return fmt.Errorf("set role permissions: %w", err)
	}
	return nil
}
