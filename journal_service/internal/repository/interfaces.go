package repository

import (
	"context"

	"github.com/mbookeeping/journal_service/internal/models"
)

type AccountRepositoryInterface interface {
	SetTenantID(tenantID string)
	Create(ctx context.Context, acc *models.Account) error
	GetByID(ctx context.Context, id string) (*models.Account, error)
	Update(ctx context.Context, acc *models.Account) error
	List(ctx context.Context, filter AccountFilter) ([]*models.Account, error)
}

type JournalEntryRepositoryInterface interface {
	SetTenantID(tenantID string)
	CreateEntry(ctx context.Context, entry *models.JournalEntry) error
	CreateLine(ctx context.Context, line *models.JournalLine) error
	GetByID(ctx context.Context, id string) (*models.JournalEntry, error)
	Update(ctx context.Context, entry *models.JournalEntry) error
	List(ctx context.Context, filter JournalEntryFilter) ([]*models.JournalEntry, error)
	GetLinesByEntryID(ctx context.Context, entryID string) ([]*models.JournalLine, error)
	GetLinesByAccountID(ctx context.Context, accountID string) ([]*models.JournalLine, error)
}

// TenantAwareRepository is an interface for repositories that support tenant isolation
type TenantAwareRepository interface {
	SetTenantID(tenantID string)
}

type TenantRepositoryInterface interface {
	Create(ctx context.Context, tenant *models.Tenant) error
	GetByID(ctx context.Context, id string) (*models.Tenant, error)
	List(ctx context.Context) ([]*models.Tenant, error)
}
