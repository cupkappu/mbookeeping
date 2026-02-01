//go:build e2e

package e2e

import (
	"context"
	"testing"
	"time"

	"identity_service/api/proto/identity"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func setupTestClient(t *testing.T) (identity.IdentityServiceClient, func()) {
	conn, err := grpc.Dial(
		"localhost:50052",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	require.NoError(t, err)

	client := identity.NewIdentityServiceClient(conn)

	cleanup := func() {
		conn.Close()
	}

	return client, cleanup
}

func TestGRPC_Register(t *testing.T) {
	client, cleanup := setupTestClient(t)
	defer cleanup()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	email := uniqueEmail("grpc-test")

	resp, err := client.Register(ctx, &identity.RegisterRequest{
		Email:      email,
		Password:   "testpassword123",
		TenantName: "GRPC Test Tenant",
	})

	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.NotEmpty(t, resp.User.Id)
	assert.Equal(t, email, resp.User.Email)
	assert.Equal(t, "ACTIVE", resp.User.Status)
	assert.NotEmpty(t, resp.Token)
}

func TestGRPC_Login(t *testing.T) {
	client, cleanup := setupTestClient(t)
	defer cleanup()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	email := uniqueEmail("grpc-login")

	// First register a user
	registerResp, err := client.Register(ctx, &identity.RegisterRequest{
		Email:    email,
		Password: "testpassword123",
	})
	require.NoError(t, err)

	// Then login
	loginResp, err := client.Login(ctx, &identity.LoginRequest{
		Email:    email,
		Password: "testpassword123",
	})

	require.NoError(t, err)
	assert.Equal(t, registerResp.User.Id, loginResp.User.Id)
	assert.NotEmpty(t, loginResp.Token)
}

func TestGRPC_Login_InvalidCredentials(t *testing.T) {
	client, cleanup := setupTestClient(t)
	defer cleanup()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := client.Login(ctx, &identity.LoginRequest{
		Email:    "nonexistent@example.com",
		Password: "wrongpassword",
	})

	assert.Error(t, err)
}

func TestGRPC_ValidateToken(t *testing.T) {
	client, cleanup := setupTestClient(t)
	defer cleanup()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	email := uniqueEmail("grpc-validate")

	// Register and get token
	registerResp, err := client.Register(ctx, &identity.RegisterRequest{
		Email:    email,
		Password: "testpassword123",
	})
	require.NoError(t, err)

	// Validate the token
	validateResp, err := client.ValidateToken(ctx, &identity.ValidateTokenRequest{
		Token: registerResp.Token,
	})

	require.NoError(t, err)
	assert.True(t, validateResp.Valid)
	assert.NotNil(t, validateResp.User)
	assert.Equal(t, registerResp.User.Id, validateResp.User.Id)
}

func TestGRPC_GetUserByID(t *testing.T) {
	client, cleanup := setupTestClient(t)
	defer cleanup()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	email := uniqueEmail("grpc-getuser")

	// Register a user
	registerResp, err := client.Register(ctx, &identity.RegisterRequest{
		Email:    email,
		Password: "testpassword123",
	})
	require.NoError(t, err)

	// Get user by ID
	getResp, err := client.GetUserByID(ctx, &identity.GetUserByIDRequest{
		UserId: registerResp.User.Id,
	})

	require.NoError(t, err)
	assert.True(t, getResp.Found)
	assert.Equal(t, registerResp.User.Id, getResp.User.Id)
}

func TestGRPC_GetUserByEmail(t *testing.T) {
	client, cleanup := setupTestClient(t)
	defer cleanup()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	email := uniqueEmail("grpc-getbyemail")

	// Register a user
	registerResp, err := client.Register(ctx, &identity.RegisterRequest{
		Email:    email,
		Password: "testpassword123",
	})
	require.NoError(t, err)

	// Get user by email
	getResp, err := client.GetUserByEmail(ctx, &identity.GetUserByEmailRequest{
		Email: registerResp.User.Email,
	})

	require.NoError(t, err)
	assert.True(t, getResp.Found)
	assert.Equal(t, registerResp.User.Id, getResp.User.Id)
}

func TestGRPC_GetUserByEmail_NotFound(t *testing.T) {
	client, cleanup := setupTestClient(t)
	defer cleanup()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	getResp, err := client.GetUserByEmail(ctx, &identity.GetUserByEmailRequest{
		Email: "nonexistent@example.com",
	})

	require.NoError(t, err)
	assert.False(t, getResp.Found)
}
