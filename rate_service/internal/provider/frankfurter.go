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

// FrankfurterProvider fetches rates from frankfurter.app API.
// API docs: https://www.frankfurter.app/docs
type FrankfurterProvider struct {
	name       string
	ttl        time.Duration
	client     *http.Client
	rateCache  map[string]timedRateCacheEntry
	currencies map[string]bool
	mu         sync.RWMutex
}

// NewFrankfurterProvider creates a new FrankfurterProvider.
func NewFrankfurterProvider(name string, ttl time.Duration) *FrankfurterProvider {
	return &FrankfurterProvider{
		name:       name,
		ttl:        ttl,
		client:     &http.Client{Timeout: 30 * time.Second},
		rateCache:  make(map[string]timedRateCacheEntry),
		currencies: nil,
	}
}

// NewFrankfurterProviderWithCurrencies creates a FrankfurterProvider with currency whitelist.
func NewFrankfurterProviderWithCurrencies(name string, ttl time.Duration, currencies []string) *FrankfurterProvider {
	currencySet := make(map[string]bool)
	for _, c := range currencies {
		currencySet[strings.ToUpper(c)] = true
	}
	return &FrankfurterProvider{
		name:       name,
		ttl:        ttl,
		client:     &http.Client{Timeout: 30 * time.Second},
		rateCache:  make(map[string]timedRateCacheEntry),
		currencies: currencySet,
	}
}

// NewFrankfurterProviderFromConfig creates a FrankfurterProvider from config.
func NewFrankfurterProviderFromConfig(name string, config map[string]interface{}) (*FrankfurterProvider, error) {
	ttl := 60 * time.Second
	if t, ok := config["ttl"].(int); ok {
		ttl = time.Duration(t) * time.Second
	}

	// Handle currencies
	var currencies []string
	if currList, ok := config["currencies"].([]interface{}); ok {
		for _, c := range currList {
			if s, ok := c.(string); ok {
				currencies = append(currencies, s)
			}
		}
	} else if currList, ok := config["currencies"].([]string); ok {
		currencies = append(currencies, currList...)
	} else if currMap, ok := config["currencies"].(map[string]interface{}); ok {
		for c := range currMap {
			currencies = append(currencies, c)
		}
	}

	if len(currencies) > 0 {
		return NewFrankfurterProviderWithCurrencies(name, ttl, currencies), nil
	}
	return NewFrankfurterProvider(name, ttl), nil
}

func (p *FrankfurterProvider) Name() string       { return p.name }
func (p *FrankfurterProvider) Type() string       { return "frankfurter" }
func (p *FrankfurterProvider) TTL() time.Duration { return p.ttl }

func (p *FrankfurterProvider) SupportedPairs() [][2]string {
	pairs := [][2]string{
		{"EUR", "USD"}, {"EUR", "GBP"}, {"EUR", "JPY"},
		{"EUR", "CHF"}, {"EUR", "CAD"}, {"EUR", "AUD"},
		{"EUR", "CNY"}, {"EUR", "HKD"}, {"EUR", "SGD"},
		{"USD", "EUR"}, {"USD", "GBP"}, {"USD", "JPY"},
		{"USD", "CNY"}, {"USD", "CHF"}, {"USD", "CAD"},
		{"GBP", "EUR"}, {"GBP", "USD"}, {"GBP", "JPY"},
	}

	p.mu.RLock()
	defer p.mu.RUnlock()

	if p.currencies == nil {
		return pairs
	}

	filtered := make([][2]string, 0, len(pairs))
	for _, pair := range pairs {
		if p.currencies[strings.ToUpper(pair[0])] && p.currencies[strings.ToUpper(pair[1])] {
			filtered = append(filtered, pair)
		}
	}

	return filtered
}

