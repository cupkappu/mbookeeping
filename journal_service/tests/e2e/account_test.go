//go:build e2e
// +build e2e

package e2e

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAccount_Create(t *testing.T) {
	client, cleanup := setupTestTenant(t)
	defer cleanup()

	ctx := context.Background()

	// Create an asset account
	accountID, err := client.CreateAccount(ctx, "1001", "Cash", "ASSET", "USD")
	require.NoError(t, err)
	assert.NotEmpty(t, accountID)

	// Verify account can be retrieved
	account, err := client.GetAccount(ctx, accountID)
	require.NoError(t, err)
	assert.Equal(t, "1001", account.Code)
	assert.Equal(t, "Cash", account.Name)
	assert.Equal(t, "ASSET", account.Type)
	assert.Equal(t, "USD", account.Currency)
	assert.Equal(t, "0", account.Balance)
	assert.Equal(t, "ACTIVE", account.Status)
}

func TestAccount_CreateMultipleTypes(t *testing.T) {
	client, cleanup := setupTestTenant(t)
	defer cleanup()

	ctx := context.Background()

	accountTypes := []struct {
		code     string
		name     string
		typ      string
		currency string
	}{
		{"1001", "Cash", "ASSET", "USD"},
		{"2001", "Accounts Payable", "LIABILITY", "USD"},
		{"3001", "Common Stock", "EQUITY", "USD"},
		{"4001", "Revenue", "INCOME", "USD"},
		{"5001", "Expenses", "EXPENSE", "USD"},
	}

	for _, at := range accountTypes {
		t.Run(at.typ, func(t *testing.T) {
			accountID, err := client.CreateAccount(ctx, at.code, at.name, at.typ, at.currency)
			require.NoError(t, err, "Failed to create %s account", at.typ)
			assert.NotEmpty(t, accountID)
		})
	}
}

func TestAccount_CreateDuplicateCode(t *testing.T) {
	// TODO: Implement duplicate account code check in the journal service
	// This test verifies that creating an account with a duplicate code fails.
	// Currently, the duplicate code validation is not implemented in the service layer.
	// Once implemented, this test should pass without skipping.
	//
	// Implementation required:
	// - Add uniqueness constraint on account.code column
	// - Add validation in CreateAccount service method
	// - Return appropriate error when duplicate code is detected
	t.Skip("Duplicate code check not yet implemented")
	client, cleanup := setupTestTenant(t)
	defer cleanup()

	ctx := context.Background()

	// Create first account
	_, err := client.CreateAccount(ctx, "1001", "Cash", "ASSET", "USD")
	require.NoError(t, err)

	// Try to create duplicate - should fail
	_, err = client.CreateAccount(ctx, "1001", "Cash Duplicate", "ASSET", "USD")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "already exists")
}

func TestAccount_ValidationEmptyCode(t *testing.T) {
	client, cleanup := setupTestTenant(t)
	defer cleanup()

	ctx := context.Background()

	// Try to create account with empty code
	_, err := client.CreateAccount(ctx, "", "Cash", "ASSET", "USD")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "code")
}

func TestAccount_ValidationEmptyName(t *testing.T) {
	client, cleanup := setupTestTenant(t)
	defer cleanup()

	ctx := context.Background()

	// Try to create account with empty name
	_, err := client.CreateAccount(ctx, "1001", "", "ASSET", "USD")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "name")
}

func TestAccount_ValidationInvalidType(t *testing.T) {
	client, cleanup := setupTestTenant(t)
	defer cleanup()

	ctx := context.Background()

	// Try to create account with invalid type
	_, err := client.CreateAccount(ctx, "1001", "Cash", "INVALID_TYPE", "USD")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "type")
}

func TestAccount_List(t *testing.T) {
	client, cleanup := setupTestTenant(t)
	defer cleanup()

	ctx := context.Background()

	// Create multiple accounts
	_, err := client.CreateAccount(ctx, "1001", "Cash", "ASSET", "USD")
	require.NoError(t, err)
	_, err = client.CreateAccount(ctx, "1002", "Bank", "ASSET", "USD")
	require.NoError(t, err)
	_, err = client.CreateAccount(ctx, "4001", "Revenue", "INCOME", "USD")
	require.NoError(t, err)

	// List all accounts
	accounts, err := client.ListAccounts(ctx)
	require.NoError(t, err)
	assert.Len(t, accounts, 3)
}

func TestAccount_GetNotFound(t *testing.T) {
	client, cleanup := setupTestTenant(t)
	defer cleanup()

	ctx := context.Background()

	// Try to get non-existent account
	account, err := client.GetAccount(ctx, "non-existent-id")
	assert.Error(t, err)
	assert.Nil(t, account)
}

func TestAccount_UpdateName(t *testing.T) {
	client, cleanup := setupTestTenant(t)
	defer cleanup()

	ctx := context.Background()

	// Create account
	accountID, err := client.CreateAccount(ctx, "1001", "Cash", "ASSET", "USD")
	require.NoError(t, err)

	// Update name
	newName := "Cash (Main)"
	account, err := client.UpdateAccount(ctx, accountID, &newName, nil)
	require.NoError(t, err)
	assert.Equal(t, newName, account.Name)
}

func TestAccount_UpdateStatus(t *testing.T) {
	client, cleanup := setupTestTenant(t)
	defer cleanup()

	ctx := context.Background()

	// Create account
	accountID, err := client.CreateAccount(ctx, "1001", "Cash", "ASSET", "USD")
	require.NoError(t, err)

	// Update status to INACTIVE
	status := "INACTIVE"
	account, err := client.UpdateAccount(ctx, accountID, nil, &status)
	require.NoError(t, err)
	assert.Equal(t, status, account.Status)

	// Update status to CLOSED
	status = "CLOSED"
	account, err = client.UpdateAccount(ctx, accountID, nil, &status)
	require.NoError(t, err)
	assert.Equal(t, status, account.Status)
}

func TestAccount_UpdateNotFound(t *testing.T) {
	client, cleanup := setupTestTenant(t)
	defer cleanup()

	ctx := context.Background()

	// Try to update non-existent account
	newName := "New Name"
	_, err := client.UpdateAccount(ctx, "non-existent-id", &newName, nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}
