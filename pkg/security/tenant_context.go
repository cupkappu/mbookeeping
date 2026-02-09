package security

import (
	"context"
	"fmt"
)

// contextKey is a type for context keys to avoid collisions
type contextKey string

const (
	// TenantIDKey is the context key for tenant ID
	TenantIDKey contextKey = "tenant_id"
	// UserIDKey is the context key for user ID
	UserIDKey contextKey = "user_id"
	// ClaimsKey is the context key for JWT claims
	ClaimsKey contextKey = "claims"
	// RequestIDKey is the context key for request ID
	RequestIDKey contextKey = "request_id"
)

// GetTenantID retrieves tenant ID from context
func GetTenantID(ctx context.Context) (string, error) {
	val := ctx.Value(TenantIDKey)
	if val == nil {
		return "", fmt.Errorf("tenant_id not found in context")
	}

	tenantID, ok := val.(string)
	if !ok {
		return "", fmt.Errorf("tenant_id has invalid type: %T", val)
	}

	return tenantID, nil
}

// GetUserID retrieves user ID from context
func GetUserID(ctx context.Context) (string, error) {
	val := ctx.Value(UserIDKey)
	if val == nil {
		return "", fmt.Errorf("user_id not found in context")
	}

	userID, ok := val.(string)
	if !ok {
		return "", fmt.Errorf("user_id has invalid type: %T", val)
	}

	return userID, nil
}

// GetClaims retrieves JWT claims from context
func GetClaims(ctx context.Context) (*Claims, error) {
	val := ctx.Value(ClaimsKey)
	if val == nil {
		return nil, fmt.Errorf("claims not found in context")
	}

	claims, ok := val.(*Claims)
	if !ok {
		return nil, fmt.Errorf("claims has invalid type: %T", val)
	}

	return claims, nil
}

// WithTenantID adds tenant ID to context
func WithTenantID(ctx context.Context, tenantID string) context.Context {
	return context.WithValue(ctx, TenantIDKey, tenantID)
}

// WithUserID adds user ID to context
func WithUserID(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, UserIDKey, userID)
}

// WithClaims adds JWT claims to context
func WithClaims(ctx context.Context, claims *Claims) context.Context {
	return context.WithValue(ctx, ClaimsKey, claims)
}
