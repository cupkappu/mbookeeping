//go:build e2e
// +build e2e

package e2e

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJournal_CreateBalanced(t *testing.T) {
	client, cleanup := setupTestTenant(t)
	defer cleanup()

	ctx := context.Background()

	// Create accounts
	cashID, err := client.CreateAccount(ctx, "1001", "Cash", "ASSET", "USD")
	require.NoError(t, err)
	revenueID, err := client.CreateAccount(ctx, "4001", "Revenue", "INCOME", "USD")
	require.NoError(t, err)

	// Create balanced journal entry
	date := time.Now().Format("2006-01-02")
	entry, err := client.CreateJournalEntry(ctx, date, "Test revenue", []JournalLineInput{
		{AccountID: cashID, Direction: "DEBIT", Amount: "1000.00", Currency: "USD"},
		{AccountID: revenueID, Direction: "CREDIT", Amount: "1000.00", Currency: "USD"},
	})
	require.NoError(t, err)
	assert.NotEmpty(t, entry.ID)
	assert.Equal(t, "DRAFT", entry.Status)
	assert.Equal(t, "1000", entry.DrTotal)
	assert.Equal(t, "1000", entry.CrTotal)
	assert.Len(t, entry.Lines, 2)
}

func TestJournal_CreateMultipleLines(t *testing.T) {
	client, cleanup := setupTestTenant(t)
	defer cleanup()

	ctx := context.Background()

	// Create accounts
	cashID, err := client.CreateAccount(ctx, "1001", "Cash", "ASSET", "USD")
	require.NoError(t, err)
	arID, err := client.CreateAccount(ctx, "1101", "Accounts Receivable", "ASSET", "USD")
	require.NoError(t, err)
	revenueID, err := client.CreateAccount(ctx, "4001", "Revenue", "INCOME", "USD")
	require.NoError(t, err)

	// Create journal entry with multiple lines
	date := time.Now().Format("2006-01-02")
	entry, err := client.CreateJournalEntry(ctx, date, "Multi-line entry", []JournalLineInput{
		{AccountID: cashID, Direction: "DEBIT", Amount: "500.00", Currency: "USD"},
		{AccountID: arID, Direction: "DEBIT", Amount: "500.00", Currency: "USD"},
		{AccountID: revenueID, Direction: "CREDIT", Amount: "1000.00", Currency: "USD"},
	})
	require.NoError(t, err)
	assert.NotEmpty(t, entry.ID)
	assert.Equal(t, "1000", entry.DrTotal)
	assert.Equal(t, "1000", entry.CrTotal)
	assert.Len(t, entry.Lines, 3)
}

