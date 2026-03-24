package service

import (
	"context"
	"testing"
	"time"

	"github.com/mbookeeping/journal_service/internal/models"
	"github.com/mbookeeping/journal_service/tests/mocks"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJournalEntryService_GetTrialBalanceMergesDuplicateAccountCodes(t *testing.T) {
	entryRepo := mocks.NewMockJournalEntryRepository()
	accountRepo := mocks.NewMockAccountRepository()
	svc := NewJournalEntryService(entryRepo, accountRepo)
	ctx := context.Background()

	cashA := mocks.CreateTestAccount("cash-a", "1000", "Cash", models.AccountTypeAsset, "HKD")
	cashB := mocks.CreateTestAccount("cash-b", "1000", "Cash", models.AccountTypeAsset, "HKD")
	income := mocks.CreateTestAccount("income", "4000", "Operating Income", models.AccountTypeIncome, "HKD")
	require.NoError(t, accountRepo.Create(ctx, cashA))
	require.NoError(t, accountRepo.Create(ctx, cashB))
	require.NoError(t, accountRepo.Create(ctx, income))

	entryOne := mocks.CreateTestEntry("entry-1", "auto-posted", models.EntryStatusPosted)
	entryOne.Date = time.Date(2026, time.March, 24, 0, 0, 0, 0, time.UTC)
	require.NoError(t, entryRepo.CreateEntry(ctx, entryOne))
	require.NoError(t, entryRepo.CreateLine(ctx, mocks.CreateTestJournalLine("line-1", entryOne.ID, cashA.ID, models.LineDirectionDebit, decimal.NewFromInt(100), "HKD")))
	require.NoError(t, entryRepo.CreateLine(ctx, mocks.CreateTestJournalLine("line-2", entryOne.ID, income.ID, models.LineDirectionCredit, decimal.NewFromInt(100), "HKD")))

	entryTwo := mocks.CreateTestEntry("entry-2", "manual", models.EntryStatusPosted)
	entryTwo.Date = time.Date(2026, time.March, 24, 0, 0, 0, 0, time.UTC)
	require.NoError(t, entryRepo.CreateEntry(ctx, entryTwo))
	require.NoError(t, entryRepo.CreateLine(ctx, mocks.CreateTestJournalLine("line-3", entryTwo.ID, cashB.ID, models.LineDirectionDebit, decimal.NewFromInt(40), "HKD")))
	require.NoError(t, entryRepo.CreateLine(ctx, mocks.CreateTestJournalLine("line-4", entryTwo.ID, income.ID, models.LineDirectionCredit, decimal.NewFromInt(40), "HKD")))

	items, err := svc.GetTrialBalance(ctx, "tenant-1", time.Time{})
	require.NoError(t, err)
	require.Len(t, items, 2)

	byCode := map[string]*TrialBalanceItem{}
	for _, item := range items {
		byCode[item.AccountCode] = item
	}

	require.Contains(t, byCode, "1000")
	require.Contains(t, byCode, "4000")
	assert.True(t, byCode["1000"].DrBalance.Equal(decimal.NewFromInt(140)))
	assert.True(t, byCode["1000"].CrBalance.IsZero())
	assert.True(t, byCode["4000"].CrBalance.Equal(decimal.NewFromInt(140)))
	assert.True(t, byCode["4000"].DrBalance.IsZero())
}
