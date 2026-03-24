package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// RedisCache provides caching functionality using Redis.
type RedisCache struct {
	client    *redis.Client
	logger    *zap.Logger
	prefix    string
	defaultTTL time.Duration
}

// Config holds Redis cache configuration.
type Config struct {
	Addr      string
	Password  string
	DB        int
	PoolSize  int
	Prefix    string
	DefaultTTL time.Duration
}

// NewRedisCache creates a new RedisCache instance.
func NewRedisCache(cfg Config, logger *zap.Logger) (*RedisCache, error) {
	client := redis.NewClient(&redis.Options{
		Addr:      cfg.Addr,
		Password:  cfg.Password,
		DB:        cfg.DB,
		PoolSize:  cfg.PoolSize,
	})

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis connection failed: %w", err)
	}

	ttl := cfg.DefaultTTL
	if ttl == 0 {
		ttl = 5 * time.Minute
	}

	return &RedisCache{
		client:    client,
		logger:    logger,
		prefix:    cfg.Prefix,
		defaultTTL: ttl,
	}, nil
}

// Close closes the Redis connection.
func (c *RedisCache) Close() error {
	return c.client.Close()
}

// key generates a prefixed cache key.
func (c *RedisCache) key(parts ...string) string {
	result := c.prefix
	for _, p := range parts {
		result += ":" + p
	}
	return result
}

// Get retrieves a value from the cache.
func (c *RedisCache) Get(ctx context.Context, key string) (string, error) {
	data, err := c.client.Get(ctx, c.key(key)).Result()
	if err != nil {
		if err == redis.Nil {
			return "", fmt.Errorf("key not found: %s", key)
		}
		return "", fmt.Errorf("redis get failed: %w", err)
	}
	return data, nil
}

// GetBytes retrieves bytes from the cache.
func (c *RedisCache) GetBytes(ctx context.Context, key string) ([]byte, error) {
	data, err := c.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	return []byte(data), nil
}

