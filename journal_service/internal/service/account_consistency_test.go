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

func TestAccountService_CreateReusesExistingAccount(t *testing.T) {
	repo := mocks.NewMockAccountRepository()
	svc := NewAccountService(repo)
	ctx := context.Background()

	existing, err := svc.Create(ctx, "tenant-1", CreateAccountInput{
		Code:     "1000",
		Name:     "Cash",
		Type:     models.AccountTypeAsset,
		Currency: "HKD",
	})
	require.NoError(t, err)

	created, err := svc.Create(ctx, "tenant-1", CreateAccountInput{
		Code:     "1000",
		Name:     "Cash",
		Type:     models.AccountTypeAsset,
		Currency: "HKD",
	})
	require.NoError(t, err)

	accounts, err := repo.List(ctx, repository.AccountFilter{})
	require.NoError(t, err)
	require.Len(t, accounts, 1)
	assert.Equal(t, existing.ID, created.ID)
}

func TestAccountService_CreateReactivatesExistingAccount(t *testing.T) {
	repo := mocks.NewMockAccountRepository()
	svc := NewAccountService(repo)
	ctx := context.Background()

	existing, err := svc.Create(ctx, "tenant-1", CreateAccountInput{
		Code:     "4000",
		Name:     "Operating Income",
		Type:     models.AccountTypeIncome,
		Currency: "HKD",
	})
	require.NoError(t, err)

	existing.Status = models.AccountStatusInactive
	existing.UpdatedAt = time.Now().Add(-time.Minute)
	require.NoError(t, repo.Update(ctx, existing))

	reactivated, err := svc.Create(ctx, "tenant-1", CreateAccountInput{
		Code:     "4000",
		Name:     "Operating Income",
		Type:     models.AccountTypeIncome,
		Currency: "HKD",
	})
	require.NoError(t, err)
	assert.Equal(t, existing.ID, reactivated.ID)
	assert.Equal(t, models.AccountStatusActive, reactivated.Status)
}

func TestAccountService_ListMergesDuplicateAccounts(t *testing.T) {
	repo := mocks.NewMockAccountRepository()
	svc := NewAccountService(repo)
	ctx := context.Background()

	now := time.Now().UTC()

	primary := mocks.CreateTestAccount("acc-primary", "1000", "Cash", models.AccountTypeAsset, "HKD")
	primary.Balance = decimal.NewFromInt(120)
	primary.Status = models.AccountStatusInactive
	primary.CreatedAt = now.Add(-2 * time.Hour)
	primary.UpdatedAt = now.Add(-90 * time.Minute)
	require.NoError(t, repo.Create(ctx, primary))

	duplicate := mocks.CreateTestAccount("acc-duplicate", "1000", "Cash", models.AccountTypeAsset, "HKD")
	duplicate.Balance = decimal.NewFromInt(30)
	duplicate.Status = models.AccountStatusActive
	duplicate.CreatedAt = now.Add(-time.Hour)
	duplicate.UpdatedAt = now
	require.NoError(t, repo.Create(ctx, duplicate))

	accounts, err := svc.List(ctx, "tenant-1", repository.AccountFilter{})
	require.NoError(t, err)
	require.Len(t, accounts, 1)
	assert.True(t, accounts[0].Balance.Equal(decimal.NewFromInt(150)))
	assert.Equal(t, models.AccountStatusActive, accounts[0].Status)
}
