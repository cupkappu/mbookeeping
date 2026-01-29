package provider

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// AggregatorProvider combines multiple providers and selects the best rate.
type AggregatorProvider struct {
	name      string
	ttl       time.Duration
	providers map[string]Provider
	mu        sync.RWMutex
}

// NewAggregatorProvider creates a new AggregatorProvider.
func NewAggregatorProvider(name string, ttl time.Duration) *AggregatorProvider {
	return &AggregatorProvider{
		name:      name,
		ttl:       ttl,
		providers: make(map[string]Provider),
	}
}

// NewAggregatorProviderFromConfig creates an AggregatorProvider from config.
func NewAggregatorProviderFromConfig(name string, config map[string]interface{}) (*AggregatorProvider, error) {
	ttl := 2 * time.Minute
	if t, ok := config["ttl"].(int); ok {
		ttl = time.Duration(t) * time.Second
	}

	return NewAggregatorProvider(name, ttl), nil
}

func (p *AggregatorProvider) Name() string       { return p.name }
func (p *AggregatorProvider) Type() string       { return "aggregator" }
func (p *AggregatorProvider) TTL() time.Duration { return p.ttl }

// Register adds a provider to the aggregator.
func (p *AggregatorProvider) Register(provider Provider) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.providers[provider.Name()] = provider
}

// GetProviders returns all registered providers.
func (p *AggregatorProvider) GetProviders() []Provider {
	p.mu.RLock()
	defer p.mu.RUnlock()
	
	providers := make([]Provider, 0, len(p.providers))
	for _, prov := range p.providers {
		providers = append(providers, prov)
	}
	return providers
}

func (p *AggregatorProvider) SupportedPairs() [][2]string {
	p.mu.RLock()
	defer p.mu.RUnlock()

	pairSet := make(map[string]bool)
	var pairs [][2]string

	for _, prov := range p.providers {
		for _, pair := range prov.SupportedPairs() {
			key := pair[0] + "_" + pair[1]
			if !pairSet[key] {
				pairSet[key] = true
				pairs = append(pairs, pair)
			}
		}
	}

	return pairs
}

// GetRate returns the best rate for the given pair.
func (p *AggregatorProvider) GetRate(ctx context.Context, base, quote string) (*Rate, error) {
	return p.GetBestRate(ctx, base, quote)
}

// GetBestRate returns the best rate from all providers.
func (p *AggregatorProvider) GetBestRate(ctx context.Context, base, quote string) (*Rate, error) {
	p.mu.RLock()
	providers := make([]Provider, 0, len(p.providers))
	for _, prov := range p.providers {
		providers = append(providers, prov)
	}
	p.mu.RUnlock()

	var bestRate *Rate
	var bestSource string

	var wg sync.WaitGroup
	results := make(chan *Rate, len(providers))

	for _, prov := range providers {
		wg.Add(1)
		go func(provider Provider) {
			defer wg.Done()
			rate, err := provider.GetRate(ctx, base, quote)
			if err != nil {
				return
			}
			results <- rate
		}(prov)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	for rate := range results {
		if bestRate == nil || rate.Value > bestRate.Value {
			bestRate = rate
			bestSource = rate.Source
		}
	}

	if bestRate == nil {
		return nil, fmt.Errorf("no provider has rate for %s/%s", base, quote)
	}

	return &Rate{
		Base:      base,
		Quote:     quote,
		Value:     bestRate.Value,
		Source:    bestSource,
		UpdatedAt: time.Now(),
	}, nil
}

// GetAllRates returns rates from all providers.
func (p *AggregatorProvider) GetAllRates(ctx context.Context, base, quote string) ([]*Rate, error) {
	p.mu.RLock()
	providers := make([]Provider, 0, len(p.providers))
	for _, prov := range p.providers {
		providers = append(providers, prov)
	}
	p.mu.RUnlock()

	var wg sync.WaitGroup
	mu := sync.Mutex{}
	var rates []*Rate
	errors := make(chan error, len(providers))

	for _, prov := range providers {
		wg.Add(1)
		go func(provider Provider) {
			defer wg.Done()
			rate, err := provider.GetRate(ctx, base, quote)
			if err != nil {
				errors <- err
				return
			}
			mu.Lock()
			rates = append(rates, rate)
			mu.Unlock()
		}(prov)
	}

	wg.Wait()
	close(errors)

	for err := range errors {
		// Log error but continue
		_ = err
	}

	if len(rates) == 0 {
		return nil, fmt.Errorf("no provider has rate for %s/%s", base, quote)
	}

	return rates, nil
}

// AggregatorProvider must satisfy Provider interface.
var _ Provider = (*AggregatorProvider)(nil)
