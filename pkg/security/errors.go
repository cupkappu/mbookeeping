package security

import "errors"

// Configuration errors
var (
	ErrMissingJWTSecret = errors.New("JWT_SECRET environment variable is required")
	ErrWeakJWTSecret    = errors.New("JWT_SECRET must be at least 32 characters")
	ErrDefaultJWTSecret = errors.New("JWT_SECRET cannot use default/placeholder value")
)

// Token errors
var (
	ErrInvalidToken = errors.New("invalid token")
	ErrExpiredToken = errors.New("token has expired")
	ErrRevokedToken = errors.New("token has been revoked")
	ErrMissingToken = errors.New("token is missing")
)

// Rate limit errors
var (
	ErrRateLimitExceeded = errors.New("rate limit exceeded")
)

// Context errors
var (
	ErrMissingTenantID = errors.New("tenant_id not found in context")
	ErrMissingUserID   = errors.New("user_id not found in context")
	ErrInvalidContext  = errors.New("invalid context value type")
)
