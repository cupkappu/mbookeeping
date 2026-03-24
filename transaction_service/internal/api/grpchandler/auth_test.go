package grpchandler

import (
	"context"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/mbookeeping/pkg/security"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/metadata"
)

func TestJWTAuthenticatorAuthenticate(t *testing.T) {
	secret := "dev-jwt-secret-for-local-development-only"
	authenticator := newJWTAuthenticator(secret)
	userID := uuid.New()
	tenantID := uuid.New()

	t.Run("accepts valid token with expected issuer and audience", func(t *testing.T) {
		token := mustGenerateToken(t, secret, userID, tenantID, time.Now().Add(time.Hour), defaultJWTAudience)
		ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs("authorization", "Bearer "+token))

		authenticatedCtx, err := authenticator.authenticate(ctx)
		require.NoError(t, err)

		gotTenantID, err := security.GetTenantID(authenticatedCtx)
		require.NoError(t, err)
		assert.Equal(t, tenantID.String(), gotTenantID)

		gotUserID, err := security.GetUserID(authenticatedCtx)
		require.NoError(t, err)
		assert.Equal(t, userID.String(), gotUserID)
	})

	t.Run("rejects expired token", func(t *testing.T) {
		token := mustGenerateToken(t, secret, userID, tenantID, time.Now().Add(-time.Hour), defaultJWTAudience)
		ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs("authorization", "Bearer "+token))

		_, err := authenticator.authenticate(ctx)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "token has expired")
	})

	t.Run("rejects missing authorization header", func(t *testing.T) {
		ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs("x-test", "1"))

		_, err := authenticator.authenticate(ctx)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "authorization token is not provided")
	})

	t.Run("rejects invalid authorization header format", func(t *testing.T) {
		ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs("authorization", "Token not-a-bearer"))

		_, err := authenticator.authenticate(ctx)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid authorization header format")
	})

	t.Run("rejects token with missing tenant claim", func(t *testing.T) {
		token := mustGenerateTokenWithClaims(t, secret, userID.String(), "", time.Now().Add(time.Hour), defaultJWTAudience)
		ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs("authorization", "Bearer "+token))

		_, err := authenticator.authenticate(ctx)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid token claims")
	})

	t.Run("rejects token with wrong audience", func(t *testing.T) {
		token := mustGenerateToken(t, secret, userID, tenantID, time.Now().Add(time.Hour), "wrong-audience")
		ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs("authorization", "Bearer "+token))

		_, err := authenticator.authenticate(ctx)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid token")
	})
}

func mustGenerateToken(t *testing.T, secret string, userID, tenantID uuid.UUID, exp time.Time, audience string) string {
	t.Helper()
	return mustGenerateTokenWithClaims(t, secret, userID.String(), tenantID.String(), exp, audience)
}

func mustGenerateTokenWithClaims(t *testing.T, secret, userID, tenantID string, exp time.Time, audience string) string {
	t.Helper()

	claims := grpcClaims{
		UserID:   userID,
		TenantID: tenantID,
		Email:    "test@example.com",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(exp),
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-time.Minute)),
			NotBefore: jwt.NewNumericDate(time.Now().Add(-time.Minute)),
			Issuer:    defaultJWTIssuer,
			Subject:   userID,
			Audience:  jwt.ClaimStrings{audience},
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(secret))
	require.NoError(t, err)
	return signed
}
