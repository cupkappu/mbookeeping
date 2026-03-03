package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/mbookeeping/journal_service/internal/models"
)

type AccountRepository struct {
	repo *ClickHouseRepo
}

func NewAccountRepository(repo *ClickHouseRepo) *AccountRepository {
	return &AccountRepository{repo: repo}
}

// SetTenantID is a no-op for AccountRepository since it uses the ClickHouseRepo's tenant ID
func (r *AccountRepository) SetTenantID(tenantID string) {
	// Tenant ID is managed by ClickHouseRepo
}

func (r *AccountRepository) tableName() string {
	return fmt.Sprintf("tenants_%s.accounts", r.repo.TenantID())
}

func (r *AccountRepository) Create(ctx context.Context, acc *models.Account) error {
	if acc.ID == "" {
		acc.ID = uuid.New().String()
	}
	acc.TenantID = r.repo.TenantID()

	query := fmt.Sprintf(`
		INSERT INTO %s (id, tenant_id, code, name, type, currency, balance, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, r.tableName())

	return r.repo.DB().Exec(ctx, query,
		acc.ID,
		acc.TenantID,
		acc.Code,
		acc.Name,
		string(acc.Type),
		acc.Currency,
		acc.Balance,
		string(acc.Status),
		acc.CreatedAt,
		acc.UpdatedAt,
	)
}

func (r *AccountRepository) GetByID(ctx context.Context, id string) (*models.Account, error) {
	query := fmt.Sprintf(`
		SELECT id, tenant_id, code, name, type, currency, balance, status, created_at, updated_at
		FROM %s FINAL
		WHERE id = ? AND tenant_id = ?
	`, r.tableName())

	var acc models.Account
	var tType, status string

	err := r.repo.DB().QueryRow(ctx, query, id, r.repo.TenantID()).Scan(
		&acc.ID, &acc.TenantID, &acc.Code, &acc.Name,
		&tType, &acc.Currency, &acc.Balance, &status,
		&acc.CreatedAt, &acc.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	acc.Type = models.AccountType(tType)
	acc.Status = models.AccountStatus(status)
	return &acc, nil
}

func (r *AccountRepository) List(ctx context.Context, filter AccountFilter) ([]*models.Account, error) {
	var args []interface{}
	args = append(args, r.repo.TenantID())

	whereClause := "WHERE tenant_id = ?"

	if filter.Type != "" {
		whereClause += " AND type = ?"
		args = append(args, filter.Type)
	}
	if filter.Currency != "" {
		whereClause += " AND currency = ?"
		args = append(args, filter.Currency)
	}
	if filter.Status != "" {
		whereClause += " AND status = ?"
		args = append(args, filter.Status)
	}

	query := fmt.Sprintf(`
		SELECT id, tenant_id, code, name, type, currency, balance, status, created_at, updated_at
		FROM %s FINAL
		%s
		ORDER BY code
	`, r.tableName(), whereClause)

	rows, err := r.repo.DB().Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []*models.Account
	for rows.Next() {
		var acc models.Account
		var tType, status string
		if err := rows.Scan(
			&acc.ID, &acc.TenantID, &acc.Code, &acc.Name,
			&tType, &acc.Currency, &acc.Balance, &status,
			&acc.CreatedAt, &acc.UpdatedAt,
		); err != nil {
			return nil, err
		}
		acc.Type = models.AccountType(tType)
		acc.Status = models.AccountStatus(status)
		accounts = append(accounts, &acc)
	}

	return accounts, rows.Err()
}

func (r *AccountRepository) Update(ctx context.Context, acc *models.Account) error {
	// ClickHouse ReplacingMergeTree doesn't support updating key columns
	// Use INSERT to update the record
	query := fmt.Sprintf(`
		INSERT INTO %s (id, tenant_id, code, name, type, currency, balance, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, r.tableName())

	return r.repo.DB().Exec(ctx, query,
		acc.ID, acc.TenantID, acc.Code, acc.Name,
		string(acc.Type), acc.Currency, acc.Balance.String(), string(acc.Status),
		acc.CreatedAt, acc.UpdatedAt,
	)
}

type AccountFilter struct {
	Type     string
	Currency string
	Status   string
}
