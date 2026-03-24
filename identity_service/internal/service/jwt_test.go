package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJWTService_GenerateAndValidate(t *testing.T) {
	jwtService := NewJWTService("test-secret-key", 24*time.Hour)

	userID := "user-123"
	tenantID := "tenant-456"
	email := "test@example.com"

	// Generate token
	token, err := jwtService.GenerateToken(userID, tenantID, email)
	require.NoError(t, err)
	assert.NotEmpty(t, token)

	// Validate token
	claims, err := jwtService.ValidateToken(token)
	require.NoError(t, err)
	assert.Equal(t, userID, claims.UserID)
	assert.Equal(t, tenantID, claims.TenantID)
	assert.Equal(t, email, claims.Email)
	assert.Contains(t, claims.Audience, defaultAudience)
}

func TestJWTService_InvalidToken(t *testing.T) {
	jwtService := NewJWTService("test-secret-key", 24*time.Hour)

	// Test with invalid token
	_, err := jwtService.ValidateToken("invalid-token")
	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrInvalidToken)
}

func TestJWTService_WrongSecret(t *testing.T) {
	jwtService1 := NewJWTService("secret-1", 24*time.Hour)
	jwtService2 := NewJWTService("secret-2", 24*time.Hour)

	// Generate token with service1
	token, err := jwtService1.GenerateToken("user-123", "tenant-456", "test@example.com")
	require.NoError(t, err)

	// Try to validate with service2 (different secret)
	_, err = jwtService2.ValidateToken(token)
	assert.Error(t, err)
}

func TestJWTService_ExpiredToken(t *testing.T) {
	// Create a service with very short expiry
	jwtService := NewJWTService("test-secret-key", -1*time.Hour)

	token, err := jwtService.GenerateToken("user-123", "tenant-456", "test@example.com")
	require.NoError(t, err)

	// Try to validate expired token
	_, err = jwtService.ValidateToken(token)
	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrExpiredToken)
}

func TestJWTService_GetExpiryDuration(t *testing.T) {
	expiry := 24 * time.Hour
	jwtService := NewJWTService("test-secret-key", expiry)

	assert.Equal(t, expiry, jwtService.GetExpiryDuration())
}