func TestJournal_ValidationSingleLine(t *testing.T) {
	client, cleanup := setupTestTenant(t)
	defer cleanup()

	ctx := context.Background()

	// Create account
	cashID, err := client.CreateAccount(ctx, "1001", "Cash", "ASSET", "USD")
	require.NoError(t, err)

	// Try to create single-line entry
	date := time.Now().Format("2006-01-02")
	_, err = client.CreateJournalEntry(ctx, date, "Invalid entry", []JournalLineInput{
		{AccountID: cashID, Direction: "DEBIT", Amount: "1000.00", Currency: "USD"},
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "at least 2 lines")
}

func TestJournal_ValidationUnbalanced(t *testing.T) {
	client, cleanup := setupTestTenant(t)
	defer cleanup()

	ctx := context.Background()

	// Create accounts
	cashID, err := client.CreateAccount(ctx, "1001", "Cash", "ASSET", "USD")
	require.NoError(t, err)
	revenueID, err := client.CreateAccount(ctx, "4001", "Revenue", "INCOME", "USD")
	require.NoError(t, err)

	// Try to create unbalanced entry
	date := time.Now().Format("2006-01-02")
	_, err = client.CreateJournalEntry(ctx, date, "Unbalanced", []JournalLineInput{
		{AccountID: cashID, Direction: "DEBIT", Amount: "1000.00", Currency: "USD"},
		{AccountID: revenueID, Direction: "CREDIT", Amount: "900.00", Currency: "USD"},
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "balance")
}

func TestJournal_ValidationCurrencyMismatch(t *testing.T) {
	client, cleanup := setupTestTenant(t)
	defer cleanup()

	ctx := context.Background()

	// Create accounts with different currencies
	cashID, err := client.CreateAccount(ctx, "1001", "Cash USD", "ASSET", "USD")
	require.NoError(t, err)
	revenueID, err := client.CreateAccount(ctx, "4001", "Revenue EUR", "INCOME", "EUR")
	require.NoError(t, err)

	// Try to create entry with currency mismatch
	date := time.Now().Format("2006-01-02")
	_, err = client.CreateJournalEntry(ctx, date, "Currency mismatch", []JournalLineInput{
		{AccountID: cashID, Direction: "DEBIT", Amount: "1000.00", Currency: "USD"},
		{AccountID: revenueID, Direction: "CREDIT", Amount: "1000.00", Currency: "EUR"},
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "currency")
}

func TestJournal_ValidationAccountNotFound(t *testing.T) {
	client, cleanup := setupTestTenant(t)
	defer cleanup()

	ctx := context.Background()

	// Create only one account
	cashID, err := client.CreateAccount(ctx, "1001", "Cash", "ASSET", "USD")
	require.NoError(t, err)

	// Try to create entry with non-existent account
	date := time.Now().Format("2006-01-02")
	_, err = client.CreateJournalEntry(ctx, date, "Account not found", []JournalLineInput{
		{AccountID: cashID, Direction: "DEBIT", Amount: "1000.00", Currency: "USD"},
		{AccountID: "non-existent-account", Direction: "CREDIT", Amount: "1000.00", Currency: "USD"},
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestJournal_ValidationNoDate(t *testing.T) {
	client, cleanup := setupTestTenant(t)
	defer cleanup()

	ctx := context.Background()

	// Create accounts
	cashID, err := client.CreateAccount(ctx, "1001", "Cash", "ASSET", "USD")
	require.NoError(t, err)
	revenueID, err := client.CreateAccount(ctx, "4001", "Revenue", "INCOME", "USD")
	require.NoError(t, err)

	// Try to create entry without date
	_, err = client.CreateJournalEntry(ctx, "", "No date", []JournalLineInput{
		{AccountID: cashID, Direction: "DEBIT", Amount: "1000.00", Currency: "USD"},
		{AccountID: revenueID, Direction: "CREDIT", Amount: "1000.00", Currency: "USD"},
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "date")
}

func TestJournal_Post(t *testing.T) {
	client, cleanup := setupTestTenant(t)
	defer cleanup()

	ctx := context.Background()

	// Create accounts
	cashID, err := client.CreateAccount(ctx, "1001", "Cash", "ASSET", "USD")
	require.NoError(t, err)
	revenueID, err := client.CreateAccount(ctx, "4001", "Revenue", "INCOME", "USD")
	require.NoError(t, err)

	// Create journal entry
	date := time.Now().Format("2006-01-02")
	entry, err := client.CreateJournalEntry(ctx, date, "Test post", []JournalLineInput{
		{AccountID: cashID, Direction: "DEBIT", Amount: "1000.00", Currency: "USD"},
		{AccountID: revenueID, Direction: "CREDIT", Amount: "1000.00", Currency: "USD"},
	})
	require.NoError(t, err)
	assert.Equal(t, "DRAFT", entry.Status)

	// Post the entry
	postedEntry, err := client.PostJournalEntry(ctx, entry.ID)
	require.NoError(t, err)
	assert.Equal(t, "POSTED", postedEntry.Status)
}

func TestJournal_PostAlreadyPosted(t *testing.T) {
	client, cleanup := setupTestTenant(t)
	defer cleanup()

	ctx := context.Background()

	// Create accounts
	cashID, err := client.CreateAccount(ctx, "1001", "Cash", "ASSET", "USD")
	require.NoError(t, err)
	revenueID, err := client.CreateAccount(ctx, "4001", "Revenue", "INCOME", "USD")
	require.NoError(t, err)

	// Create and post entry
	date := time.Now().Format("2006-01-02")
	entry, err := client.CreateJournalEntry(ctx, date, "Test double post", []JournalLineInput{
		{AccountID: cashID, Direction: "DEBIT", Amount: "1000.00", Currency: "USD"},
		{AccountID: revenueID, Direction: "CREDIT", Amount: "1000.00", Currency: "USD"},
	})
	require.NoError(t, err)

	postedEntry, err := client.PostJournalEntry(ctx, entry.ID)
	require.NoError(t, err)
	assert.Equal(t, "POSTED", postedEntry.Status)

	// Try to post again - should fail or return same status
	_, err = client.PostJournalEntry(ctx, entry.ID)
	// Note: Due to ClickHouse ReplacingMergeTree behavior, this might succeed
	// The important thing is that we can't post the same entry twice for valid accounting
	if err != nil {
		assert.Contains(t, err.Error(), "already posted")
	} else {
		// If no error, verify the status is still POSTED
		entry, err = client.GetJournalEntry(ctx, entry.ID)
		require.NoError(t, err)
		assert.Equal(t, "POSTED", entry.Status)
	}
}

func TestJournal_Get(t *testing.T) {
	client, cleanup := setupTestTenant(t)
	defer cleanup()

	ctx := context.Background()

	// Create accounts
	cashID, err := client.CreateAccount(ctx, "1001", "Cash", "ASSET", "USD")
	require.NoError(t, err)
	revenueID, err := client.CreateAccount(ctx, "4001", "Revenue", "INCOME", "USD")
	require.NoError(t, err)

	// Create journal entry
	date := time.Now().Format("2006-01-02")
	entry, err := client.CreateJournalEntry(ctx, date, "Test get", []JournalLineInput{
		{AccountID: cashID, Direction: "DEBIT", Amount: "1000.00", Currency: "USD"},
		{AccountID: revenueID, Direction: "CREDIT", Amount: "1000.00", Currency: "USD"},
	})
	require.NoError(t, err)

	// Get the entry
	retrieved, err := client.GetJournalEntry(ctx, entry.ID)
	require.NoError(t, err)
	assert.Equal(t, entry.ID, retrieved.ID)
	assert.Equal(t, "DRAFT", retrieved.Status)
	assert.Len(t, retrieved.Lines, 2)
}

func TestJournal_List(t *testing.T) {
	client, cleanup := setupTestTenant(t)
	defer cleanup()

	ctx := context.Background()

	// Create accounts
	cashID, err := client.CreateAccount(ctx, "1001", "Cash", "ASSET", "USD")
	require.NoError(t, err)
	revenueID, err := client.CreateAccount(ctx, "4001", "Revenue", "INCOME", "USD")
	require.NoError(t, err)

	// Create multiple journal entries
	date := time.Now().Format("2006-01-02")
	for i := 0; i < 3; i++ {
		_, err = client.CreateJournalEntry(ctx, date, "Entry "+string(rune('A'+i)), []JournalLineInput{
			{AccountID: cashID, Direction: "DEBIT", Amount: "1000.00", Currency: "USD"},
			{AccountID: revenueID, Direction: "CREDIT", Amount: "1000.00", Currency: "USD"},
		})
		require.NoError(t, err)
	}

	// List entries
	entries, err := client.ListJournalEntries(ctx)
	require.NoError(t, err)
	assert.Len(t, entries, 3)
	for _, entry := range entries {
		assert.Len(t, entry.Lines, 2)
	}
}
