package integration

import (
	"context"
	"testing"
	"time"

	"github.com/mbookeeping/journal_service/internal/models"
	"github.com/mbookeeping/journal_service/internal/service"
	"github.com/mbookeeping/journal_service/tests/mocks"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestService(t *testing.T) (*service.JournalEntryService, *mocks.MockAccountRepository, *mocks.MockJournalEntryRepository) {
	accountRepo := mocks.NewMockAccountRepository()
	entryRepo := mocks.NewMockJournalEntryRepository()
	entrySvc := service.NewJournalEntryService(entryRepo, accountRepo)
	return entrySvc, accountRepo, entryRepo
}

func TestJournalEntryService_Create_Balanced(t *testing.T) {
	ctx := context.Background()
	entrySvc, accountRepo, _ := setupTestService(t)

	// Create test accounts
	accountRepo.Create(ctx, mocks.CreateTestAccount("acc-1", "1001", "Cash", models.AccountTypeAsset, "USD"))
	accountRepo.Create(ctx, mocks.CreateTestAccount("acc-2", "4001", "Revenue", models.AccountTypeIncome, "USD"))

	input := service.CreateJournalEntryInput{
		Date:        time.Now(),
		Description: stringPtr("Test entry"),
		Lines: []service.CreateJournalLineInput{
			{
				AccountID: "acc-1",
				Direction: models.LineDirectionDebit,
				Amount:    decimal.NewFromFloat(1000),
				Currency:  "USD",
			},
			{
				AccountID: "acc-2",
				Direction: models.LineDirectionCredit,
				Amount:    decimal.NewFromFloat(1000),
				Currency:  "USD",
			},
		},
	}

	entry, err := entrySvc.Create(ctx, "test-tenant", input)
	require.NoError(t, err)
	assert.NotEmpty(t, entry.ID)
	assert.Equal(t, models.EntryStatusDraft, entry.Status)
}

func TestJournalEntryService_Create_Unbalanced(t *testing.T) {
	ctx := context.Background()
	entrySvc, accountRepo, _ := setupTestService(t)

	// Create test accounts
	accountRepo.Create(ctx, mocks.CreateTestAccount("acc-1", "1001", "Cash", models.AccountTypeAsset, "USD"))
	accountRepo.Create(ctx, mocks.CreateTestAccount("acc-2", "4001", "Revenue", models.AccountTypeIncome, "USD"))

	input := service.CreateJournalEntryInput{
		Date:        time.Now(),
		Description: stringPtr("Unbalanced entry"),
		Lines: []service.CreateJournalLineInput{
			{
				AccountID: "acc-1",
				Direction: models.LineDirectionDebit,
				Amount:    decimal.NewFromFloat(1000),
				Currency:  "USD",
			},
			{
				AccountID: "acc-2",
				Direction: models.LineDirectionCredit,
				Amount:    decimal.NewFromFloat(900), // Unbalanced
				Currency:  "USD",
			},
		},
	}

	_, err := entrySvc.Create(ctx, "test-tenant", input)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "debit and credit must balance")
}

func TestJournalEntryService_Create_CurrencyMismatch(t *testing.T) {
	ctx := context.Background()
	entrySvc, accountRepo, _ := setupTestService(t)

	// Create test accounts with different currencies
	accountRepo.Create(ctx, mocks.CreateTestAccount("acc-1", "1001", "Cash USD", models.AccountTypeAsset, "USD"))
	accountRepo.Create(ctx, mocks.CreateTestAccount("acc-2", "4001", "Revenue EUR", models.AccountTypeIncome, "EUR"))

	input := service.CreateJournalEntryInput{
		Date:        time.Now(),
		Description: stringPtr("Currency mismatch entry"),
		Lines: []service.CreateJournalLineInput{
			{
				AccountID: "acc-1",
				Direction: models.LineDirectionDebit,
				Amount:    decimal.NewFromFloat(1000),
				Currency:  "USD",
			},
			{
				AccountID: "acc-2",
				Direction: models.LineDirectionCredit,
				Amount:    decimal.NewFromFloat(1000),
				Currency:  "EUR", // Currency mismatch
			},
		},
	}

	_, err := entrySvc.Create(ctx, "test-tenant", input)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "same currency")
}

