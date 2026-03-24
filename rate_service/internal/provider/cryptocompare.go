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

// CryptoCompareProvider fetches crypto rates from CryptoCompare API.
type CryptoCompareProvider struct {
	name       string
	ttl        time.Duration
	client     *http.Client
	rateCache  map[string]timedRateCacheEntry
	currencies map[string]bool
	mu         sync.RWMutex
}

// NewCryptoCompareProvider creates a new CryptoCompareProvider.
func NewCryptoCompareProvider(name string, ttl time.Duration) *CryptoCompareProvider {
	return &CryptoCompareProvider{
		name:       name,
		ttl:        ttl,
		client:     &http.Client{Timeout: 30 * time.Second},
		rateCache:  make(map[string]timedRateCacheEntry),
		currencies: nil,
	}
}

// NewCryptoCompareProviderWithCurrencies creates a CryptoCompareProvider with currency whitelist.
func NewCryptoCompareProviderWithCurrencies(name string, ttl time.Duration, currencies []string) *CryptoCompareProvider {
	currencySet := make(map[string]bool)
	for _, c := range currencies {
		currencySet[strings.ToUpper(c)] = true
	}
	return &CryptoCompareProvider{
		name:       name,
		ttl:        ttl,
		client:     &http.Client{Timeout: 30 * time.Second},
		rateCache:  make(map[string]timedRateCacheEntry),
		currencies: currencySet,
	}
}

// NewCryptoCompareProviderFromConfig creates a CryptoCompareProvider from config.
func NewCryptoCompareProviderFromConfig(name string, config map[string]interface{}) (*CryptoCompareProvider, error) {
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
		return NewCryptoCompareProviderWithCurrencies(name, ttl, currencies), nil
	}
	return NewCryptoCompareProvider(name, ttl), nil
}

func (p *CryptoCompareProvider) Name() string       { return p.name }
func (p *CryptoCompareProvider) Type() string       { return "cryptocompare" }
func (p *CryptoCompareProvider) TTL() time.Duration { return p.ttl }

func (p *CryptoCompareProvider) SupportedPairs() [][2]string {
	return [][2]string{
		{"BTC", "USD"}, {"BTC", "EUR"}, {"BTC", "CNY"},
		{"ETH", "USD"}, {"ETH", "EUR"}, {"ETH", "CNY"},
		{"SOL", "USD"}, {"SOL", "EUR"}, {"SOL", "CNY"},
		{"USDT", "USD"}, {"USDT", "EUR"}, {"USDT", "CNY"},
	}
}

// GetRate fetches the exchange rate from CryptoCompare API.
func (p *CryptoCompareProvider) GetRate(ctx context.Context, base, quote string) (*Rate, error) {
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

// fetchFromAPI calls CryptoCompare API to get exchange rate.
func (p *CryptoCompareProvider) fetchFromAPI(ctx context.Context, base, quote string) (float64, error) {
	url := fmt.Sprintf("https://min-api.cryptocompare.com/data/pricemulti?fsyms=%s&tsyms=%s",
		strings.ToUpper(base), strings.ToUpper(quote))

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

	var data cryptocompareResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return 0, fmt.Errorf("parse response: %w", err)
	}

	if rates, ok := data[base]; ok {
		if rate, ok := rates[quote]; ok {
			return rate, nil
		}
	}

	return 0, fmt.Errorf("rate not found for %s/%s", base, quote)
}

// cryptocompareResponse represents the API response.
type cryptocompareResponse map[string]map[string]float64

// GetAllRates fetches all rates for multiple crypto symbols.
func (p *CryptoCompareProvider) GetAllRates(ctx context.Context, fsyms, tsyms []string) (map[string]map[string]float64, error) {
	fsymStr := strings.ToUpper(strings.Join(fsyms, ","))
	tsymStr := strings.ToUpper(strings.Join(tsyms, ","))

	url := fmt.Sprintf("https://min-api.cryptocompare.com/data/pricemulti?fsyms=%s&tsyms=%s", fsymStr, tsymStr)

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

	var data cryptocompareResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}

	return data, nil
}