// GetJSON unmarshals JSON from the cache.
func (c *RedisCache) GetJSON(ctx context.Context, key string, v interface{}) error {
	data, err := c.GetBytes(ctx, key)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

// Set stores a value in the cache with TTL.
func (c *RedisCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	var data []byte
	var err error

	switch v := value.(type) {
	case string:
		data = []byte(v)
	case []byte:
		data = v
	default:
		data, err = json.Marshal(value)
		if err != nil {
			return fmt.Errorf("json marshal failed: %w", err)
		}
	}

	if ttl == 0 {
		ttl = c.defaultTTL
	}

	if err := c.client.Set(ctx, c.key(key), data, ttl).Err(); err != nil {
		return fmt.Errorf("redis set failed: %w", err)
	}

	return nil
}

// Delete removes a key from the cache.
func (c *RedisCache) Delete(ctx context.Context, key string) error {
	if err := c.client.Del(ctx, c.key(key)).Err(); err != nil {
		return fmt.Errorf("redis delete failed: %w", err)
	}
	return nil
}

// DeletePattern removes all keys matching a pattern.
func (c *RedisCache) DeletePattern(ctx context.Context, pattern string) error {
	iter := c.client.Scan(ctx, 0, c.key(pattern), 100).Iterator()
	var keys []string

	for iter.Next(ctx) {
		keys = append(keys, iter.Val())
	}

	if err := iter.Err(); err != nil {
		return fmt.Errorf("redis scan failed: %w", err)
	}

	if len(keys) > 0 {
		if err := c.client.Del(ctx, keys...).Err(); err != nil {
			return fmt.Errorf("redis delete failed: %w", err)
		}
	}

	return nil
}

// Exists checks if a key exists.
func (c *RedisCache) Exists(ctx context.Context, key string) (bool, error) {
	n, err := c.client.Exists(ctx, c.key(key)).Result()
	if err != nil {
		return false, fmt.Errorf("redis exists failed: %w", err)
	}
	return n > 0, nil
}

// TTL returns the remaining TTL for a key.
func (c *RedisCache) TTL(ctx context.Context, key string) (time.Duration, error) {
	ttl, err := c.client.TTL(ctx, c.key(key)).Result()
	if err != nil {
		return 0, fmt.Errorf("redis ttl failed: %w", err)
	}
	return ttl, nil
}

// Incr increments a key's value.
func (c *RedisCache) Incr(ctx context.Context, key string) (int64, error) {
	result, err := c.client.Incr(ctx, c.key(key)).Result()
	if err != nil {
		return 0, fmt.Errorf("redis incr failed: %w", err)
	}
	return result, nil
}

// RateCache provides specialized caching for exchange rates.
type RateCache struct {
	cache *RedisCache
	mu    sync.RWMutex
}

// NewRateCache creates a new RateCache.
func NewRateCache(cache *RedisCache) *RateCache {
	return &RateCache{cache: cache}
}

// RateEntry represents a cached rate entry.
type RateEntry struct {
	Value     float64   `json:"value"`
	Source    string    `json:"source"`
	CachedAt  time.Time `json:"cached_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

// GetRate retrieves a rate from the cache.
func (rc *RateCache) GetRate(ctx context.Context, base, quote string) (*RateEntry, error) {
	key := fmt.Sprintf("rate:%s:%s", base, quote)
	var entry RateEntry
	if err := rc.cache.GetJSON(ctx, key, &entry); err != nil {
		return nil, err
	}
	return &entry, nil
}

// SetRate stores a rate in the cache.
func (rc *RateCache) SetRate(ctx context.Context, base, quote string, value float64, source string, ttl time.Duration) error {
	key := fmt.Sprintf("rate:%s:%s", base, quote)
	now := time.Now()
	entry := RateEntry{
		Value:     value,
		Source:    source,
		CachedAt:  now,
		ExpiresAt: now.Add(ttl),
	}
	return rc.cache.Set(ctx, key, entry, ttl)
}

// DeleteRate removes a rate from the cache.
func (rc *RateCache) DeleteRate(ctx context.Context, base, quote string) error {
	key := fmt.Sprintf("rate:%s:%s", base, quote)
	return rc.cache.Delete(ctx, key)
}

// DeleteAllRates removes all cached rates.
func (rc *RateCache) DeleteAllRates(ctx context.Context) error {
	return rc.cache.DeletePattern(ctx, "rate:*")
}

// RefreshChannel provides a channel for rate refresh notifications.
type RefreshChannel struct {
	cache   *RedisCache
	pubsub  *redis.PubSub
	channel <-chan *redis.Message
	mu      sync.Mutex
}

// NewRefreshChannel creates a channel for rate refresh notifications.
func NewRefreshChannel(cache *RedisCache, channelName string) *RefreshChannel {
	pubsub := cache.client.Subscribe(context.Background(), channelName)
	ch := pubsub.Channel()

	return &RefreshChannel{
		cache:   cache,
		pubsub:  pubsub,
		channel: ch,
	}
}

// Channel returns the notification channel.
func (rc *RefreshChannel) Channel() <-chan *redis.Message {
	return rc.channel
}

// Close closes the subscription.
func (rc *RefreshChannel) Close() error {
	if rc.pubsub != nil {
		return rc.pubsub.Close()
	}
	return nil
}

// AsyncRefresher provides asynchronous rate refresh functionality.
type AsyncRefresher struct {
	cache     *RedisCache
	refreshCh chan RefreshRequest
	logger    *zap.Logger
	handler   func(context.Context, RefreshRequest) RefreshResult
	wg        sync.WaitGroup
	stopCh    chan struct{}
}

// RefreshRequest represents a rate refresh request.
type RefreshRequest struct {
	Base      string
	Quote     string
	Provider  string
	Callback  chan<- RefreshResult
}

// RefreshResult represents the result of a rate refresh.
type RefreshResult struct {
	Base     string
	Quote    string
	Value    float64
	Source   string
	Provider string
	Error    error
}

// NewAsyncRefresher creates a new AsyncRefresher.
func NewAsyncRefresher(
	cache *RedisCache,
	logger *zap.Logger,
	workerCount int,
	handler func(context.Context, RefreshRequest) RefreshResult,
) *AsyncRefresher {
	if workerCount <= 0 {
		workerCount = 1
	}
	refresher := &AsyncRefresher{
		cache:     cache,
		refreshCh: make(chan RefreshRequest, 100),
		logger:    logger,
		handler:   handler,
		stopCh:    make(chan struct{}),
	}

	// Start worker goroutines
	for i := 0; i < workerCount; i++ {
		refresher.wg.Add(1)
		go refresher.worker(i)
	}

	return refresher
}

// worker processes refresh requests.
func (ar *AsyncRefresher) worker(id int) {
	defer ar.wg.Done()

	for {
		select {
		case req := <-ar.refreshCh:
			ar.processRefresh(req)
		case <-ar.stopCh:
			return
		}
	}
}

// processRefresh handles a single refresh request.
func (ar *AsyncRefresher) processRefresh(req RefreshRequest) {
	ar.logger.Debug("Processing refresh request",
		zap.String("base", req.Base),
		zap.String("quote", req.Quote),
		zap.String("provider", req.Provider))

	result := RefreshResult{
		Base:     req.Base,
		Quote:    req.Quote,
		Provider: req.Provider,
	}
	if ar.handler != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		result = ar.handler(ctx, req)
		cancel()
	}

	if req.Callback != nil {
		req.Callback <- result
	}
}

// RequestRefresh requests an asynchronous rate refresh.
func (ar *AsyncRefresher) RequestRefresh(req RefreshRequest) {
	select {
	case ar.refreshCh <- req:
	default:
		ar.logger.Warn("Refresh channel full, dropping request",
			zap.String("base", req.Base),
			zap.String("quote", req.Quote))
	}
}

// Stop stops the async refresher.
func (ar *AsyncRefresher) Stop() {
	close(ar.stopCh)
	ar.wg.Wait()
}