func TestJournalEntryService_Create_AccountNotFound(t *testing.T) {
	ctx := context.Background()
	entrySvc, accountRepo, _ := setupTestService(t)

	// Create only one account
	accountRepo.Create(ctx, mocks.CreateTestAccount("acc-1", "1001", "Cash", models.AccountTypeAsset, "USD"))

	input := service.CreateJournalEntryInput{
		Date:        time.Now(),
		Description: stringPtr("Account not found"),
		Lines: []service.CreateJournalLineInput{
			{
				AccountID: "acc-1",
				Direction: models.LineDirectionDebit,
				Amount:    decimal.NewFromFloat(1000),
				Currency:  "USD",
			},
			{
				AccountID: "acc-2", // Non-existent account
				Direction: models.LineDirectionCredit,
				Amount:    decimal.NewFromFloat(1000),
				Currency:  "USD",
			},
		},
	}

	_, err := entrySvc.Create(ctx, "test-tenant", input)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "account not found")
}

func TestJournalEntryService_Create_RequiresAtLeastTwoLines(t *testing.T) {
	ctx := context.Background()
	entrySvc, accountRepo, _ := setupTestService(t)

	// Create test account
	accountRepo.Create(ctx, mocks.CreateTestAccount("acc-1", "1001", "Cash", models.AccountTypeAsset, "USD"))

	input := service.CreateJournalEntryInput{
		Date:        time.Now(),
		Description: stringPtr("Only one line"),
		Lines: []service.CreateJournalLineInput{
			{
				AccountID: "acc-1",
				Direction: models.LineDirectionDebit,
				Amount:    decimal.NewFromFloat(1000),
				Currency:  "USD",
			},
		},
	}

	_, err := entrySvc.Create(ctx, "test-tenant", input)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "at least 2 lines")
}

func TestJournalEntryService_Post(t *testing.T) {
	ctx := context.Background()
	entrySvc, accountRepo, entryRepo := setupTestService(t)

	// Create test accounts
	accountRepo.Create(ctx, mocks.CreateTestAccount("acc-1", "1001", "Cash", models.AccountTypeAsset, "USD"))
	accountRepo.Create(ctx, mocks.CreateTestAccount("acc-2", "4001", "Revenue", models.AccountTypeIncome, "USD"))

	// Create a journal entry
	entry := mocks.CreateTestEntry("entry-1", "Test entry", models.EntryStatusDraft)
	entryRepo.CreateEntry(ctx, entry)

	input := service.CreateJournalEntryInput{
		Date:        time.Now(),
		Description: stringPtr("Test entry"),
		Lines: []service.CreateJournalLineInput{
			{
				AccountID: "acc-1",
				Direction: models.LineDirectionDebit,
				Amount:    decimal.NewFromFloat(1000),
				Currency:  "USD",
			},
			{
				AccountID: "acc-2",
				Direction: models.LineDirectionCredit,
				Amount:    decimal.NewFromFloat(1000),
				Currency:  "USD",
			},
		},
	}

	createdEntry, err := entrySvc.Create(ctx, "test-tenant", input)
	require.NoError(t, err)

	// Post the entry
	postedEntry, err := entrySvc.Post(ctx, "test-tenant", createdEntry.ID)
	require.NoError(t, err)
	assert.Equal(t, models.EntryStatusPosted, postedEntry.Status)
}

func TestAccountService_Create(t *testing.T) {
	ctx := context.Background()
	accountRepo := mocks.NewMockAccountRepository()
	accountSvc := service.NewAccountService(accountRepo)

	input := service.CreateAccountInput{
		Code:     "1001",
		Name:     "Cash",
		Type:     models.AccountTypeAsset,
		Currency: "USD",
	}

	account, err := accountSvc.Create(ctx, "test-tenant", input)
	require.NoError(t, err)
	assert.NotEmpty(t, account.ID)
	assert.Equal(t, "1001", account.Code)
	assert.Equal(t, "Cash", account.Name)
	assert.Equal(t, models.AccountTypeAsset, account.Type)
	assert.Equal(t, models.AccountStatusActive, account.Status)
}

func TestAccountService_Create_ValidationErrors(t *testing.T) {
	ctx := context.Background()
	accountRepo := mocks.NewMockAccountRepository()
	accountSvc := service.NewAccountService(accountRepo)

	tests := []struct {
		name        string
		input       service.CreateAccountInput
		expectedErr string
	}{
		{
			name:        "empty code",
			input:       service.CreateAccountInput{Code: "", Name: "Test", Type: models.AccountTypeAsset, Currency: "USD"},
			expectedErr: "code is required",
		},
		{
			name:        "empty name",
			input:       service.CreateAccountInput{Code: "1001", Name: "", Type: models.AccountTypeAsset, Currency: "USD"},
			expectedErr: "name is required",
		},
		{
			name:        "invalid type",
			input:       service.CreateAccountInput{Code: "1001", Name: "Test", Type: "INVALID", Currency: "USD"},
			expectedErr: "invalid account type",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := accountSvc.Create(ctx, "test-tenant", tt.input)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), tt.expectedErr)
		})
	}
}

// Helper function to create string pointer
func stringPtr(s string) *string {
	return &s
}
