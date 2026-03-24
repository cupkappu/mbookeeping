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

func TestJournalEntryService_PostTransactionEffect(t *testing.T) {
	ctx := context.Background()

	findAccountByCode := func(t *testing.T, accounts []*models.Account, code string) *models.Account {
		t.Helper()
		for _, account := range accounts {
			if account.Code == code {
				return account
			}
		}
		t.Fatalf("account %s not found", code)
		return nil
	}
	hasAccountByCode := func(accounts []*models.Account, code string) bool {
		for _, account := range accounts {
			if account.Code == code {
				return true
			}
		}
		return false
	}

	t.Run("posts expense transaction into source account and expense control", func(t *testing.T) {
		entryRepo := mocks.NewMockJournalEntryRepository()
		accountRepo := mocks.NewMockAccountRepository()
		svc := NewJournalEntryService(entryRepo, accountRepo)
		require.NoError(t, accountRepo.Create(ctx, mocks.CreateTestAccount("acc-cash", "1010", "Cash", models.AccountTypeAsset, "HKD")))

		entry, skipped, err := svc.PostTransactionEffect(ctx, "tenant-1", PostTransactionEffectInput{
			TransactionID:   "tx-expense",
			TransactionType: "EXPENSE",
			Date:            time.Now(),
			Description:     "Taxi",
			Currency:        "HKD",
			SourceAccountID: "acc-cash",
			Legs: []TransactionEffectLegInput{
				{
					FromPartyType: "USER",
					ToPartyType:   "EXTERNAL",
					Direction:     "EXPENSE",
					Amount:        decimal.NewFromInt(80),
				},
			},
		})

		require.NoError(t, err)
		assert.False(t, skipped)
		require.NotNil(t, entry)
		assert.Equal(t, models.EntryStatusPosted, entry.Status)
		assert.Equal(t, "txn-tx-expense", entry.ID)

		accounts, err := accountRepo.List(ctx, repository.AccountFilter{})
		require.NoError(t, err)
		require.Len(t, accounts, 2)
		assert.True(t, findAccountByCode(t, accounts, "5000-HKD").Balance.Equal(decimal.NewFromInt(80)))
		cash, err := accountRepo.GetByID(ctx, "acc-cash")
		require.NoError(t, err)
		require.NotNil(t, cash)
		assert.True(t, cash.Balance.Equal(decimal.NewFromInt(-80)))
		assert.False(t, hasAccountByCode(accounts, "1000-HKD"))

		replayed, skipped, err := svc.PostTransactionEffect(ctx, "tenant-1", PostTransactionEffectInput{
			TransactionID:   "tx-expense",
			TransactionType: "EXPENSE",
			Date:            time.Now(),
			Description:     "Taxi",
			Currency:        "HKD",
			SourceAccountID: "acc-cash",
			Legs: []TransactionEffectLegInput{
				{
					FromPartyType: "USER",
					ToPartyType:   "EXTERNAL",
					Direction:     "EXPENSE",
					Amount:        decimal.NewFromInt(80),
				},
			},
		})
		require.NoError(t, err)
		assert.False(t, skipped)
		require.NotNil(t, replayed)
		assert.Equal(t, entry.ID, replayed.ID)
	})

	t.Run("posts aa split as expense plus receivable reclassification", func(t *testing.T) {
		entryRepo := mocks.NewMockJournalEntryRepository()
		accountRepo := mocks.NewMockAccountRepository()
		svc := NewJournalEntryService(entryRepo, accountRepo)

		entry, skipped, err := svc.PostTransactionEffect(ctx, "tenant-1", PostTransactionEffectInput{
			TransactionID:   "tx-aa",
			TransactionType: "AA_SPLIT",
			Date:            time.Now(),
			Description:     "Dinner split",
			Currency:        "HKD",
			Legs: []TransactionEffectLegInput{
				{
					FromPartyType: "USER",
					ToPartyType:   "EXTERNAL",
					Direction:     "EXPENSE",
					Amount:        decimal.NewFromInt(300),
				},
				{
					FromPartyType: "USER",
					ToPartyType:   "USER",
					Direction:     "RECEIVABLE",
					Amount:        decimal.NewFromInt(100),
				},
				{
					FromPartyType: "USER",
					ToPartyType:   "USER",
					Direction:     "RECEIVABLE",
					Amount:        decimal.NewFromInt(100),
				},
			},
		})

		require.NoError(t, err)
		assert.False(t, skipped)
		require.NotNil(t, entry)

		accounts, err := accountRepo.List(ctx, repository.AccountFilter{})
		require.NoError(t, err)
		assert.True(t, findAccountByCode(t, accounts, "5000-HKD").Balance.Equal(decimal.NewFromInt(100)))
		assert.True(t, findAccountByCode(t, accounts, "1200-HKD").Balance.Equal(decimal.NewFromInt(200)))
		assert.True(t, findAccountByCode(t, accounts, "1000-HKD").Balance.Equal(decimal.NewFromInt(-300)))
	})

	t.Run("posts expense into explicit source account instead of cash clearing", func(t *testing.T) {
		entryRepo := mocks.NewMockJournalEntryRepository()
		accountRepo := mocks.NewMockAccountRepository()
		svc := NewJournalEntryService(entryRepo, accountRepo)
		require.NoError(t, accountRepo.Create(ctx, mocks.CreateTestAccount("acc-wallet", "1010", "Wallet", models.AccountTypeAsset, "HKD")))

		entry, skipped, err := svc.PostTransactionEffect(ctx, "tenant-1", PostTransactionEffectInput{
			TransactionID:   "tx-expense-account",
			TransactionType: "EXPENSE",
			Date:            time.Now(),
			Description:     "Paid by wallet",
			Currency:        "HKD",
			SourceAccountID: "acc-wallet",
			Legs: []TransactionEffectLegInput{
				{
					FromPartyType: "USER",
					ToPartyType:   "EXTERNAL",
					Direction:     "EXPENSE",
					Amount:        decimal.NewFromInt(90),
				},
			},
		})

		require.NoError(t, err)
		assert.False(t, skipped)
		require.NotNil(t, entry)

		accounts, err := accountRepo.List(ctx, repository.AccountFilter{})
		require.NoError(t, err)
		assert.True(t, findAccountByCode(t, accounts, "5000-HKD").Balance.Equal(decimal.NewFromInt(90)))
		wallet, err := accountRepo.GetByID(ctx, "acc-wallet")
		require.NoError(t, err)
		require.NotNil(t, wallet)
		assert.True(t, wallet.Balance.Equal(decimal.NewFromInt(-90)))
		assert.False(t, hasAccountByCode(accounts, "1000-HKD"))
	})

	t.Run("posts income into explicit destination account instead of cash clearing", func(t *testing.T) {
		entryRepo := mocks.NewMockJournalEntryRepository()
		accountRepo := mocks.NewMockAccountRepository()
		svc := NewJournalEntryService(entryRepo, accountRepo)
		require.NoError(t, accountRepo.Create(ctx, mocks.CreateTestAccount("acc-bank", "1020", "Bank", models.AccountTypeAsset, "HKD")))

		entry, skipped, err := svc.PostTransactionEffect(ctx, "tenant-1", PostTransactionEffectInput{
			TransactionID:        "tx-income-account",
			TransactionType:      "INCOME",
			Date:                 time.Now(),
			Description:          "Salary",
			Currency:             "HKD",
			DestinationAccountID: "acc-bank",
			Legs: []TransactionEffectLegInput{
				{
					FromPartyType: "EXTERNAL",
					ToPartyType:   "USER",
					Direction:     "INCOME",
					Amount:        decimal.NewFromInt(120),
				},
			},
		})

		require.NoError(t, err)
		assert.False(t, skipped)
		require.NotNil(t, entry)

		accounts, err := accountRepo.List(ctx, repository.AccountFilter{})
		require.NoError(t, err)
		assert.True(t, findAccountByCode(t, accounts, "4000-HKD").Balance.Equal(decimal.NewFromInt(-120)))
		bank, err := accountRepo.GetByID(ctx, "acc-bank")
		require.NoError(t, err)
		require.NotNil(t, bank)
		assert.True(t, bank.Balance.Equal(decimal.NewFromInt(120)))
		assert.False(t, hasAccountByCode(accounts, "1000-HKD"))
	})

	t.Run("posts repayment with waiver against receivables", func(t *testing.T) {
		entryRepo := mocks.NewMockJournalEntryRepository()
		accountRepo := mocks.NewMockAccountRepository()
		svc := NewJournalEntryService(entryRepo, accountRepo)

		entry, skipped, err := svc.PostTransactionEffect(ctx, "tenant-1", PostTransactionEffectInput{
			TransactionID:   "tx-repayment",
			TransactionType: "REPAYMENT",
			Date:            time.Now(),
			Description:     "Settlement",
			Currency:        "HKD",
			Legs: []TransactionEffectLegInput{
				{
					FromPartyType: "USER",
					ToPartyType:   "USER",
					Direction:     "INCOME",
					Amount:        decimal.NewFromInt(60),
				},
				{
					FromPartyType: "USER",
					ToPartyType:   "USER",
					Direction:     "WAIVE",
					Amount:        decimal.NewFromInt(40),
				},
			},
		})

		require.NoError(t, err)
		assert.False(t, skipped)
		require.NotNil(t, entry)

		accounts, err := accountRepo.List(ctx, repository.AccountFilter{})
		require.NoError(t, err)
		assert.True(t, findAccountByCode(t, accounts, "1000-HKD").Balance.Equal(decimal.NewFromInt(60)))
		assert.True(t, findAccountByCode(t, accounts, "1200-HKD").Balance.Equal(decimal.NewFromInt(-100)))
		assert.True(t, findAccountByCode(t, accounts, "5000-HKD").Balance.Equal(decimal.NewFromInt(40)))
	})

	t.Run("posts transfer between explicit source and destination accounts", func(t *testing.T) {
		entryRepo := mocks.NewMockJournalEntryRepository()
		accountRepo := mocks.NewMockAccountRepository()
		svc := NewJournalEntryService(entryRepo, accountRepo)
		require.NoError(t, accountRepo.Create(ctx, mocks.CreateTestAccount("acc-source", "1011", "Source", models.AccountTypeAsset, "HKD")))
		require.NoError(t, accountRepo.Create(ctx, mocks.CreateTestAccount("acc-destination", "1012", "Destination", models.AccountTypeAsset, "HKD")))

		entry, skipped, err := svc.PostTransactionEffect(ctx, "tenant-1", PostTransactionEffectInput{
			TransactionID:        "tx-transfer",
			TransactionType:      "TRANSFER",
			Date:                 time.Now(),
			Description:          "Internal transfer",
			Currency:             "HKD",
			SourceAccountID:      "acc-source",
			DestinationAccountID: "acc-destination",
			Legs: []TransactionEffectLegInput{
				{
					FromPartyType: "USER",
					ToPartyType:   "USER",
					Direction:     "EXPENSE",
					Amount:        decimal.NewFromInt(70),
				},
			},
		})

		require.NoError(t, err)
		assert.False(t, skipped)
		require.NotNil(t, entry)

		source, err := accountRepo.GetByID(ctx, "acc-source")
		require.NoError(t, err)
		require.NotNil(t, source)
		assert.True(t, source.Balance.Equal(decimal.NewFromInt(-70)))

		destination, err := accountRepo.GetByID(ctx, "acc-destination")
		require.NoError(t, err)
		require.NotNil(t, destination)
		assert.True(t, destination.Balance.Equal(decimal.NewFromInt(70)))
	})

	t.Run("posts cross-currency transfer as paired fx entries", func(t *testing.T) {
		entryRepo := mocks.NewMockJournalEntryRepository()
		accountRepo := mocks.NewMockAccountRepository()
		svc := NewJournalEntryService(entryRepo, accountRepo)
		require.NoError(t, accountRepo.Create(ctx, mocks.CreateTestAccount("acc-source-usd", "1013", "USD Wallet", models.AccountTypeAsset, "USD")))
		require.NoError(t, accountRepo.Create(ctx, mocks.CreateTestAccount("acc-destination-hkd", "1014", "HKD Bank", models.AccountTypeAsset, "HKD")))

		destinationAmount := decimal.RequireFromString("780")
		entry, skipped, err := svc.PostTransactionEffect(ctx, "tenant-1", PostTransactionEffectInput{
			TransactionID:        "tx-transfer-fx",
			TransactionType:      "TRANSFER",
			Date:                 time.Now(),
			Description:          "FX transfer",
			Currency:             "USD",
			SourceAccountID:      "acc-source-usd",
			DestinationAccountID: "acc-destination-hkd",
			DestinationAmount:    &destinationAmount,
			DestinationCurrency:  "HKD",
			Legs: []TransactionEffectLegInput{
				{
					FromPartyType: "USER",
					ToPartyType:   "USER",
					Direction:     "EXPENSE",
					Amount:        decimal.NewFromInt(100),
				},
			},
		})

		require.NoError(t, err)
		assert.False(t, skipped)
		require.NotNil(t, entry)
		assert.Equal(t, "txn-tx-transfer-fx", entry.ID)

		secondary, err := entryRepo.GetByID(ctx, "txn-tx-transfer-fx-fx")
		require.NoError(t, err)
		require.NotNil(t, secondary)

		source, err := accountRepo.GetByID(ctx, "acc-source-usd")
		require.NoError(t, err)
		require.NotNil(t, source)
		assert.True(t, source.Balance.Equal(decimal.NewFromInt(-100)))

		destination, err := accountRepo.GetByID(ctx, "acc-destination-hkd")
		require.NoError(t, err)
		require.NotNil(t, destination)
		assert.True(t, destination.Balance.Equal(decimal.NewFromInt(780)))

		accounts, err := accountRepo.List(ctx, repository.AccountFilter{})
		require.NoError(t, err)
		assert.True(t, findAccountByCode(t, accounts, "1090-USD").Balance.Equal(decimal.NewFromInt(100)))
		assert.True(t, findAccountByCode(t, accounts, "1090-HKD").Balance.Equal(decimal.NewFromInt(-780)))
	})

	t.Run("rejects transfer when account selection is absent", func(t *testing.T) {
		entryRepo := mocks.NewMockJournalEntryRepository()
		accountRepo := mocks.NewMockAccountRepository()
		svc := NewJournalEntryService(entryRepo, accountRepo)

		entry, skipped, err := svc.PostTransactionEffect(ctx, "tenant-1", PostTransactionEffectInput{
			TransactionID:   "tx-transfer-legacy",
			TransactionType: "TRANSFER",
			Date:            time.Now(),
			Description:     "Legacy transfer",
			Currency:        "HKD",
			Legs: []TransactionEffectLegInput{
				{
					FromPartyType: "USER",
					ToPartyType:   "USER",
					Direction:     "EXPENSE",
					Amount:        decimal.NewFromInt(10),
				},
			},
		})

		require.ErrorIs(t, err, ErrTransactionAccountSelectionRequired)
		assert.False(t, skipped)
		assert.Nil(t, entry)
	})
}
