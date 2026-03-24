//go:build e2e
// +build e2e

package e2e

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTenant_Isolation(t *testing.T) {
	clientA, clientB, cleanup := createMultiTenantClients(t)
	defer cleanup()

	ctx := context.Background()

	// Create account for Tenant A
	accountAID, err := clientA.CreateAccount(ctx, "1001", "Cash A", "ASSET", "USD")
	require.NoError(t, err)

	// Create account for Tenant B
	accountBID, err := clientB.CreateAccount(ctx, "2001", "Cash B", "ASSET", "USD")
	require.NoError(t, err)

	// Tenant A should see only their account
	accountsA, err := clientA.ListAccounts(ctx)
	require.NoError(t, err)
	require.Len(t, accountsA, 1)
	assert.Equal(t, accountAID, accountsA[0].ID)
	assert.Equal(t, "1001", accountsA[0].Code)

	// Tenant B should see only their account
	accountsB, err := clientB.ListAccounts(ctx)
	require.NoError(t, err)
	require.Len(t, accountsB, 1)
	assert.Equal(t, accountBID, accountsB[0].ID)
	assert.Equal(t, "2001", accountsB[0].Code)
}

func TestTenant_CannotAccessOtherTenantAccount(t *testing.T) {
	clientA, clientB, cleanup := createMultiTenantClients(t)
	defer cleanup()

	ctx := context.Background()

	// Create account for Tenant A
	accountAID, err := clientA.CreateAccount(ctx, "1001", "Cash A", "ASSET", "USD")
	require.NoError(t, err)

	// Tenant B tries to get Tenant A's account
	_, err = clientB.GetAccount(ctx, accountAID)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestTenant_JournalEntryIsolation(t *testing.T) {
	clientA, clientB, cleanup := createMultiTenantClients(t)
	defer cleanup()

	ctx := context.Background()

	// Create accounts for both tenants
	cashAID, err := clientA.CreateAccount(ctx, "1001", "Cash A", "ASSET", "USD")
	require.NoError(t, err)
	revenueAID, err := clientA.CreateAccount(ctx, "4001", "Revenue A", "INCOME", "USD")
	require.NoError(t, err)

	cashBID, err := clientB.CreateAccount(ctx, "2001", "Cash B", "ASSET", "USD")
	require.NoError(t, err)
	revenueBID, err := clientB.CreateAccount(ctx, "5001", "Revenue B", "INCOME", "USD")
	require.NoError(t, err)

	// Create journal entry for Tenant A
	entryA, err := clientA.CreateJournalEntry(ctx, "2024-01-15", "Entry A", []JournalLineInput{
		{AccountID: cashAID, Direction: "DEBIT", Amount: "500.00", Currency: "USD"},
		{AccountID: revenueAID, Direction: "CREDIT", Amount: "500.00", Currency: "USD"},
	})
	require.NoError(t, err)

	// Create journal entry for Tenant B
	entryB, err := clientB.CreateJournalEntry(ctx, "2024-01-15", "Entry B", []JournalLineInput{
		{AccountID: cashBID, Direction: "DEBIT", Amount: "300.00", Currency: "USD"},
		{AccountID: revenueBID, Direction: "CREDIT", Amount: "300.00", Currency: "USD"},
	})
	require.NoError(t, err)

	// Tenant A should see only their entry
	entriesA, err := clientA.ListJournalEntries(ctx)
	require.NoError(t, err)
	require.Len(t, entriesA, 1)
	assert.Equal(t, entryA.ID, entriesA[0].ID)

	// Tenant B should see only their entry
	entriesB, err := clientB.ListJournalEntries(ctx)
	require.NoError(t, err)
	require.Len(t, entriesB, 1)
	assert.Equal(t, entryB.ID, entriesB[0].ID)

	// Tenant A cannot get Tenant B's entry
	_, err = clientA.GetJournalEntry(ctx, entryB.ID)
	assert.Error(t, err)
}

func TestTenant_JournalEntryCrossTenantAccount(t *testing.T) {
	clientA, clientB, cleanup := createMultiTenantClients(t)
	defer cleanup()

	ctx := context.Background()

	// Create account only for Tenant A
	cashAID, err := clientA.CreateAccount(ctx, "1001", "Cash A", "ASSET", "USD")
	require.NoError(t, err)
	revenueAID, err := clientA.CreateAccount(ctx, "4001", "Revenue A", "INCOME", "USD")
	require.NoError(t, err)

	// Tenant A creates a journal entry
	_, err = clientA.CreateJournalEntry(ctx, "2024-01-15", "Valid entry", []JournalLineInput{
		{AccountID: cashAID, Direction: "DEBIT", Amount: "100.00", Currency: "USD"},
		{AccountID: revenueAID, Direction: "CREDIT", Amount: "100.00", Currency: "USD"},
	})
	require.NoError(t, err)

	// Tenant B tries to create entry with Tenant A's account
	// They don't have this account, so it should fail
	_, err = clientB.CreateJournalEntry(ctx, "2024-01-15", "Invalid cross-tenant", []JournalLineInput{
		{AccountID: cashAID, Direction: "DEBIT", Amount: "100.00", Currency: "USD"},
		{AccountID: cashAID, Direction: "CREDIT", Amount: "100.00", Currency: "USD"},
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestTenant_MultipleOperations(t *testing.T) {
	clientA, clientB, cleanup := createMultiTenantClients(t)
	defer cleanup()

	ctx := context.Background()

	// Tenant A creates multiple accounts and entries
	cashAID, err := clientA.CreateAccount(ctx, "1001", "Cash A", "ASSET", "USD")
	require.NoError(t, err)
	bankAID, err := clientA.CreateAccount(ctx, "1002", "Bank A", "ASSET", "USD")
	require.NoError(t, err)
	revenueAID, err := clientA.CreateAccount(ctx, "4001", "Revenue A", "INCOME", "USD")
	require.NoError(t, err)

	// Create multiple entries for Tenant A
	for i := 0; i < 5; i++ {
		_, err = clientA.CreateJournalEntry(ctx, "2024-01-15", "Entry A-"+string(rune('A'+i)), []JournalLineInput{
			{AccountID: cashAID, Direction: "DEBIT", Amount: "100.00", Currency: "USD"},
			{AccountID: revenueAID, Direction: "CREDIT", Amount: "100.00", Currency: "USD"},
		})
		require.NoError(t, err)
	}

	// Create another entry with different account
	_, err = clientA.CreateJournalEntry(ctx, "2024-01-16", "Entry A-Bank", []JournalLineInput{
		{AccountID: bankAID, Direction: "DEBIT", Amount: "200.00", Currency: "USD"},
		{AccountID: revenueAID, Direction: "CREDIT", Amount: "200.00", Currency: "USD"},
	})
	require.NoError(t, err)

	// Verify Tenant A has correct data
	accountsA, err := clientA.ListAccounts(ctx)
	require.NoError(t, err)
	assert.Len(t, accountsA, 3)

	entriesA, err := clientA.ListJournalEntries(ctx)
	require.NoError(t, err)
	assert.Len(t, entriesA, 6)

	// Verify Tenant B has no data
	accountsB, err := clientB.ListAccounts(ctx)
	require.NoError(t, err)
	assert.Len(t, accountsB, 0)

	entriesB, err := clientB.ListJournalEntries(ctx)
	require.NoError(t, err)
	assert.Len(t, entriesB, 0)
}
