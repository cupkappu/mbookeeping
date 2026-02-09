// Package security provides shared security utilities for all microservices
package security

import (
	"context"
	"time"
)

// TokenStore defines the interface for token revocation storage
type TokenStore interface {
	// Revoke marks a token as revoked until its natural expiry
	Revoke(ctx context.Context, jti string, expiry time.Duration) error

	// IsRevoked checks if a token has been revoked
	IsRevoked(ctx context.Context, jti string) (bool, error)

	// Close cleans up resources
	Close() error
}
