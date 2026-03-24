package integration

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/mbookeeping/journal_service/internal/config"
	"github.com/mbookeeping/journal_service/internal/models"
	"github.com/mbookeeping/journal_service/internal/repository"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var testConfig = &config.Config{
	ClickHouse: config.ClickHouseConfig{
		Host:         "localhost",
		Port:         9000,
		Database:     "journal_service",
		Username:     "default",
		Password:     "test",
		DialTimeout:  10 * time.Second,
		MaxOpenConns: 10,
	},
}

var testTenantID = "testtenant"

func setupTestDB(t *testing.T) (*repository.ClickHouseRepo, func()) {
	repo, err := repository.NewClickHouseRepo(&testConfig.ClickHouse, testTenantID)
	if err != nil {
		t.Skipf("Skipping integration test: %v", err)
	}

	ctx := context.Background()

	// Create database and tables
	dbName := fmt.Sprintf("tenants_%s", testTenantID)
	err = repo.CreateDatabase(ctx, dbName)
	if err != nil {
		t.Logf("Database may already exist: %v", err)
	}

	// Create accounts table
	accountsTable := fmt.Sprintf("CREATE TABLE IF NOT EXISTS `%s`.`accounts` ("+
		"id String, tenant_id String, code String, name String, type String, "+
		"currency String, balance String, status String, "+
		"created_at DateTime64(3), updated_at DateTime64(3)"+
		") ENGINE = ReplacingMergeTree(updated_at) ORDER BY (tenant_id, id)", dbName)
	err = repo.Exec(ctx, accountsTable)
	require.NoError(t, err)

	// Create journal_entries table
	entriesTable := fmt.Sprintf("CREATE TABLE IF NOT EXISTS `%s`.`journal_entries` ("+
		"id String, tenant_id String, date Date, description String, status String, "+
		"dr_total String, cr_total String, created_at DateTime64(3), updated_at DateTime64(3)"+
		") ENGINE = ReplacingMergeTree(updated_at) ORDER BY (tenant_id, id)", dbName)
	err = repo.Exec(ctx, entriesTable)
	require.NoError(t, err)

	// Create journal_lines table
	linesTable := fmt.Sprintf("CREATE TABLE IF NOT EXISTS `%s`.`journal_lines` ("+
		"id String, entry_id String, tenant_id String, account_id String, direction String, "+
		"amount String, currency String, created_at DateTime64(3)"+
		") ENGINE = ReplacingMergeTree() ORDER BY (entry_id, id)", dbName)
	err = repo.Exec(ctx, linesTable)
	require.NoError(t, err)

	cleanup := func() {
		// Drop tables after test
		repo.Exec(ctx, fmt.Sprintf("DROP TABLE IF EXISTS `%s`.`journal_lines`", dbName))
		repo.Exec(ctx, fmt.Sprintf("DROP TABLE IF EXISTS `%s`.`journal_entries`", dbName))
		repo.Exec(ctx, fmt.Sprintf("DROP TABLE IF EXISTS `%s`.`accounts`", dbName))
		repo.Close()
	}

	return repo, cleanup
}

func TestAccountRepository_Create(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()

	accRepo := repository.NewAccountRepository(repo)
	ctx := context.Background()

	t.Run("creates account successfully", func(t *testing.T) {
		acc := &models.Account{
			Code:     "1001",
			Name:     "Cash",
			Type:     models.AccountTypeAsset,
			Currency: "USD",
			Balance:  decimal.NewFromInt(5000),
			Status:   models.AccountStatusActive,
		}

		err := accRepo.Create(ctx, acc)
		require.NoError(t, err)
		assert.NotEmpty(t, acc.ID)
		assert.Equal(t, testTenantID, acc.TenantID)
		assert.Equal(t, "1001", acc.Code)
		assert.Equal(t, "Cash", acc.Name)
	})

	t.Run("creates multiple accounts", func(t *testing.T) {
		acc1 := &models.Account{
			Code: "1002", Name: "Bank", Type: models.AccountTypeAsset,
			Currency: "USD", Balance: decimal.NewFromInt(1000), Status: models.AccountStatusActive,
		}
		acc2 := &models.Account{
			Code: "4001", Name: "Revenue", Type: models.AccountTypeIncome,
			Currency: "USD", Balance: decimal.NewFromInt(0), Status: models.AccountStatusActive,
		}

		err := accRepo.Create(ctx, acc1)
		require.NoError(t, err)
		err = accRepo.Create(ctx, acc2)
		require.NoError(t, err)

		assert.NotEmpty(t, acc1.ID)
		assert.NotEmpty(t, acc2.ID)
	})
}

