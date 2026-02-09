package security

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisTokenStore implements TokenStore using Redis
type RedisTokenStore struct {
	client    *redis.Client
	keyPrefix string
}

// NewRedisTokenStore creates a new Redis-based token store
func NewRedisTokenStore(client *redis.Client, keyPrefix string) *RedisTokenStore {
	if keyPrefix == "" {
		keyPrefix = "token:revoked"
	}
	return &RedisTokenStore{
		client:    client,
		keyPrefix: keyPrefix,
	}
}

// Revoke marks a token as revoked with TTL
func (s *RedisTokenStore) Revoke(ctx context.Context, jti string, expiry time.Duration) error {
	key := fmt.Sprintf("%s:%s", s.keyPrefix, jti)
	return s.client.Set(ctx, key, "1", expiry).Err()
}

// IsRevoked checks if a token has been revoked
func (s *RedisTokenStore) IsRevoked(ctx context.Context, jti string) (bool, error) {
	key := fmt.Sprintf("%s:%s", s.keyPrefix, jti)
	exists, err := s.client.Exists(ctx, key).Result()
	if err != nil {
		return false, fmt.Errorf("failed to check token revocation: %w", err)
	}
	return exists > 0, nil
}

// Close closes the Redis connection
func (s *RedisTokenStore) Close() error {
	return s.client.Close()
}
