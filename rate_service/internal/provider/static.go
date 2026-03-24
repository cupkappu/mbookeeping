package provider

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

// StaticProvider provides predefined exchange rates.
type StaticProvider struct {
	name       string
	ttl        time.Duration
	rates      map[string]float64
	pairs      [][2]string
	currencies map[string]bool
	mu         sync.RWMutex
}

// NewStaticProvider creates a new StaticProvider.
func NewStaticProvider(name string, ttl time.Duration, rates map[string]float64) *StaticProvider {
	pairs := make([][2]string, 0, len(rates))
	for key := range rates {
		parts := strings.Split(key, "_")
		if len(parts) == 2 {
			pairs = append(pairs, [2]string{parts[0], parts[1]})
		}
	}
	return &StaticProvider{
		name:       name,
		ttl:        ttl,
		rates:      rates,
		pairs:      pairs,
		currencies: nil, // no currency restriction by default
	}
}

// NewStaticProviderWithCurrencies creates a new StaticProvider with currency whitelist.
func NewStaticProviderWithCurrencies(name string, ttl time.Duration, rates map[string]float64, currencies []string) *StaticProvider {
	pairs := make([][2]string, 0, len(rates))
	for key := range rates {
		parts := strings.Split(key, "_")
		if len(parts) == 2 {
			pairs = append(pairs, [2]string{parts[0], parts[1]})
		}
	}
	currencySet := make(map[string]bool)
	for _, c := range currencies {
		currencySet[strings.ToUpper(c)] = true
	}
	return &StaticProvider{
		name:       name,
		ttl:        ttl,
		rates:      rates,
		pairs:      pairs,
		currencies: currencySet,
	}
}

// NewStaticProviderFromConfig creates a StaticProvider from config.
func NewStaticProviderFromConfig(name string, config map[string]interface{}) (*StaticProvider, error) {
	ttl := 5 * time.Minute
	if t, ok := config["ttl"].(int); ok {
		ttl = time.Duration(t) * time.Second
	}

	rates := make(map[string]float64)
	if ratesCfg, ok := config["rates"].(map[string]interface{}); ok {
		for k, v := range ratesCfg {
			switch val := v.(type) {
			case float64:
				rates[k] = val
			case int:
				rates[k] = float64(val)
			}
		}
	}

	// Handle currencies - can be a list or a map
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
		return NewStaticProviderWithCurrencies(name, ttl, rates, currencies), nil
	}
	return NewStaticProvider(name, ttl, rates), nil
}

func (p *StaticProvider) Name() string       { return p.name }
func (p *StaticProvider) Type() string       { return "static" }
func (p *StaticProvider) TTL() time.Duration { return p.ttl }

func (p *StaticProvider) SupportedPairs() [][2]string {
	return p.pairs
}

func (p *StaticProvider) GetRate(ctx context.Context, base, quote string) (*Rate, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	base = strings.ToUpper(base)
	quote = strings.ToUpper(quote)

	// Check currency whitelist
	if p.currencies != nil {
		if !p.currencies[base] {
			return nil, fmt.Errorf("currency %s not supported by provider %s", base, p.name)
		}
		if !p.currencies[quote] {
			return nil, fmt.Errorf("currency %s not supported by provider %s", quote, p.name)
		}
	}

	key := base + "_" + quote
	value, ok := p.rates[key]
	if !ok {
		// Try reverse pair
		reverseKey := quote + "_" + base
		reverseValue, ok := p.rates[reverseKey]
		if !ok {
			return nil, fmt.Errorf("rate not found for %s/%s", base, quote)
		}
		value = 1 / reverseValue
	}

	return &Rate{
		Base:      base,
		Quote:     quote,
		Value:     value,
		Source:    p.name,
		UpdatedAt: time.Now(),
	}, nil
}

// GetRateMap returns all rates as a map.
func (p *StaticProvider) GetRateMap() map[string]float64 {
	p.mu.RLock()
	defer p.mu.RUnlock()

	result := make(map[string]float64)
	for k, v := range p.rates {
		result[k] = v
	}
	return result
}
