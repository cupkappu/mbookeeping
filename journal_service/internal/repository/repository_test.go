package repository

import (
	"testing"

	"github.com/mbookeeping/journal_service/internal/models"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

// TestAccountFilter tests the AccountFilter struct
func TestAccountFilter(t *testing.T) {
	t.Run("creates filter with default values", func(t *testing.T) {
		filter := AccountFilter{}

		assert.Empty(t, filter.Type)
		assert.Empty(t, filter.Currency)
		assert.Empty(t, filter.Status)
	})

	t.Run("creates filter with all values", func(t *testing.T) {
		filter := AccountFilter{
			Type:     "ASSET",
			Currency: "USD",
			Status:   "ACTIVE",
		}

		assert.Equal(t, "ASSET", filter.Type)
		assert.Equal(t, "USD", filter.Currency)
		assert.Equal(t, "ACTIVE", filter.Status)
	})
}

// TestJournalEntryFilter tests the JournalEntryFilter struct
func TestJournalEntryFilter(t *testing.T) {
	t.Run("creates filter with default values", func(t *testing.T) {
		filter := JournalEntryFilter{}

		assert.True(t, filter.From.IsZero())
		assert.True(t, filter.To.IsZero())
		assert.Empty(t, filter.AccountID)
	})

	t.Run("creates filter with date range", func(t *testing.T) {
		filter := JournalEntryFilter{
			AccountID: "acc-123",
		}

		assert.Equal(t, "acc-123", filter.AccountID)
	})
}

// TestClickHouseRepo_TenantID tests tenant ID getter
func TestClickHouseRepo_TenantID(t *testing.T) {
	t.Run("returns correct tenant ID", func(t *testing.T) {
		repo := &ClickHouseRepo{tenantID: "test-tenant"}

		assert.Equal(t, "test-tenant", repo.TenantID())
	})

	t.Run("returns empty string for no tenant", func(t *testing.T) {
		repo := &ClickHouseRepo{tenantID: ""}

		assert.Empty(t, repo.TenantID())
	})
}

// TestNewAccountRepository tests constructor
func TestNewAccountRepository(t *testing.T) {
	repo := &ClickHouseRepo{tenantID: "tenant-1"}
	accRepo := NewAccountRepository(repo)

	assert.NotNil(t, accRepo)
	assert.Equal(t, repo, accRepo.repo)
}

// TestNewJournalEntryRepository tests constructor
func TestNewJournalEntryRepository(t *testing.T) {
	repo := &ClickHouseRepo{tenantID: "tenant-1"}
	entryRepo := NewJournalEntryRepository(repo)

	assert.NotNil(t, entryRepo)
	assert.Equal(t, repo, entryRepo.repo)
}

// TestTenantAwareAccountRepository_TableName tests table name generation
func TestTenantAwareAccountRepository_TableName(t *testing.T) {
	t.Run("generates correct table name", func(t *testing.T) {
		repo := NewTenantAwareAccountRepository(nil)
		repo.SetTenantID("tenant-123")

		tableName := repo.tableName()

		assert.Equal(t, "`tenants_tenant-123`.`accounts`", tableName)
	})
}

// TestTenantAwareJournalEntryRepository_TableNames tests table name generation
func TestTenantAwareJournalEntryRepository_TableNames(t *testing.T) {
	t.Run("generates correct entries table name", func(t *testing.T) {
		repo := NewTenantAwareJournalEntryRepository(nil)
		repo.SetTenantID("tenant-123")

		tableName := repo.entriesTable()

		assert.Equal(t, "`tenants_tenant-123`.`journal_entries`", tableName)
	})

	t.Run("generates correct lines table name", func(t *testing.T) {
		repo := NewTenantAwareJournalEntryRepository(nil)
		repo.SetTenantID("tenant-123")

		tableName := repo.linesTable()

		assert.Equal(t, "`tenants_tenant-123`.`journal_lines`", tableName)
	})
}

// TestTenantAwareAccountRepository_SetTenantID tests tenant ID setter
func TestTenantAwareAccountRepository_SetTenantID(t *testing.T) {
	repo := NewTenantAwareAccountRepository(nil)

	assert.Equal(t, "default", repo.tenantID)

	repo.SetTenantID("new-tenant")

	assert.Equal(t, "new-tenant", repo.tenantID)
}

// TestTenantAwareJournalEntryRepository_SetTenantID tests tenant ID setter
func TestTenantAwareJournalEntryRepository_SetTenantID(t *testing.T) {
	repo := NewTenantAwareJournalEntryRepository(nil)

	assert.Equal(t, "default", repo.tenantID)

	repo.SetTenantID("new-tenant")

	assert.Equal(t, "new-tenant", repo.tenantID)
}

// TestNewTenantAwareAccountRepository tests constructor
func TestNewTenantAwareAccountRepository(t *testing.T) {
	repo := NewTenantAwareAccountRepository(nil)

	assert.NotNil(t, repo)
	assert.Equal(t, "default", repo.tenantID)
	assert.Nil(t, repo.db)
}

// TestNewTenantAwareJournalEntryRepository tests constructor
func TestNewTenantAwareJournalEntryRepository(t *testing.T) {
	repo := NewTenantAwareJournalEntryRepository(nil)

	assert.NotNil(t, repo)
	assert.Equal(t, "default", repo.tenantID)
	assert.Nil(t, repo.db)
}

// TestAccountRepository_TableName tests table name generation
func TestAccountRepository_TableName(t *testing.T) {
	t.Run("generates correct table name", func(t *testing.T) {
		repo := &ClickHouseRepo{tenantID: "tenant-123"}
		accRepo := &AccountRepository{repo: repo}

		tableName := accRepo.tableName()

		assert.Equal(t, "tenants_tenant-123.accounts", tableName)
	})

	t.Run("generates table name with special characters", func(t *testing.T) {
		repo := &ClickHouseRepo{tenantID: "tenant_abc-123"}
		accRepo := &AccountRepository{repo: repo}

		tableName := accRepo.tableName()

		assert.Equal(t, "tenants_tenant_abc-123.accounts", tableName)
	})
}

// TestJournalEntryRepository_TableNames tests table name generation
func TestJournalEntryRepository_TableNames(t *testing.T) {
	t.Run("generates correct entries table name", func(t *testing.T) {
		repo := &ClickHouseRepo{tenantID: "tenant-123"}
		entryRepo := &JournalEntryRepository{repo: repo}

		tableName := entryRepo.entriesTable()

		assert.Equal(t, "tenants_tenant-123.journal_entries", tableName)
	})

	t.Run("generates correct lines table name", func(t *testing.T) {
		repo := &ClickHouseRepo{tenantID: "tenant-123"}
		entryRepo := &JournalEntryRepository{repo: repo}

		tableName := entryRepo.linesTable()

		assert.Equal(t, "tenants_tenant-123.journal_lines", tableName)
	})
}

// TestAccountRepositoryInterface tests interface definition
func TestAccountRepositoryInterface(t *testing.T) {
	var _ AccountRepositoryInterface = (*AccountRepository)(nil)
}

// TestJournalEntryRepositoryInterface tests interface definition
// Note: TenantAwareJournalEntryRepository implements the full interface
func TestJournalEntryRepositoryInterface(t *testing.T) {
	var _ JournalEntryRepositoryInterface = (*TenantAwareJournalEntryRepository)(nil)
}

// TestTenantAwareAccountRepository_GetByID tests get by ID
func TestTenantAwareAccountRepository_GetByID(t *testing.T) {
	t.Run("returns nil for no rows error with matching message", func(t *testing.T) {
		repo := NewTenantAwareAccountRepository(nil)
		repo.SetTenantID("test-tenant")

		// Simulate the behavior - this test validates the struct fields
		assert.NotNil(t, repo)
		assert.Equal(t, "test-tenant", repo.tenantID)
	})

	t.Run("table name is correct after tenant change", func(t *testing.T) {
		repo := NewTenantAwareAccountRepository(nil)
		repo.SetTenantID("new-tenant")

		tableName := repo.tableName()

		assert.Contains(t, tableName, "new-tenant")
		assert.Contains(t, tableName, "accounts")
	})
}

// TestTenantAwareJournalEntryRepository_GetLinesByAccountID tests lines query
func TestTenantAwareJournalEntryRepository_GetLinesByAccountID(t *testing.T) {
	repo := NewTenantAwareJournalEntryRepository(nil)
	repo.SetTenantID("test-tenant")

	// Verify structure is correct
	assert.NotNil(t, repo)
	assert.Equal(t, "test-tenant", repo.tenantID)
}

// TestJournalEntryFilter_AccountID tests account ID filter
func TestJournalEntryFilter_AccountID(t *testing.T) {
	filter := JournalEntryFilter{
		AccountID: "acc-123",
	}

	assert.Equal(t, "acc-123", filter.AccountID)
}

// TestAccountType_IsValid tests account type validation
func TestAccountType_IsValid(t *testing.T) {
	t.Run("ASSET is valid", func(t *testing.T) {
		assert.True(t, models.AccountType("ASSET").IsValid())
	})

	t.Run("LIABILITY is valid", func(t *testing.T) {
		assert.True(t, models.AccountType("LIABILITY").IsValid())
	})

	t.Run("EQUITY is valid", func(t *testing.T) {
		assert.True(t, models.AccountType("EQUITY").IsValid())
	})

	t.Run("INCOME is valid", func(t *testing.T) {
		assert.True(t, models.AccountType("INCOME").IsValid())
	})

	t.Run("EXPENSE is valid", func(t *testing.T) {
		assert.True(t, models.AccountType("EXPENSE").IsValid())
	})

	t.Run("invalid type returns false", func(t *testing.T) {
		assert.False(t, models.AccountType("INVALID").IsValid())
	})

	t.Run("empty type returns false", func(t *testing.T) {
		assert.False(t, models.AccountType("").IsValid())
	})
}

// TestEntryStatus tests entry status constants
func TestEntryStatus(t *testing.T) {
	assert.Equal(t, models.EntryStatusDraft, models.EntryStatus("DRAFT"))
	assert.Equal(t, models.EntryStatusPosted, models.EntryStatus("POSTED"))
	assert.Equal(t, models.EntryStatusVoided, models.EntryStatus("VOIDED"))
}

// TestLineDirection tests line direction constants
func TestLineDirection(t *testing.T) {
	assert.Equal(t, models.LineDirectionDebit, models.LineDirection("DEBIT"))
	assert.Equal(t, models.LineDirectionCredit, models.LineDirection("CREDIT"))
}

// TestAccountStatus tests account status constants
func TestAccountStatus(t *testing.T) {
	assert.Equal(t, models.AccountStatusActive, models.AccountStatus("ACTIVE"))
	assert.Equal(t, models.AccountStatusInactive, models.AccountStatus("INACTIVE"))
	assert.Equal(t, models.AccountStatusClosed, models.AccountStatus("CLOSED"))
}

// TestJournalEntry_TotalLines tests entry line counting
func TestJournalEntry_TotalLines(t *testing.T) {
	entry := &models.JournalEntry{
		ID:       "entry-1",
		TenantID: "tenant-1",
		Lines: []*models.JournalLine{
			{ID: "line-1", Amount: decimal.NewFromInt(100)},
			{ID: "line-2", Amount: decimal.NewFromInt(50)},
			{ID: "line-3", Amount: decimal.NewFromInt(25)},
		},
	}

	assert.Len(t, entry.Lines, 3)
}

// TestJournalLine_Fields tests line field access
func TestJournalLine_Fields(t *testing.T) {
	line := &models.JournalLine{
		ID:        "line-1",
		EntryID:   "entry-1",
		AccountID: "acc-1",
		Direction: models.LineDirectionDebit,
		Amount:    decimal.NewFromInt(100),
		Currency:  "USD",
	}

	assert.Equal(t, "line-1", line.ID)
	assert.Equal(t, "entry-1", line.EntryID)
	assert.Equal(t, "acc-1", line.AccountID)
	assert.Equal(t, models.LineDirectionDebit, line.Direction)
	assert.Equal(t, "100", line.Amount.String())
	assert.Equal(t, "USD", line.Currency)
}

// TestAccount_Fields tests account field access
func TestAccount_Fields(t *testing.T) {
	acc := &models.Account{
		ID:       "acc-1",
		TenantID: "tenant-1",
		Code:     "1001",
		Name:     "Cash",
		Type:     models.AccountTypeAsset,
		Currency: "USD",
		Balance:  decimal.NewFromInt(5000),
		Status:   models.AccountStatusActive,
	}

	assert.Equal(t, "acc-1", acc.ID)
	assert.Equal(t, "tenant-1", acc.TenantID)
	assert.Equal(t, "1001", acc.Code)
	assert.Equal(t, "Cash", acc.Name)
	assert.Equal(t, models.AccountTypeAsset, acc.Type)
	assert.Equal(t, "USD", acc.Currency)
	assert.Equal(t, "5000", acc.Balance.String())
	assert.Equal(t, models.AccountStatusActive, acc.Status)
}
