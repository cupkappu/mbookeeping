package mocks

import (
	"context"
	"testing"

	"github.com/mbookeeping/journal_service/internal/models"
	"github.com/mbookeeping/journal_service/internal/repository"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMockAccountRepository(t *testing.T) {
	ctx := context.Background()

	t.Run("creates account with auto-generated ID", func(t *testing.T) {
		repo := NewMockAccountRepository()
		acc := &models.Account{
			Code:     "1001",
			Name:     "Cash",
			Type:     models.AccountTypeAsset,
			Currency: "USD",
			Balance:  decimal.Zero,
			Status:   models.AccountStatusActive,
		}

		err := repo.Create(ctx, acc)

		require.NoError(t, err)
		assert.NotEmpty(t, acc.ID)
		assert.Equal(t, "1001", acc.Code)
	})

	t.Run("retrieves account by ID", func(t *testing.T) {
		repo := NewMockAccountRepository()
		acc := &models.Account{
			Code:     "1002",
			Name:     "Bank",
			Type:     models.AccountTypeAsset,
			Currency: "USD",
		}
		repo.Create(ctx, acc)

		retrieved, err := repo.GetByID(ctx, acc.ID)

		require.NoError(t, err)
		assert.NotNil(t, retrieved)
		assert.Equal(t, acc.ID, retrieved.ID)
		assert.Equal(t, "1002", retrieved.Code)
	})

	t.Run("returns nil for non-existent ID", func(t *testing.T) {
		repo := NewMockAccountRepository()
		retrieved, err := repo.GetByID(ctx, "non-existent")

		require.NoError(t, err)
		assert.Nil(t, retrieved)
	})

	t.Run("lists all accounts", func(t *testing.T) {
		repo := NewMockAccountRepository()
		acc1 := &models.Account{Code: "1001", Name: "Cash", Type: models.AccountTypeAsset}
		acc2 := &models.Account{Code: "1002", Name: "Bank", Type: models.AccountTypeAsset}
		repo.Create(ctx, acc1)
		repo.Create(ctx, acc2)

		accounts, err := repo.List(ctx, repository.AccountFilter{})

		require.NoError(t, err)
		assert.Len(t, accounts, 2)
	})

	t.Run("updates account", func(t *testing.T) {
		repo := NewMockAccountRepository()
		acc := &models.Account{
			Code: "1001",
			Name: "Cash",
		}
		repo.Create(ctx, acc)

		acc.Name = "Updated Cash"
		err := repo.Update(ctx, acc)

		require.NoError(t, err)
		retrieved, _ := repo.GetByID(ctx, acc.ID)
		assert.Equal(t, "Updated Cash", retrieved.Name)
	})

	t.Run("clears all accounts", func(t *testing.T) {
		repo := NewMockAccountRepository()
		acc := &models.Account{Code: "1001", Name: "Cash"}
		repo.Create(ctx, acc)

		repo.Clear()

		accounts, _ := repo.List(ctx, repository.AccountFilter{})
		assert.Empty(t, accounts)
	})
}

func TestMockJournalEntryRepository(t *testing.T) {
	ctx := context.Background()

	t.Run("creates entry with auto-generated ID", func(t *testing.T) {
		repo := NewMockJournalEntryRepository()
		entry := &models.JournalEntry{
			Description: "Test Entry",
			Status:      models.EntryStatusDraft,
		}

		err := repo.CreateEntry(ctx, entry)

		require.NoError(t, err)
		assert.NotEmpty(t, entry.ID)
		assert.Equal(t, "Test Entry", entry.Description)
	})

	t.Run("creates line with auto-generated ID", func(t *testing.T) {
		repo := NewMockJournalEntryRepository()
		entry := &models.JournalEntry{}
		repo.CreateEntry(ctx, entry)

		line := &models.JournalLine{
			EntryID:   entry.ID,
			AccountID: "acc-1",
			Direction: models.LineDirectionDebit,
			Amount:    decimal.NewFromInt(100),
			Currency:  "USD",
		}

		err := repo.CreateLine(ctx, line)

		require.NoError(t, err)
		assert.NotEmpty(t, line.ID)
		assert.Equal(t, entry.ID, line.EntryID)
	})

	t.Run("retrieves entry by ID", func(t *testing.T) {
		repo := NewMockJournalEntryRepository()
		entry := &models.JournalEntry{
			Description: "Test Entry",
		}
		repo.CreateEntry(ctx, entry)

		retrieved, err := repo.GetByID(ctx, entry.ID)

		require.NoError(t, err)
		assert.NotNil(t, retrieved)
		assert.Equal(t, entry.ID, retrieved.ID)
	})

	t.Run("gets lines by entry ID", func(t *testing.T) {
		repo := NewMockJournalEntryRepository()
		entry := &models.JournalEntry{}
		repo.CreateEntry(ctx, entry)

		line1 := &models.JournalLine{EntryID: entry.ID, AccountID: "acc-1"}
		line2 := &models.JournalLine{EntryID: entry.ID, AccountID: "acc-2"}
		repo.CreateLine(ctx, line1)
		repo.CreateLine(ctx, line2)

		lines, err := repo.GetLinesByEntryID(ctx, entry.ID)

		require.NoError(t, err)
		assert.Len(t, lines, 2)
	})

	t.Run("gets lines by account ID", func(t *testing.T) {
		repo := NewMockJournalEntryRepository()
		entry := &models.JournalEntry{}
		repo.CreateEntry(ctx, entry)

		line := &models.JournalLine{
			EntryID:   entry.ID,
			AccountID: "acc-1",
			Direction: models.LineDirectionDebit,
		}
		repo.CreateLine(ctx, line)

		lines, err := repo.GetLinesByAccountID(ctx, "acc-1")

		require.NoError(t, err)
		assert.Len(t, lines, 1)
		assert.Equal(t, "acc-1", lines[0].AccountID)
	})

	t.Run("updates entry", func(t *testing.T) {
		repo := NewMockJournalEntryRepository()
		entry := &models.JournalEntry{
			Description: "Original",
		}
		repo.CreateEntry(ctx, entry)

		entry.Description = "Updated"
		err := repo.Update(ctx, entry)

		require.NoError(t, err)
		retrieved, _ := repo.GetByID(ctx, entry.ID)
		assert.Equal(t, "Updated", retrieved.Description)
	})

	t.Run("lists all entries", func(t *testing.T) {
		repo := NewMockJournalEntryRepository()
		entry1 := &models.JournalEntry{Description: "Entry 1"}
		entry2 := &models.JournalEntry{Description: "Entry 2"}
		repo.CreateEntry(ctx, entry1)
		repo.CreateEntry(ctx, entry2)

		entries, err := repo.List(ctx, repository.JournalEntryFilter{})

		require.NoError(t, err)
		assert.Len(t, entries, 2)
	})

	t.Run("clears all entries and lines", func(t *testing.T) {
		repo := NewMockJournalEntryRepository()
		entry := &models.JournalEntry{}
		repo.CreateEntry(ctx, entry)
		line := &models.JournalLine{EntryID: entry.ID}
		repo.CreateLine(ctx, line)

		repo.Clear()

		entries, _ := repo.List(ctx, repository.JournalEntryFilter{})
		assert.Empty(t, entries)
	})
}

func TestCreateTestAccount(t *testing.T) {
	acc := CreateTestAccount("acc-123", "1001", "Cash", models.AccountTypeAsset, "USD")

	assert.Equal(t, "acc-123", acc.ID)
	assert.Equal(t, "test-tenant", acc.TenantID)
	assert.Equal(t, "1001", acc.Code)
	assert.Equal(t, "Cash", acc.Name)
	assert.Equal(t, models.AccountTypeAsset, acc.Type)
	assert.Equal(t, "USD", acc.Currency)
	assert.True(t, acc.Balance.IsZero())
	assert.Equal(t, models.AccountStatusActive, acc.Status)
	assert.False(t, acc.CreatedAt.IsZero())
	assert.False(t, acc.UpdatedAt.IsZero())
}

func TestCreateTestEntry(t *testing.T) {
	entry := CreateTestEntry("entry-123", "Test Description", models.EntryStatusDraft)

	assert.Equal(t, "entry-123", entry.ID)
	assert.Equal(t, "test-tenant", entry.TenantID)
	assert.Equal(t, "Test Description", entry.Description)
	assert.Equal(t, models.EntryStatusDraft, entry.Status)
	assert.False(t, entry.CreatedAt.IsZero())
	assert.False(t, entry.UpdatedAt.IsZero())
}

func TestCreateTestJournalLine(t *testing.T) {
	line := CreateTestJournalLine("line-123", "entry-456", "acc-789", models.LineDirectionDebit, decimal.NewFromInt(500), "USD")

	assert.Equal(t, "line-123", line.ID)
	assert.Equal(t, "entry-456", line.EntryID)
	assert.Equal(t, "acc-789", line.AccountID)
	assert.Equal(t, models.LineDirectionDebit, line.Direction)
	assert.True(t, line.Amount.Equal(decimal.NewFromInt(500)))
	assert.Equal(t, "USD", line.Currency)
	assert.False(t, line.CreatedAt.IsZero())
}

func TestMockTenantRepository(t *testing.T) {
	ctx := context.Background()

	t.Run("creates tenant with auto-generated ID", func(t *testing.T) {
		repo := NewMockTenantRepository()
		tenant := &models.Tenant{Name: "Test Company"}

		err := repo.Create(ctx, tenant)

		require.NoError(t, err)
		assert.NotEmpty(t, tenant.ID)
		assert.Equal(t, "Test Company", tenant.Name)
	})

	t.Run("retrieves tenant by ID", func(t *testing.T) {
		repo := NewMockTenantRepository()
		tenant := &models.Tenant{Name: "Test Tenant"}
		repo.Create(ctx, tenant)

		retrieved, err := repo.GetByID(ctx, tenant.ID)

		require.NoError(t, err)
		assert.NotNil(t, retrieved)
		assert.Equal(t, tenant.ID, retrieved.ID)
		assert.Equal(t, "Test Tenant", retrieved.Name)
	})

	t.Run("returns nil for non-existent ID", func(t *testing.T) {
		repo := NewMockTenantRepository()
		retrieved, err := repo.GetByID(ctx, "non-existent")

		require.NoError(t, err)
		assert.Nil(t, retrieved)
	})

	t.Run("lists all tenants", func(t *testing.T) {
		repo := NewMockTenantRepository()
		repo.Create(ctx, &models.Tenant{Name: "Tenant A"})
		repo.Create(ctx, &models.Tenant{Name: "Tenant B"})

		tenants, err := repo.List(ctx)

		require.NoError(t, err)
		assert.Len(t, tenants, 2)
	})

	t.Run("returns empty list when no tenants", func(t *testing.T) {
		repo := NewMockTenantRepository()

		tenants, err := repo.List(ctx)

		require.NoError(t, err)
		assert.Empty(t, tenants)
	})
}
