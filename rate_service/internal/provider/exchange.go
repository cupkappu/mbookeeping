package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

// ExchangeProvider fetches rates from external exchange APIs.
type ExchangeProvider struct {
	name      string
	ttl       time.Duration
	baseURL   string
	pairs     [][2]string
	client    *http.Client
	rateCache map[string]timedRateCacheEntry
	mu        sync.RWMutex
}

// NewExchangeProvider creates a new ExchangeProvider.
func NewExchangeProvider(name, baseURL string, ttl time.Duration, pairs [][2]string) *ExchangeProvider {
	return &ExchangeProvider{
		name:      name,
		ttl:       ttl,
		baseURL:   baseURL,
		pairs:     pairs,
		client:    &http.Client{Timeout: 10 * time.Second},
		rateCache: make(map[string]timedRateCacheEntry),
	}
}

// NewExchangeProviderFromConfig creates an ExchangeProvider from config.
func NewExchangeProviderFromConfig(name string, config map[string]interface{}) (*ExchangeProvider, error) {
	ttl := 30 * time.Second
	if t, ok := config["ttl"].(int); ok {
		ttl = time.Duration(t) * time.Second
	}

	baseURL := ""
	if url, ok := config["base_url"].(string); ok {
		baseURL = url
	}

	pairs := make([][2]string, 0)
	if pairsCfg, ok := config["pairs"].([]interface{}); ok {
		for _, p := range pairsCfg {
			if pair, ok := p.([]interface{}); ok && len(pair) == 2 {
				pairs = append(pairs, [2]string{
					pair[0].(string),
					pair[1].(string),
				})
			}
		}
	}

	return NewExchangeProvider(name, baseURL, ttl, pairs), nil
}

func (p *ExchangeProvider) Name() string       { return p.name }
func (p *ExchangeProvider) Type() string       { return "exchange" }
func (p *ExchangeProvider) TTL() time.Duration { return p.ttl }

func (p *ExchangeProvider) SupportedPairs() [][2]string {
	return p.pairs
}

// GetRate fetches the rate from the exchange API.
func (p *ExchangeProvider) GetRate(ctx context.Context, base, quote string) (*Rate, error) {
	base = strings.ToUpper(base)
	quote = strings.ToUpper(quote)
	cacheKey := base + "_" + quote

	// For mock purposes, return simulated rates
	p.mu.RLock()
	if cached, ok := p.rateCache[cacheKey]; ok {
		if time.Now().Before(cached.ExpiresAt) {
			p.mu.RUnlock()
			return &Rate{
				Base:      base,
				Quote:     quote,
				Value:     cached.Value,
				Source:    p.name,
				UpdatedAt: time.Now(),
			}, nil
		}
		p.mu.RUnlock()
		p.mu.Lock()
		delete(p.rateCache, cacheKey)
		p.mu.Unlock()
	} else {
		p.mu.RUnlock()
	}

	// Simulate API call with mock data
	value := p.simulateRate(base, quote)

	p.mu.Lock()
	p.rateCache[cacheKey] = timedRateCacheEntry{
		Value:     value,
		ExpiresAt: time.Now().Add(p.ttl),
	}
	p.mu.Unlock()

	return &Rate{
		Base:      base,
		Quote:     quote,
		Value:     value,
		Source:    p.name,
		UpdatedAt: time.Now(),
	}, nil
}

// simulateRate generates simulated rates for testing.
func (p *ExchangeProvider) simulateRate(base, quote string) float64 {
	// Mock implementation - in real usage, this would call an API
	simulatedRates := map[string]float64{
		"BTC_USDT": 45000.0,
		"ETH_USDT": 2500.0,
		"SOL_USDT": 100.0,
		"BTC_ETH":  18.0,
	}
	if rate, ok := simulatedRates[base+"_"+quote]; ok {
		return rate
	}
	return 1.0
}

// FetchFromAPI fetches rates from the actual API endpoint.
func (p *ExchangeProvider) FetchFromAPI(ctx context.Context) error {
	if p.baseURL == "" {
		return nil // No API configured
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.baseURL, nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}

	// Parse response - assume JSON format
	var data map[string]interface{}
	if err := json.Unmarshal(body, &data); err != nil {
		return fmt.Errorf("parse response: %w", err)
	}

	// Update cache
	p.mu.Lock()
	defer p.mu.Unlock()
	for k, v := range data {
		if rate, ok := v.(float64); ok {
			p.rateCache[strings.ToUpper(k)] = timedRateCacheEntry{
				Value:     rate,
				ExpiresAt: time.Now().Add(p.ttl),
			}
		}
	}

	return nil
}

// ExchangeRateResponse represents API response format.
type ExchangeRateResponse struct {
	Base      string             `json:"base"`
	Rates     map[string]float64 `json:"rates"`
	UpdatedAt time.Time          `json:"updated_at"`
}

// ParseSymbol converts trading pair symbol to base/quote.
func ParseSymbol(symbol string) (base, quote string, ok bool) {
	parts := strings.SplitN(symbol, "/", 2)
	if len(parts) != 2 {
		return "", "", false
	}
	return parts[0], parts[1], true
}
