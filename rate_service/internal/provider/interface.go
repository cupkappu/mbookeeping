package provider

import (
	"context"
	"time"
)

// Provider defines the interface for rate data sources.
type Provider interface {
	// Name returns the provider identifier.
	Name() string

	// TTL returns the cache TTL for rates from this provider.
	TTL() time.Duration

	// GetRate retrieves the exchange rate for a base/quote pair.
	GetRate(ctx context.Context, base, quote string) (*Rate, error)

	// SupportedPairs returns all supported asset pairs.
	SupportedPairs() [][2]string

	// Type returns the provider type.
	Type() string
}

// RateSource combines multiple providers and returns the best rate.
type RateSource interface {
	GetBestRate(ctx context.Context, base, quote string) (*Rate, error)
	GetAllRates(ctx context.Context, base, quote string) ([]*Rate, error)
}