func TestJournalEntryRepository_Create(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()

	accRepo := repository.NewAccountRepository(repo)
	entryRepo := repository.NewJournalEntryRepository(repo)
	ctx := context.Background()

	// Create accounts first
	acc1 := &models.Account{
		Code: "1001", Name: "Cash", Type: models.AccountTypeAsset,
		Currency: "USD", Balance: decimal.NewFromInt(0), Status: models.AccountStatusActive,
	}
	acc2 := &models.Account{
		Code: "4001", Name: "Revenue", Type: models.AccountTypeIncome,
		Currency: "USD", Balance: decimal.NewFromInt(0), Status: models.AccountStatusActive,
	}
	accRepo.Create(ctx, acc1)
	accRepo.Create(ctx, acc2)

	t.Run("creates journal entry successfully", func(t *testing.T) {
		entry := &models.JournalEntry{
			Date:        time.Now(),
			Description: "Test revenue entry",
			Status:      models.EntryStatusDraft,
			DrTotal:     decimal.NewFromInt(1000),
			CrTotal:     decimal.NewFromInt(1000),
		}

		err := entryRepo.CreateEntry(ctx, entry)
		require.NoError(t, err)
		assert.NotEmpty(t, entry.ID)
		assert.Equal(t, testTenantID, entry.TenantID)
	})

	t.Run("creates journal lines successfully", func(t *testing.T) {
		entry := &models.JournalEntry{
			Date:        time.Now(),
			Description: "Entry with lines",
			Status:      models.EntryStatusDraft,
			DrTotal:     decimal.NewFromInt(500),
			CrTotal:     decimal.NewFromInt(500),
		}
		entryRepo.CreateEntry(ctx, entry)

		line1 := &models.JournalLine{
			EntryID:   entry.ID,
			AccountID: acc1.ID,
			Direction: models.LineDirectionDebit,
			Amount:    decimal.NewFromInt(500),
			Currency:  "USD",
		}
		line2 := &models.JournalLine{
			EntryID:   entry.ID,
			AccountID: acc2.ID,
			Direction: models.LineDirectionCredit,
			Amount:    decimal.NewFromInt(500),
			Currency:  "USD",
		}

		err := entryRepo.CreateLine(ctx, line1)
		require.NoError(t, err)
		err = entryRepo.CreateLine(ctx, line2)
		require.NoError(t, err)

		assert.NotEmpty(t, line1.ID)
		assert.NotEmpty(t, line2.ID)
		assert.Equal(t, entry.ID, line1.EntryID)
		assert.Equal(t, acc1.ID, line1.AccountID)
	})
}

func TestTenantAwareRepository_Create(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()

	ctx := context.Background()

	t.Run("creates account with tenant isolation", func(t *testing.T) {
		taRepo := repository.NewTenantAwareAccountRepository(repo.DB())
		taRepo.SetTenantID(testTenantID)

		acc := &models.Account{
			Code:     "TA-1001",
			Name:     "Tenant Aware Account",
			Type:     models.AccountTypeAsset,
			Currency: "USD",
			Balance:  decimal.NewFromInt(1234),
			Status:   models.AccountStatusActive,
		}

		err := taRepo.Create(ctx, acc)
		require.NoError(t, err)
		assert.Equal(t, testTenantID, acc.TenantID)
	})

	t.Run("creates journal entry with tenant isolation", func(t *testing.T) {
		taEntryRepo := repository.NewTenantAwareJournalEntryRepository(repo.DB())
		taEntryRepo.SetTenantID(testTenantID)

		taAccRepo := repository.NewTenantAwareAccountRepository(repo.DB())
		taAccRepo.SetTenantID(testTenantID)

		acc1 := &models.Account{
			Code: "TA-2001", Name: "Cash TA", Type: models.AccountTypeAsset,
			Currency: "USD", Balance: decimal.NewFromInt(0), Status: models.AccountStatusActive,
		}
		acc2 := &models.Account{
			Code: "TA-4001", Name: "Revenue TA", Type: models.AccountTypeIncome,
			Currency: "USD", Balance: decimal.NewFromInt(0), Status: models.AccountStatusActive,
		}
		taAccRepo.Create(ctx, acc1)
		taAccRepo.Create(ctx, acc2)

		entry := &models.JournalEntry{
			Date:        time.Now(),
			Description: "TA Entry",
			Status:      models.EntryStatusDraft,
			DrTotal:     decimal.NewFromInt(500),
			CrTotal:     decimal.NewFromInt(500),
		}

		err := taEntryRepo.CreateEntry(ctx, entry)
		require.NoError(t, err)
		assert.NotEmpty(t, entry.ID)
		assert.Equal(t, testTenantID, entry.TenantID)

		line1 := &models.JournalLine{
			EntryID:   entry.ID,
			AccountID: acc1.ID,
			Direction: models.LineDirectionDebit,
			Amount:    decimal.NewFromInt(500),
			Currency:  "USD",
		}
		line2 := &models.JournalLine{
			EntryID:   entry.ID,
			AccountID: acc2.ID,
			Direction: models.LineDirectionCredit,
			Amount:    decimal.NewFromInt(500),
			Currency:  "USD",
		}
		taEntryRepo.CreateLine(ctx, line1)
		taEntryRepo.CreateLine(ctx, line2)

		assert.NotEmpty(t, line1.ID)
		assert.NotEmpty(t, line2.ID)
	})
}

func TestMain(m *testing.M) {
	// Run tests
	os.Exit(m.Run())
}
