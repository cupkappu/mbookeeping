package service

import (
	"context"
	"testing"

	"github.com/mbookeeping/journal_service/internal/models"
	"github.com/mbookeeping/journal_service/internal/repository"
	"github.com/mbookeeping/journal_service/tests/mocks"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAccountService_Create(t *testing.T) {
	repo := mocks.NewMockAccountRepository()
	svc := NewAccountService(repo)
	ctx := context.Background()

	t.Run("creates account with valid input", func(t *testing.T) {
		input := CreateAccountInput{
			Code:     "1001",
			Name:     "Cash",
			Type:     models.AccountTypeAsset,
			Currency: "USD",
		}

		account, err := svc.Create(ctx, "tenant-1", input)

		require.NoError(t, err)
		assert.NotNil(t, account)
		assert.NotEmpty(t, account.ID)
		assert.Equal(t, "1001", account.Code)
		assert.Equal(t, "Cash", account.Name)
		assert.Equal(t, models.AccountTypeAsset, account.Type)
		assert.Equal(t, "USD", account.Currency)
		assert.True(t, account.Balance.IsZero())
		assert.Equal(t, models.AccountStatusActive, account.Status)
	})

	t.Run("returns error when code is empty", func(t *testing.T) {
		input := CreateAccountInput{
			Code:     "",
			Name:     "Cash",
			Type:     models.AccountTypeAsset,
			Currency: "USD",
		}

		account, err := svc.Create(ctx, "tenant-1", input)

		require.Error(t, err)
		assert.Nil(t, account)
		assert.Contains(t, err.Error(), "code is required")
	})

	t.Run("returns error when name is empty", func(t *testing.T) {
		input := CreateAccountInput{
			Code:     "1001",
			Name:     "",
			Type:     models.AccountTypeAsset,
			Currency: "USD",
		}

		account, err := svc.Create(ctx, "tenant-1", input)

		require.Error(t, err)
		assert.Nil(t, account)
		assert.Contains(t, err.Error(), "name is required")
	})

	t.Run("returns error when type is invalid", func(t *testing.T) {
		input := CreateAccountInput{
			Code:     "1001",
			Name:     "Cash",
			Type:     models.AccountType("INVALID"),
			Currency: "USD",
		}

		account, err := svc.Create(ctx, "tenant-1", input)

		require.Error(t, err)
		assert.Nil(t, account)
		assert.Contains(t, err.Error(), "invalid account type")
	})

	t.Run("returns error when currency is empty", func(t *testing.T) {
		input := CreateAccountInput{
			Code:     "1001",
			Name:     "Cash",
			Type:     models.AccountTypeAsset,
			Currency: "",
		}

		account, err := svc.Create(ctx, "tenant-1", input)

		require.Error(t, err)
		assert.Nil(t, account)
		assert.Contains(t, err.Error(), "currency is required")
	})

	t.Run("normalizes trimmed input and currency casing", func(t *testing.T) {
		input := CreateAccountInput{
			Code:     " 1002 ",
			Name:     " Cash Reserve ",
			Type:     models.AccountTypeAsset,
			Currency: " hkd ",
		}

		account, err := svc.Create(ctx, "tenant-1", input)

		require.NoError(t, err)
		assert.NotNil(t, account)
		assert.Equal(t, "1002", account.Code)
		assert.Equal(t, "Cash Reserve", account.Name)
		assert.Equal(t, "HKD", account.Currency)
	})
}

func TestAccountService_GetByID(t *testing.T) {
	repo := mocks.NewMockAccountRepository()
	svc := NewAccountService(repo)
	ctx := context.Background()

	t.Run("returns account when found", func(t *testing.T) {
		// Create an account first
		existingAccount, _ := svc.Create(ctx, "tenant-1", CreateAccountInput{
			Code:     "1001",
			Name:     "Cash",
			Type:     models.AccountTypeAsset,
			Currency: "USD",
		})

		account, err := svc.GetByID(ctx, "tenant-1", existingAccount.ID)

		require.NoError(t, err)
		assert.NotNil(t, account)
		assert.Equal(t, existingAccount.ID, account.ID)
	})

	t.Run("returns nil when not found", func(t *testing.T) {
		account, err := svc.GetByID(ctx, "tenant-1", "non-existent-id")

		require.NoError(t, err)
		assert.Nil(t, account)
	})
}

func TestAccountService_Update(t *testing.T) {
	repo := mocks.NewMockAccountRepository()
	svc := NewAccountService(repo)
	ctx := context.Background()

	t.Run("updates account name", func(t *testing.T) {
		account, _ := svc.Create(ctx, "tenant-1", CreateAccountInput{
			Code:     "1001",
			Name:     "Cash",
			Type:     models.AccountTypeAsset,
			Currency: "USD",
		})

		newName := "Bank Account"
		updatedAccount, err := svc.Update(ctx, "tenant-1", account.ID, UpdateAccountInput{
			Name: &newName,
		})

		require.NoError(t, err)
		assert.Equal(t, "Bank Account", updatedAccount.Name)
	})

	t.Run("updates account status", func(t *testing.T) {
		account, _ := svc.Create(ctx, "tenant-1", CreateAccountInput{
			Code:     "1001",
			Name:     "Cash",
			Type:     models.AccountTypeAsset,
			Currency: "USD",
		})

		status := models.AccountStatusInactive
		updatedAccount, err := svc.Update(ctx, "tenant-1", account.ID, UpdateAccountInput{
			Status: &status,
		})

		require.NoError(t, err)
		assert.Equal(t, models.AccountStatusInactive, updatedAccount.Status)
	})

	t.Run("returns error when account not found", func(t *testing.T) {
		status := models.AccountStatusInactive
		_, err := svc.Update(ctx, "tenant-1", "non-existent-id", UpdateAccountInput{
			Status: &status,
		})

		require.Error(t, err)
		assert.Contains(t, err.Error(), "account not found")
	})
}

func TestAccountService_List(t *testing.T) {
	repo := mocks.NewMockAccountRepository()
	svc := NewAccountService(repo)
	ctx := context.Background()

	t.Run("returns all accounts", func(t *testing.T) {
		_, _ = svc.Create(ctx, "tenant-1", CreateAccountInput{
			Code:     "1001",
			Name:     "Cash",
			Type:     models.AccountTypeAsset,
			Currency: "USD",
		})
		_, _ = svc.Create(ctx, "tenant-1", CreateAccountInput{
			Code:     "2001",
			Name:     "Accounts Payable",
			Type:     models.AccountTypeLiability,
			Currency: "USD",
		})

		accounts, err := svc.List(ctx, "tenant-1", repository.AccountFilter{})

		require.NoError(t, err)
		assert.Len(t, accounts, 2)
	})
}

func TestAccountService_GetSummary(t *testing.T) {
	repo := mocks.NewMockAccountRepository()
	svc := NewAccountService(repo)
	ctx := context.Background()

	t.Run("calculates summary with assets and liabilities", func(t *testing.T) {
		// Create asset account with balance
		assetAcc, _ := svc.Create(ctx, "tenant-1", CreateAccountInput{
			Code:     "1001",
			Name:     "Cash",
			Type:     models.AccountTypeAsset,
			Currency: "USD",
		})
		// Manually set balance for testing
		assetAcc.Balance = decimal.NewFromInt(1000)
		repo.Update(ctx, assetAcc)

		// Create liability account with balance
		liabilityAcc, _ := svc.Create(ctx, "tenant-1", CreateAccountInput{
			Code:     "2001",
			Name:     "Accounts Payable",
			Type:     models.AccountTypeLiability,
			Currency: "USD",
		})
		liabilityAcc.Balance = decimal.NewFromInt(300)
		repo.Update(ctx, liabilityAcc)

		summary, err := svc.GetSummary(ctx, "tenant-1", nil)

		require.NoError(t, err)
		assert.NotNil(t, summary)
		assert.True(t, summary.TotalAssets.Equal(decimal.NewFromInt(1000)))
		assert.True(t, summary.TotalLiabilities.Equal(decimal.NewFromInt(300)))
		// Equity calculated as assets - liabilities
		assert.True(t, summary.TotalEquity.Equal(decimal.NewFromInt(700)))
	})

	t.Run("returns zero summary when no accounts", func(t *testing.T) {
		// Create a fresh repository to avoid state leakage
		repo := mocks.NewMockAccountRepository()
		svc := NewAccountService(repo)

		summary, err := svc.GetSummary(ctx, "tenant-1", nil)

		require.NoError(t, err)
		assert.NotNil(t, summary)
		// When there are no accounts, all totals should be zero
		assert.True(t, summary.TotalAssets.IsZero(), "TotalAssets should be zero")
		assert.True(t, summary.TotalLiabilities.IsZero(), "TotalLiabilities should be zero")
	})
}

func TestCreateAccountInput_Validate(t *testing.T) {
	t.Run("returns nil for valid input", func(t *testing.T) {
		input := CreateAccountInput{
			Code:     "1001",
			Name:     "Cash",
			Type:     models.AccountTypeAsset,
			Currency: "USD",
		}
		assert.NoError(t, input.Validate())
	})

	t.Run("returns error for empty code", func(t *testing.T) {
		input := CreateAccountInput{
			Code:     "",
			Name:     "Cash",
			Type:     models.AccountTypeAsset,
			Currency: "USD",
		}
		assert.Error(t, input.Validate())
	})

	t.Run("returns error for empty name", func(t *testing.T) {
		input := CreateAccountInput{
			Code:     "1001",
			Name:     "",
			Type:     models.AccountTypeAsset,
			Currency: "USD",
		}
		assert.Error(t, input.Validate())
	})

	t.Run("returns error for invalid type", func(t *testing.T) {
		input := CreateAccountInput{
			Code:     "1001",
			Name:     "Cash",
			Type:     models.AccountType("INVALID"),
			Currency: "USD",
		}
		assert.Error(t, input.Validate())
	})

	t.Run("returns error for empty currency", func(t *testing.T) {
		input := CreateAccountInput{
			Code:     "1001",
			Name:     "Cash",
			Type:     models.AccountTypeAsset,
			Currency: "",
		}
		assert.ErrorIs(t, input.Validate(), ErrAccountCurrencyRequired)
	})

	t.Run("returns error for invalid currency format", func(t *testing.T) {
		input := CreateAccountInput{
			Code:     "1001",
			Name:     "Cash",
			Type:     models.AccountTypeAsset,
			Currency: "US",
		}
		assert.ErrorIs(t, input.Validate(), ErrInvalidAccountCurrency)
	})
}

func TestValidationError(t *testing.T) {
	t.Run("formats error message correctly", func(t *testing.T) {
		err := &ValidationError{
			Field:   "test",
			Message: "test message",
		}
		assert.Equal(t, "test: test message", err.Error())
	})
}
