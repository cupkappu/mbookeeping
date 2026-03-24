//go:build e2e
// +build e2e

package e2e

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuth_ValidJWT(t *testing.T) {
	client, cleanup := setupTestTenant(t)
	defer cleanup()

	ctx := context.Background()

	// Create an account with valid JWT - should succeed
	accountID, err := client.CreateAccount(ctx, "1001", "Cash", "ASSET", "USD")
	require.NoError(t, err)
	assert.NotEmpty(t, accountID)
}

func TestAuth_InvalidJWT(t *testing.T) {
	// Create client with invalid JWT secret
	tenantID := "test-tenant-invalid-jwt"
	invalidClient := NewClient(testBaseURL).WithJWT(tenantID, "wrong-secret")

	ctx := context.Background()

	// Try to create an account - should fail with auth error
	_, err := invalidClient.CreateAccount(ctx, "1001", "Cash", "ASSET", "USD")
	assert.Error(t, err)
	// Just verify an error is returned (JWT validation failed)
}

func TestAuth_APIKeyRejected(t *testing.T) {
	tenantID := "test-tenant-api-key"
	client := NewClient(testBaseURL).WithAPIKey(tenantID, tenantID)

	ctx := context.Background()
	_, err := client.CreateAccount(ctx, "1001", "Cash", "ASSET", "USD")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "401")
}

func TestAuth_InvalidAPIKey(t *testing.T) {
	// Create client with non-existent API key
	invalidClient := NewClient(testBaseURL).WithAPIKey("non-existent", "non-existent-key")

	ctx := context.Background()

	// Try to create an account - should fail
	_, err := invalidClient.CreateAccount(ctx, "1001", "Cash", "ASSET", "USD")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "401")
}

func TestAuth_NoAuth(t *testing.T) {
	// Create client without authentication
	noAuthClient := NewClient(testBaseURL)

	// Clear the tenant ID so no auth headers are sent
	noAuthClient.tenantID = ""
	noAuthClient.jwtToken = ""
	noAuthClient.apiKey = ""

	ctx := context.Background()

	// Try to create an account - should fail (no tenant ID)
	_, err := noAuthClient.CreateAccount(ctx, "1001", "Cash", "ASSET", "USD")
	assert.Error(t, err)
}

func TestAuth_JWTTakesPrecedence(t *testing.T) {
	// Create client with both JWT and API key
	client, cleanup := setupTestTenant(t)
	defer cleanup()
	client.apiKey = "invalid-api-key"

	ctx := context.Background()

	// Create an account using JWT
	accountID, err := client.CreateAccount(ctx, "1001", "Cash", "ASSET", "USD")
	require.NoError(t, err)
	assert.NotEmpty(t, accountID)
}

func TestAuth_DifferentTenants(t *testing.T) {
	clientA, clientB, cleanup := createMultiTenantClients(t)
	defer cleanup()

	ctx := context.Background()

	// Create account for Tenant A
	accountAID, err := clientA.CreateAccount(ctx, "1001", "Cash A", "ASSET", "USD")
	require.NoError(t, err)

	// Create account for Tenant B
	accountBID, err := clientB.CreateAccount(ctx, "2001", "Cash B", "ASSET", "USD")
	require.NoError(t, err)

	// Tenant A should see their account but not Tenant B's
	accountsA, err := clientA.ListAccounts(ctx)
	require.NoError(t, err)
	assert.Len(t, accountsA, 1)
	assert.Equal(t, accountAID, accountsA[0].ID)

	// Tenant B should see their account but not Tenant A's
	accountsB, err := clientB.ListAccounts(ctx)
	require.NoError(t, err)
	assert.Len(t, accountsB, 1)
	assert.Equal(t, accountBID, accountsB[0].ID)
}

// TestAuth_StatusCodes verifies proper HTTP status codes
func TestAuth_StatusCodes(t *testing.T) {
	tests := []struct {
		name        string
		setupClient func() *E2EClient
		wantCode    int
	}{
		{
			name: "valid JWT returns 200",
			setupClient: func() *E2EClient {
				client, cleanup := setupTestTenant(t)
				t.Cleanup(cleanup)
				return client
			},
			wantCode: http.StatusOK,
		},
		{
			name: "invalid JWT returns 401",
			setupClient: func() *E2EClient {
				return NewClient(testBaseURL).WithJWT("test", "wrong-secret")
			},
			wantCode: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := tt.setupClient()
			ctx := context.Background()

			resp := client.GraphQL(ctx, `mutation { createAccount(input: {code: "1001", name: "Test", type: ASSET, currency: "USD"}) { id } }`, nil)

			assert.Equal(t, tt.wantCode, resp.StatusCode)
		})
	}
}