// GetRate fetches the exchange rate from frankfurter.app.
func (p *FrankfurterProvider) GetRate(ctx context.Context, base, quote string) (*Rate, error) {
	base = strings.ToUpper(base)
	quote = strings.ToUpper(quote)

	// Check currency whitelist
	p.mu.RLock()
	if p.currencies != nil {
		if !p.currencies[base] {
			p.mu.RUnlock()
			return nil, fmt.Errorf("currency %s not supported by provider %s", base, p.name)
		}
		if !p.currencies[quote] {
			p.mu.RUnlock()
			return nil, fmt.Errorf("currency %s not supported by provider %s", quote, p.name)
		}
	}

	// Check cache first
	cacheKey := base + "_" + quote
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

	// Fetch from API
	rate, err := p.fetchFromAPI(ctx, base, quote)
	if err != nil {
		return nil, err
	}

	// Update cache
	p.mu.Lock()
	p.rateCache[cacheKey] = timedRateCacheEntry{
		Value:     rate,
		ExpiresAt: time.Now().Add(p.ttl),
	}
	p.mu.Unlock()

	return &Rate{
		Base:      base,
		Quote:     quote,
		Value:     rate,
		Source:    p.name,
		UpdatedAt: time.Now(),
	}, nil
}

// fetchFromAPI calls frankfurter.app to get exchange rate.
func (p *FrankfurterProvider) fetchFromAPI(ctx context.Context, base, quote string) (float64, error) {
	// frankfurter.app only supports EUR as base
	if base == "EUR" {
		return p.fetchRate(ctx, base, quote)
	}

	// If quote is EUR, just fetch base -> EUR directly
	if quote == "EUR" {
		return p.fetchRate(ctx, base, "EUR")
	}

	// For other pairs, convert via EUR: base -> EUR -> quote
	// e.g., USD/CNY: (1/EUR->USD) * (EUR->CNY)
	rateBaseToEUR, err := p.fetchRate(ctx, base, "EUR")
	if err != nil {
		return 0, fmt.Errorf("failed to get %s/EUR: %w", base, err)
	}
	rateEURToQuote, err := p.fetchRate(ctx, "EUR", quote)
	if err != nil {
		return 0, fmt.Errorf("failed to get EUR/%s: %w", quote, err)
	}
	// base -> EUR -> quote: divide rates
	return rateEURToQuote / rateBaseToEUR, nil
}

// fetchRate makes a single API call to get rate.
func (p *FrankfurterProvider) fetchRate(ctx context.Context, base, quote string) (float64, error) {
	url := fmt.Sprintf("https://api.frankfurter.app/latest?from=%s&to=%s", base, quote)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, fmt.Errorf("create request: %w", err)
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return 0, fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, fmt.Errorf("read response: %w", err)
	}

	var data frankfurterResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return 0, fmt.Errorf("parse response: %w", err)
	}

	rate, ok := data.Rates[quote]
	if !ok {
		return 0, fmt.Errorf("rate not found for %s", quote)
	}

	return rate, nil
}

// FrankfurterResponse represents the API response.
type frankfurterResponse struct {
	Amount     float64            `json:"amount"`
	Base       string             `json:"base"`
	Date       string             `json:"date"`
	Rates      map[string]float64 `json:"rates"`
	Total      float64            `json:"total,omitempty"`
	LastUpdate time.Time          `json:"last_update,omitempty"`
}

// GetAllRates fetches all rates for a base currency.
func (p *FrankfurterProvider) GetAllRates(ctx context.Context, base string) (map[string]float64, error) {
	url := fmt.Sprintf("https://api.frankfurter.app/latest?from=%s", base)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	var data frankfurterResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}

	return data.Rates, nil
}

// parseSymbol converts "BTC/USD" to ["BTC", "USD"].
func parseSymbol(symbol string) (base, quote string, ok bool) {
	parts := strings.SplitN(symbol, "/", 2)
	if len(parts) != 2 {
		return "", "", false
	}
	return parts[0], parts[1], true
}
