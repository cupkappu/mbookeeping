package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/mbookeeping/category_service/internal/models"
)

type CategoryRepository struct {
	db          *sql.DB
	tablePrefix string
}

func NewCategoryRepository(db *sql.DB, tablePrefix string) *CategoryRepository {
	return &CategoryRepository{db: db, tablePrefix: tablePrefix}
}

func (r *CategoryRepository) tableName(name string) string {
	return r.tablePrefix + name
}

func (r *CategoryRepository) InitSchema(ctx context.Context) error {
	table := r.tableName("categories")
	schema := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s (
			id UUID PRIMARY KEY,
			tenant_id UUID NOT NULL,
			parent_id UUID,
			name VARCHAR(255) NOT NULL,
			type VARCHAR(50) NOT NULL,
			sort INTEGER DEFAULT 0,
			icon VARCHAR(255),
			is_system BOOLEAN DEFAULT FALSE,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		)
	`, table)

	_, err := r.db.ExecContext(ctx, schema)
	if err != nil {
		return fmt.Errorf("failed to create categories table: %w", err)
	}

	return nil
}

func (r *CategoryRepository) Create(ctx context.Context, c *models.Category) error {
	query := fmt.Sprintf(`
		INSERT INTO %s (id, tenant_id, parent_id, name, type, sort, icon, is_system, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`, r.tableName("categories"))

	_, err := r.db.ExecContext(ctx, query,
		c.ID, c.TenantID, c.ParentID, c.Name, c.Type, c.Sort, c.Icon, c.IsSystem, c.CreatedAt, c.UpdatedAt)
	return err
}

func (r *CategoryRepository) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*models.Category, error) {
	query := fmt.Sprintf(`
		SELECT id, tenant_id, parent_id, name, type, sort, icon, is_system, created_at, updated_at
		FROM %s WHERE id = $1 AND tenant_id = $2
	`, r.tableName("categories"))

	var c models.Category
	err := r.db.QueryRowContext(ctx, query, id, tenantID).Scan(
		&c.ID, &c.TenantID, &c.ParentID, &c.Name, &c.Type, &c.Sort, &c.Icon, &c.IsSystem, &c.CreatedAt, &c.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *CategoryRepository) List(ctx context.Context, tenantID uuid.UUID, categoryType *models.CategoryType) ([]*models.Category, error) {
	var query string
	var args []interface{}

	if categoryType != nil {
		query = fmt.Sprintf(`
			SELECT id, tenant_id, parent_id, name, type, sort, icon, is_system, created_at, updated_at
			FROM %s WHERE tenant_id = $1 AND type = $2 ORDER BY sort ASC
		`, r.tableName("categories"))
		args = []interface{}{tenantID, *categoryType}
	} else {
		query = fmt.Sprintf(`
			SELECT id, tenant_id, parent_id, name, type, sort, icon, is_system, created_at, updated_at
			FROM %s WHERE tenant_id = $1 ORDER BY sort ASC
		`, r.tableName("categories"))
		args = []interface{}{tenantID}
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []*models.Category
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(
			&c.ID, &c.TenantID, &c.ParentID, &c.Name, &c.Type, &c.Sort, &c.Icon, &c.IsSystem, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		categories = append(categories, &c)
	}

	return categories, nil
}

func (r *CategoryRepository) ListTree(ctx context.Context, tenantID uuid.UUID) ([]*models.Category, error) {
	return r.List(ctx, tenantID, nil)
}

func (r *CategoryRepository) Update(ctx context.Context, c *models.Category) error {
	query := fmt.Sprintf(`
		UPDATE %s SET name = $1, type = $2, parent_id = $3, sort = $4, icon = $5, updated_at = $6
		WHERE id = $7 AND tenant_id = $8
	`, r.tableName("categories"))

	c.UpdatedAt = time.Now()
	_, err := r.db.ExecContext(ctx, query, c.Name, c.Type, c.ParentID, c.Sort, c.Icon, c.UpdatedAt, c.ID, c.TenantID)
	return err
}

func (r *CategoryRepository) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
	query := fmt.Sprintf(`DELETE FROM %s WHERE id = $1 AND tenant_id = $2`, r.tableName("categories"))
	_, err := r.db.ExecContext(ctx, query, id, tenantID)
	return err
}
