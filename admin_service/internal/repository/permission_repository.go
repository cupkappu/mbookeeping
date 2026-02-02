package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"admin_service/internal/models"

	_ "github.com/lib/pq"
)

// PermissionRepository handles permission database operations
type PermissionRepository struct {
	db *sql.DB
}

// NewPermissionRepository creates a new permission repository
func NewPermissionRepository(db *sql.DB) *PermissionRepository {
	return &PermissionRepository{db: db}
}

// Create creates a new permission
func (r *PermissionRepository) Create(perm *models.Permission) error {
	query := `
		INSERT INTO permissions (id, code, name, description, resource, action, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := r.db.Exec(query,
		perm.ID,
		perm.Code,
		perm.Name,
		perm.Description,
		perm.Resource,
		perm.Action,
		perm.CreatedAt,
		perm.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create permission: %w", err)
	}
	return nil
}

// GetByID retrieves a permission by ID
func (r *PermissionRepository) GetByID(id string) (*models.Permission, error) {
	query := `
		SELECT id, code, name, description, resource, action, created_at, updated_at
		FROM permissions WHERE id = $1
	`
	var perm models.Permission
	err := r.db.QueryRow(query, id).Scan(
		&perm.ID,
		&perm.Code,
		&perm.Name,
		&perm.Description,
		&perm.Resource,
		&perm.Action,
		&perm.CreatedAt,
		&perm.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrPermissionNotFound
		}
		return nil, fmt.Errorf("get permission by id: %w", err)
	}
	return &perm, nil
}

// GetByCode retrieves a permission by code
func (r *PermissionRepository) GetByCode(code string) (*models.Permission, error) {
	query := `
		SELECT id, code, name, description, resource, action, created_at, updated_at
		FROM permissions WHERE code = $1
	`
	var perm models.Permission
	err := r.db.QueryRow(query, code).Scan(
		&perm.ID,
		&perm.Code,
		&perm.Name,
		&perm.Description,
		&perm.Resource,
		&perm.Action,
		&perm.CreatedAt,
		&perm.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrPermissionNotFound
		}
		return nil, fmt.Errorf("get permission by code: %w", err)
	}
	return &perm, nil
}

// GetByIDs retrieves multiple permissions by their IDs
func (r *PermissionRepository) GetByIDs(ids []string) ([]*models.Permission, error) {
	if len(ids) == 0 {
		return []*models.Permission{}, nil
	}

	query := `
		SELECT id, code, name, description, resource, action, created_at, updated_at
		FROM permissions WHERE id = ANY($1)
	`
	rows, err := r.db.Query(query, ids)
	if err != nil {
		return nil, fmt.Errorf("get permissions by ids: %w", err)
	}
	defer rows.Close()

	var perms []*models.Permission
	for rows.Next() {
		var perm models.Permission
		if err := rows.Scan(
			&perm.ID,
			&perm.Code,
			&perm.Name,
			&perm.Description,
			&perm.Resource,
			&perm.Action,
			&perm.CreatedAt,
			&perm.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan permission: %w", err)
		}
		perms = append(perms, &perm)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return perms, nil
}

// ListAll retrieves all permissions
func (r *PermissionRepository) ListAll() ([]*models.Permission, error) {
	query := `
		SELECT id, code, name, description, resource, action, created_at, updated_at
		FROM permissions ORDER BY resource, action
	`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("list all permissions: %w", err)
	}
	defer rows.Close()

	var perms []*models.Permission
	for rows.Next() {
		var perm models.Permission
		if err := rows.Scan(
			&perm.ID,
			&perm.Code,
			&perm.Name,
			&perm.Description,
			&perm.Resource,
			&perm.Action,
			&perm.CreatedAt,
			&perm.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan permission: %w", err)
		}
		perms = append(perms, &perm)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return perms, nil
}

// ListByResource retrieves permissions by resource
func (r *PermissionRepository) ListByResource(resource string) ([]*models.Permission, error) {
	query := `
		SELECT id, code, name, description, resource, action, created_at, updated_at
		FROM permissions WHERE resource = $1 ORDER BY action
	`
	rows, err := r.db.Query(query, resource)
	if err != nil {
		return nil, fmt.Errorf("list permissions by resource: %w", err)
	}
	defer rows.Close()

	var perms []*models.Permission
	for rows.Next() {
		var perm models.Permission
		if err := rows.Scan(
			&perm.ID,
			&perm.Code,
			&perm.Name,
			&perm.Description,
			&perm.Resource,
			&perm.Action,
			&perm.CreatedAt,
			&perm.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan permission: %w", err)
		}
		perms = append(perms, &perm)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return perms, nil
}
