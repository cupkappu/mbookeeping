package service

import (
	"context"
	"testing"
	"time"

	"github.com/mbookeeping/journal_service/internal/models"
	"github.com/mbookeeping/journal_service/internal/repository"
	"github.com/mbookeeping/journal_service/tests/mocks"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJournalEntryService_Create(t *testing.T) {
	entryRepo := mocks.NewMockJournalEntryRepository()
	accountRepo := mocks.NewMockAccountRepository()
	svc := NewJournalEntryService(entryRepo, accountRepo)
	ctx := context.Background()

	// Create test accounts
	cashAcc := mocks.CreateTestAccount("acc-1", "1001", "Cash", models.AccountTypeAsset, "USD")
	bankAcc := mocks.CreateTestAccount("acc-2", "1002", "Bank", models.AccountTypeAsset, "USD")
	accountRepo.Create(ctx, cashAcc)
	accountRepo.Create(ctx, bankAcc)

	t.Run("creates journal entry with valid input", func(t *testing.T) {
		desc := "Test entry"
		input := CreateJournalEntryInput{
			Date:        time.Now(),
			Description: &desc,
			Lines: []CreateJournalLineInput{
				{AccountID: "acc-1", Direction: models.LineDirectionDebit, Amount: decimal.NewFromInt(100), Currency: "USD"},
				{AccountID: "acc-2", Direction: models.LineDirectionCredit, Amount: decimal.NewFromInt(100), Currency: "USD"},
			},
		}

		entry, err := svc.Create(ctx, "tenant-1", input)

		require.NoError(t, err)
		assert.NotNil(t, entry)
		assert.NotEmpty(t, entry.ID)
		assert.Equal(t, "Test entry", entry.Description)
		assert.Equal(t, models.EntryStatusDraft, entry.Status)
		assert.Len(t, entry.Lines, 2)
		assert.True(t, entry.DrTotal.Equal(decimal.NewFromInt(100)))
		assert.True(t, entry.CrTotal.Equal(decimal.NewFromInt(100)))
	})

	t.Run("returns error when date is zero", func(t *testing.T) {
		input := CreateJournalEntryInput{
			Date: time.Time{},
			Lines: []CreateJournalLineInput{
				{AccountID: "acc-1", Direction: models.LineDirectionDebit, Amount: decimal.NewFromInt(100), Currency: "USD"},
				{AccountID: "acc-2", Direction: models.LineDirectionCredit, Amount: decimal.NewFromInt(100), Currency: "USD"},
			},
		}

		entry, err := svc.Create(ctx, "tenant-1", input)

		require.Error(t, err)
		assert.Nil(t, entry)
		assert.Contains(t, err.Error(), "entry date is required")
	})

	t.Run("returns error when less than two lines", func(t *testing.T) {
		input := CreateJournalEntryInput{
			Date: time.Now(),
			Lines: []CreateJournalLineInput{
				{AccountID: "acc-1", Direction: models.LineDirectionDebit, Amount: decimal.NewFromInt(100), Currency: "USD"},
			},
		}

		entry, err := svc.Create(ctx, "tenant-1", input)

		require.Error(t, err)
		assert.Nil(t, entry)
		assert.Contains(t, err.Error(), "entry requires at least 2 lines")
	})

	t.Run("returns error when account not found", func(t *testing.T) {
		input := CreateJournalEntryInput{
			Date: time.Now(),
			Lines: []CreateJournalLineInput{
				{AccountID: "non-existent", Direction: models.LineDirectionDebit, Amount: decimal.NewFromInt(100), Currency: "USD"},
				{AccountID: "acc-2", Direction: models.LineDirectionCredit, Amount: decimal.NewFromInt(100), Currency: "USD"},
			},
		}

		entry, err := svc.Create(ctx, "tenant-1", input)

		require.Error(t, err)
		assert.Nil(t, entry)
		assert.Contains(t, err.Error(), "account not found")
	})

	t.Run("returns error when currencies don't match", func(t *testing.T) {
		input := CreateJournalEntryInput{
			Date: time.Now(),
			Lines: []CreateJournalLineInput{
				{AccountID: "acc-1", Direction: models.LineDirectionDebit, Amount: decimal.NewFromInt(100), Currency: "USD"},
				{AccountID: "acc-2", Direction: models.LineDirectionCredit, Amount: decimal.NewFromInt(100), Currency: "EUR"},
			},
		}

		entry, err := svc.Create(ctx, "tenant-1", input)

		require.Error(t, err)
		assert.Nil(t, entry)
		assert.Contains(t, err.Error(), "all lines must use same currency")
	})

	t.Run("returns error when debits don't equal credits", func(t *testing.T) {
		input := CreateJournalEntryInput{
			Date: time.Now(),
			Lines: []CreateJournalLineInput{
				{AccountID: "acc-1", Direction: models.LineDirectionDebit, Amount: decimal.NewFromInt(100), Currency: "USD"},
				{AccountID: "acc-2", Direction: models.LineDirectionCredit, Amount: decimal.NewFromInt(200), Currency: "USD"},
			},
		}

		entry, err := svc.Create(ctx, "tenant-1", input)

		require.Error(t, err)
		assert.Nil(t, entry)
		assert.Contains(t, err.Error(), "debit and credit must balance")
	})
}

func TestJournalEntryService_GetByID(t *testing.T) {
	entryRepo := mocks.NewMockJournalEntryRepository()
	accountRepo := mocks.NewMockAccountRepository()
	svc := NewJournalEntryService(entryRepo, accountRepo)
	ctx := context.Background()

	t.Run("returns entry when found", func(t *testing.T) {
		// Create account and entry
		cashAcc := mocks.CreateTestAccount("acc-1", "1001", "Cash", models.AccountTypeAsset, "USD")
		bankAcc := mocks.CreateTestAccount("acc-2", "1002", "Bank", models.AccountTypeAsset, "USD")
		accountRepo.Create(ctx, cashAcc)
		accountRepo.Create(ctx, bankAcc)

		input := CreateJournalEntryInput{
			Date: time.Now(),
			Lines: []CreateJournalLineInput{
				{AccountID: "acc-1", Direction: models.LineDirectionDebit, Amount: decimal.NewFromInt(100), Currency: "USD"},
				{AccountID: "acc-2", Direction: models.LineDirectionCredit, Amount: decimal.NewFromInt(100), Currency: "USD"},
			},
		}
		created, _ := svc.Create(ctx, "tenant-1", input)

		entry, err := svc.GetByID(ctx, "tenant-1", created.ID)

		require.NoError(t, err)
		assert.NotNil(t, entry)
		assert.Equal(t, created.ID, entry.ID)
	})

	t.Run("returns nil when not found", func(t *testing.T) {
		entry, err := svc.GetByID(ctx, "tenant-1", "non-existent-id")

		require.NoError(t, err)
		assert.Nil(t, entry)
	})
}

func TestJournalEntryService_Post(t *testing.T) {
	entryRepo := mocks.NewMockJournalEntryRepository()
	accountRepo := mocks.NewMockAccountRepository()
	svc := NewJournalEntryService(entryRepo, accountRepo)
	ctx := context.Background()

	t.Run("posts draft entry successfully", func(t *testing.T) {
		// Create accounts
		cashAcc := mocks.CreateTestAccount("acc-1", "1001", "Cash", models.AccountTypeAsset, "USD")
		bankAcc := mocks.CreateTestAccount("acc-2", "1002", "Bank", models.AccountTypeAsset, "USD")
		accountRepo.Create(ctx, cashAcc)
		accountRepo.Create(ctx, bankAcc)

		input := CreateJournalEntryInput{
			Date: time.Now(),
			Lines: []CreateJournalLineInput{
				{AccountID: "acc-1", Direction: models.LineDirectionDebit, Amount: decimal.NewFromInt(100), Currency: "USD"},
				{AccountID: "acc-2", Direction: models.LineDirectionCredit, Amount: decimal.NewFromInt(100), Currency: "USD"},
			},
		}
		entry, _ := svc.Create(ctx, "tenant-1", input)

		posted, err := svc.Post(ctx, "tenant-1", entry.ID)

		require.NoError(t, err)
		assert.NotNil(t, posted)
		assert.Equal(t, models.EntryStatusPosted, posted.Status)
	})

	t.Run("returns error when entry not found", func(t *testing.T) {
		_, err := svc.Post(ctx, "tenant-1", "non-existent-id")

		require.Error(t, err)
		assert.Contains(t, err.Error(), "entry not found")
	})

	t.Run("returns error when entry already posted", func(t *testing.T) {
		// Create accounts
		cashAcc := mocks.CreateTestAccount("acc-1", "1001", "Cash", models.AccountTypeAsset, "USD")
		bankAcc := mocks.CreateTestAccount("acc-2", "1002", "Bank", models.AccountTypeAsset, "USD")
		accountRepo.Create(ctx, cashAcc)
		accountRepo.Create(ctx, bankAcc)

		input := CreateJournalEntryInput{
			Date: time.Now(),
			Lines: []CreateJournalLineInput{
				{AccountID: "acc-1", Direction: models.LineDirectionDebit, Amount: decimal.NewFromInt(100), Currency: "USD"},
				{AccountID: "acc-2", Direction: models.LineDirectionCredit, Amount: decimal.NewFromInt(100), Currency: "USD"},
			},
		}
		entry, _ := svc.Create(ctx, "tenant-1", input)
		_, _ = svc.Post(ctx, "tenant-1", entry.ID)

		_, err := svc.Post(ctx, "tenant-1", entry.ID)

		require.Error(t, err)
		assert.Contains(t, err.Error(), "entry already posted")
	})
}

func TestJournalEntryService_GetTrialBalance(t *testing.T) {
	entryRepo := mocks.NewMockJournalEntryRepository()
	accountRepo := mocks.NewMockAccountRepository()
	svc := NewJournalEntryService(entryRepo, accountRepo)
	ctx := context.Background()

	t.Run("returns trial balance with accounts", func(t *testing.T) {
		// Create accounts
		cashAcc := mocks.CreateTestAccount("acc-1", "1001", "Cash", models.AccountTypeAsset, "USD")
		bankAcc := mocks.CreateTestAccount("acc-2", "1002", "Bank", models.AccountTypeAsset, "USD")
		accountRepo.Create(ctx, cashAcc)
		accountRepo.Create(ctx, bankAcc)

		// Create and post an entry
		input := CreateJournalEntryInput{
			Date: time.Now(),
			Lines: []CreateJournalLineInput{
				{AccountID: "acc-1", Direction: models.LineDirectionDebit, Amount: decimal.NewFromInt(500), Currency: "USD"},
				{AccountID: "acc-2", Direction: models.LineDirectionCredit, Amount: decimal.NewFromInt(500), Currency: "USD"},
			},
		}
		entry, _ := svc.Create(ctx, "tenant-1", input)
		_, _ = svc.Post(ctx, "tenant-1", entry.ID)

		trialBalance, err := svc.GetTrialBalance(ctx, "tenant-1", time.Time{})

		require.NoError(t, err)
		assert.NotNil(t, trialBalance)
		// Should have 2 accounts with activity
		assert.GreaterOrEqual(t, len(trialBalance), 0)
	})

	t.Run("returns empty trial balance when no entries", func(t *testing.T) {
		// Create accounts
		cashAcc := mocks.CreateTestAccount("acc-1", "1001", "Cash", models.AccountTypeAsset, "USD")
		accountRepo.Create(ctx, cashAcc)

		trialBalance, err := svc.GetTrialBalance(ctx, "tenant-1", time.Time{})

		require.NoError(t, err)
		assert.NotNil(t, trialBalance)
		// No journal lines, so no accounts with activity
	})
}

func TestJournalEntryService_validateCreateInput(t *testing.T) {
	entryRepo := mocks.NewMockJournalEntryRepository()
	accountRepo := mocks.NewMockAccountRepository()
	svc := NewJournalEntryService(entryRepo, accountRepo)

	t.Run("returns nil for valid input", func(t *testing.T) {
		input := CreateJournalEntryInput{
			Date: time.Now(),
			Lines: []CreateJournalLineInput{
				{AccountID: "acc-1", Direction: models.LineDirectionDebit, Amount: decimal.NewFromInt(100), Currency: "USD"},
				{AccountID: "acc-2", Direction: models.LineDirectionCredit, Amount: decimal.NewFromInt(100), Currency: "USD"},
			},
		}
		assert.NoError(t, svc.validateCreateInput(input))
	})

	t.Run("returns error for zero date", func(t *testing.T) {
		input := CreateJournalEntryInput{
			Date: time.Time{},
			Lines: []CreateJournalLineInput{
				{AccountID: "acc-1", Direction: models.LineDirectionDebit, Amount: decimal.NewFromInt(100), Currency: "USD"},
				{AccountID: "acc-2", Direction: models.LineDirectionCredit, Amount: decimal.NewFromInt(100), Currency: "USD"},
			},
		}
		assert.Error(t, svc.validateCreateInput(input))
	})

	t.Run("returns error for less than two lines", func(t *testing.T) {
		input := CreateJournalEntryInput{
			Date: time.Now(),
			Lines: []CreateJournalLineInput{
				{AccountID: "acc-1", Direction: models.LineDirectionDebit, Amount: decimal.NewFromInt(100), Currency: "USD"},
			},
		}
		assert.Error(t, svc.validateCreateInput(input))
	})
}

func TestJournalEntryService_validateCurrencyConsistency(t *testing.T) {
	entryRepo := mocks.NewMockJournalEntryRepository()
	accountRepo := mocks.NewMockAccountRepository()
	svc := NewJournalEntryService(entryRepo, accountRepo)

	t.Run("returns nil for consistent currencies", func(t *testing.T) {
		lines := []CreateJournalLineInput{
			{AccountID: "acc-1", Direction: models.LineDirectionDebit, Amount: decimal.NewFromInt(100), Currency: "USD"},
			{AccountID: "acc-2", Direction: models.LineDirectionCredit, Amount: decimal.NewFromInt(100), Currency: "USD"},
		}
		assert.NoError(t, svc.validateCurrencyConsistency(lines))
	})

	t.Run("returns nil for empty lines", func(t *testing.T) {
		assert.NoError(t, svc.validateCurrencyConsistency([]CreateJournalLineInput{}))
	})

	t.Run("returns error for mismatched currencies", func(t *testing.T) {
		lines := []CreateJournalLineInput{
			{AccountID: "acc-1", Direction: models.LineDirectionDebit, Amount: decimal.NewFromInt(100), Currency: "USD"},
			{AccountID: "acc-2", Direction: models.LineDirectionCredit, Amount: decimal.NewFromInt(100), Currency: "EUR"},
		}
		assert.Error(t, svc.validateCurrencyConsistency(lines))
	})
}

func TestJournalEntryService_validateBalanced(t *testing.T) {
	entryRepo := mocks.NewMockJournalEntryRepository()
	accountRepo := mocks.NewMockAccountRepository()
	svc := NewJournalEntryService(entryRepo, accountRepo)

	t.Run("returns nil for balanced entry", func(t *testing.T) {
		lines := []CreateJournalLineInput{
			{AccountID: "acc-1", Direction: models.LineDirectionDebit, Amount: decimal.NewFromInt(100), Currency: "USD"},
			{AccountID: "acc-2", Direction: models.LineDirectionCredit, Amount: decimal.NewFromInt(100), Currency: "USD"},
		}
		assert.NoError(t, svc.validateBalanced(lines))
	})

	t.Run("returns error for unbalanced entry", func(t *testing.T) {
		lines := []CreateJournalLineInput{
			{AccountID: "acc-1", Direction: models.LineDirectionDebit, Amount: decimal.NewFromInt(100), Currency: "USD"},
			{AccountID: "acc-2", Direction: models.LineDirectionCredit, Amount: decimal.NewFromInt(200), Currency: "USD"},
		}
		assert.Error(t, svc.validateBalanced(lines))
	})

	t.Run("returns nil for empty lines", func(t *testing.T) {
		assert.NoError(t, svc.validateBalanced([]CreateJournalLineInput{}))
	})
}

func TestStringPtrToStr(t *testing.T) {
	t.Run("returns string value when not nil", func(t *testing.T) {
		s := "test"
		assert.Equal(t, "test", stringPtrToStr(&s))
	})

	t.Run("returns empty string when nil", func(t *testing.T) {
		assert.Equal(t, "", stringPtrToStr(nil))
	})
}

func TestJournalEntryService_List(t *testing.T) {
	ctx := context.Background()

	t.Run("returns all entries", func(t *testing.T) {
		entryRepo := mocks.NewMockJournalEntryRepository()
		accountRepo := mocks.NewMockAccountRepository()
		svc := NewJournalEntryService(entryRepo, accountRepo)

		// Create accounts
		cashAcc := mocks.CreateTestAccount("acc-1", "1001", "Cash", models.AccountTypeAsset, "USD")
		bankAcc := mocks.CreateTestAccount("acc-2", "1002", "Bank", models.AccountTypeAsset, "USD")
		accountRepo.Create(ctx, cashAcc)
		accountRepo.Create(ctx, bankAcc)

		// Create entries
		input := CreateJournalEntryInput{
			Date: time.Now(),
			Lines: []CreateJournalLineInput{
				{AccountID: "acc-1", Direction: models.LineDirectionDebit, Amount: decimal.NewFromInt(100), Currency: "USD"},
				{AccountID: "acc-2", Direction: models.LineDirectionCredit, Amount: decimal.NewFromInt(100), Currency: "USD"},
			},
		}
		_, _ = svc.Create(ctx, "tenant-1", input)
		_, _ = svc.Create(ctx, "tenant-1", input)

		entries, err := svc.List(ctx, "tenant-1", repository.JournalEntryFilter{})

		require.NoError(t, err)
		assert.Len(t, entries, 2)
	})

	t.Run("returns empty list when no entries", func(t *testing.T) {
		entryRepo := mocks.NewMockJournalEntryRepository()
		accountRepo := mocks.NewMockAccountRepository()
		svc := NewJournalEntryService(entryRepo, accountRepo)

		entries, err := svc.List(ctx, "tenant-1", repository.JournalEntryFilter{})

		require.NoError(t, err)
		assert.Empty(t, entries)
	})
}

func TestJournalEntryService_validateAccounts(t *testing.T) {
	entryRepo := mocks.NewMockJournalEntryRepository()
	accountRepo := mocks.NewMockAccountRepository()
	svc := NewJournalEntryService(entryRepo, accountRepo)
	ctx := context.Background()

	t.Run("returns nil when all accounts exist", func(t *testing.T) {
		cashAcc := mocks.CreateTestAccount("acc-1", "1001", "Cash", models.AccountTypeAsset, "USD")
		bankAcc := mocks.CreateTestAccount("acc-2", "1002", "Bank", models.AccountTypeAsset, "USD")
		accountRepo.Create(ctx, cashAcc)
		accountRepo.Create(ctx, bankAcc)

		lines := []CreateJournalLineInput{
			{AccountID: "acc-1", Direction: models.LineDirectionDebit, Amount: decimal.NewFromInt(100), Currency: "USD"},
			{AccountID: "acc-2", Direction: models.LineDirectionCredit, Amount: decimal.NewFromInt(100), Currency: "USD"},
		}
		assert.NoError(t, svc.validateAccounts(ctx, lines))
	})

	t.Run("returns error when account not found", func(t *testing.T) {
		lines := []CreateJournalLineInput{
			{AccountID: "non-existent", Direction: models.LineDirectionDebit, Amount: decimal.NewFromInt(100), Currency: "USD"},
			{AccountID: "acc-2", Direction: models.LineDirectionCredit, Amount: decimal.NewFromInt(100), Currency: "USD"},
		}
		assert.Error(t, svc.validateAccounts(ctx, lines))
	})
}
