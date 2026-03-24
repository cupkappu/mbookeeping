//go:build e2e
// +build e2e

package e2e

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTrialBalance_Empty(t *testing.T) {
	client, cleanup := setupTestTenant(t)
	defer cleanup()

	ctx := context.Background()

	// Get trial balance with no entries
	tb, err := client.GetTrialBalance(ctx, time.Now().Format("2006-01-02"))
	require.NoError(t, err)
	assert.Empty(t, tb)
}

func TestTrialBalance_WithEntries(t *testing.T) {
	client, cleanup := setupTestTenant(t)
	defer cleanup()

	ctx := context.Background()

	// Create accounts
	cashID, err := client.CreateAccount(ctx, "1001", "Cash", "ASSET", "USD")
	require.NoError(t, err)
	bankID, err := client.CreateAccount(ctx, "1002", "Bank", "ASSET", "USD")
	require.NoError(t, err)
	revenueID, err := client.CreateAccount(ctx, "4001", "Revenue", "INCOME", "USD")
	require.NoError(t, err)
	expenseID, err := client.CreateAccount(ctx, "5001", "Expenses", "EXPENSE", "USD")
	require.NoError(t, err)

	// Create several journal entries
	date := time.Now().Format("2006-01-02")

	// Entry 1: Cash $1000 from Revenue
	_, err = client.CreateJournalEntry(ctx, date, "Entry 1", []JournalLineInput{
		{AccountID: cashID, Direction: "DEBIT", Amount: "1000.00", Currency: "USD"},
		{AccountID: revenueID, Direction: "CREDIT", Amount: "1000.00", Currency: "USD"},
	})
	require.NoError(t, err)

	// Entry 2: Bank $500 from Revenue
	_, err = client.CreateJournalEntry(ctx, date, "Entry 2", []JournalLineInput{
		{AccountID: bankID, Direction: "DEBIT", Amount: "500.00", Currency: "USD"},
		{AccountID: revenueID, Direction: "CREDIT", Amount: "500.00", Currency: "USD"},
	})
	require.NoError(t, err)

	// Entry 3: Expenses $300 from Cash
	_, err = client.CreateJournalEntry(ctx, date, "Entry 3", []JournalLineInput{
		{AccountID: expenseID, Direction: "DEBIT", Amount: "300.00", Currency: "USD"},
		{AccountID: cashID, Direction: "CREDIT", Amount: "300.00", Currency: "USD"},
	})
	require.NoError(t, err)

	// Get trial balance
	tb, err := client.GetTrialBalance(ctx, date)
	require.NoError(t, err)
	require.Len(t, tb, 4)

	// Find Cash account
	var cashItem *TrialBalanceItem
	var bankItem *TrialBalanceItem
	var revenueItem *TrialBalanceItem
	var expenseItem *TrialBalanceItem

	for _, item := range tb {
		switch item.AccountCode {
		case "1001":
			cashItem = item
		case "1002":
			bankItem = item
		case "4001":
			revenueItem = item
		case "5001":
			expenseItem = item
		}
	}

	require.NotNil(t, cashItem)
	require.NotNil(t, bankItem)
	require.NotNil(t, revenueItem)
	require.NotNil(t, expenseItem)

	// Cash: $1000 debit - $300 credit = $700 net debit
	assert.Equal(t, "1000", cashItem.DrBalance)
	assert.Equal(t, "300", cashItem.CrBalance)
	assert.Equal(t, "700", cashItem.NetBalance)

	// Bank: $500 debit
	assert.Equal(t, "500", bankItem.DrBalance)
	assert.Equal(t, "0", bankItem.CrBalance)
	assert.Equal(t, "500", bankItem.NetBalance)

	// Revenue: $1500 credit
	assert.Equal(t, "0", revenueItem.DrBalance)
	assert.Equal(t, "1500", revenueItem.CrBalance)
	assert.Equal(t, "-1500", revenueItem.NetBalance)

	// Expenses: $300 debit
	assert.Equal(t, "300", expenseItem.DrBalance)
	assert.Equal(t, "0", expenseItem.CrBalance)
	assert.Equal(t, "300", expenseItem.NetBalance)
}

func TestTrialBalance_TotalsBalance(t *testing.T) {
	client, cleanup := setupTestTenant(t)
	defer cleanup()

	ctx := context.Background()

	// Create accounts
	cashID, err := client.CreateAccount(ctx, "1001", "Cash", "ASSET", "USD")
	require.NoError(t, err)
	revenueID, err := client.CreateAccount(ctx, "4001", "Revenue", "INCOME", "USD")
	require.NoError(t, err)

	// Create multiple entries
	date := time.Now().Format("2006-01-02")
	for i := 0; i < 10; i++ {
		_, err = client.CreateJournalEntry(ctx, date, "Entry "+string(rune('A'+i)), []JournalLineInput{
			{AccountID: cashID, Direction: "DEBIT", Amount: "100.00", Currency: "USD"},
			{AccountID: revenueID, Direction: "CREDIT", Amount: "100.00", Currency: "USD"},
		})
		require.NoError(t, err)
	}

	// Get trial balance
	tb, err := client.GetTrialBalance(ctx, date)
	require.NoError(t, err)

	// Calculate totals
	var totalDr, totalCr float64
	for _, item := range tb {
		totalDr += parseDecimal(item.DrBalance)
		totalCr += parseDecimal(item.CrBalance)
	}

	// Debits should equal credits
	assert.InDelta(t, totalDr, totalCr, 0.01)
}

func TestTrialBalance_DateFilter(t *testing.T) {
	client, cleanup := setupTestTenant(t)
	defer cleanup()

	ctx := context.Background()

	// Create accounts
	cashID, err := client.CreateAccount(ctx, "1001", "Cash", "ASSET", "USD")
	require.NoError(t, err)
	revenueID, err := client.CreateAccount(ctx, "4001", "Revenue", "INCOME", "USD")
	require.NoError(t, err)

	// Create entry on a specific date
	date := "2024-01-15"
	_, err = client.CreateJournalEntry(ctx, date, "Entry on 2024-01-15", []JournalLineInput{
		{AccountID: cashID, Direction: "DEBIT", Amount: "500.00", Currency: "USD"},
		{AccountID: revenueID, Direction: "CREDIT", Amount: "500.00", Currency: "USD"},
	})
	require.NoError(t, err)

	// Get trial balance before the entry date
	tbBefore, err := client.GetTrialBalance(ctx, "2024-01-01")
	require.NoError(t, err)
	assert.Empty(t, tbBefore)

	// Get trial balance after the entry date
	tbAfter, err := client.GetTrialBalance(ctx, "2024-01-31")
	require.NoError(t, err)
	assert.NotEmpty(t, tbAfter)
}

// Helper function to parse decimal strings to float64
func parseDecimal(s string) float64 {
	var result float64
	_, _ = fmt.Sscanf(s, "%f", &result)
	return result
}
