package service

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"
	"rate_service/internal/cache"
	"rate_service/internal/graph"
	"rate_service/internal/provider"
)

// RateService provides exchange rate operations.
type RateService struct {
	logger         *zap.Logger
	providers      map[string]provider.Provider
	aggregator     *provider.AggregatorProvider
	graph          *graph.RateGraph
	rateCache      *cache.RateCache
	asyncRefresher *cache.AsyncRefresher
	mu             sync.RWMutex
}

// Config holds RateService configuration.
type Config struct {
	Logger      *zap.Logger
	Cache       *cache.RedisCache
	WorkerCount int
}

// NewRateService creates a new RateService.
func NewRateService(cfg Config) *RateService {
	logger := cfg.Logger
	if logger == nil {
		logger = zap.NewNop()
	}

	svc := &RateService{
		logger:         logger,
		providers:      make(map[string]provider.Provider),
		aggregator:     provider.NewAggregatorProvider("aggregator", 2*time.Minute),
		graph:          graph.NewRateGraph(),
		rateCache:      nil,
		asyncRefresher: nil,
	}
	if cfg.Cache != nil {
		svc.rateCache = cache.NewRateCache(cfg.Cache)
	}
	svc.asyncRefresher = cache.NewAsyncRefresher(cfg.Cache, logger, cfg.WorkerCount, svc.handleRefreshRequest)

	return svc
}

// RegisterProvider registers a provider with the service.
func (s *RateService) RegisterProvider(p provider.Provider) {
	s.mu.Lock()
	s.providers[p.Name()] = p
	s.aggregator.Register(p)
	s.mu.Unlock()

	go s.warmProviderGraph(p)
}

func (s *RateService) warmProviderGraph(p provider.Provider) {
	for _, pair := range p.SupportedPairs() {
		s.logger.Info("Registering pair", zap.String("provider", p.Name()), zap.String("pair", pair[0]+"/"+pair[1]))
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		rate, err := p.GetRate(ctx, pair[0], pair[1])
		cancel()
		if err == nil {
			s.logger.Info("Adding edge to graph", zap.String("from", pair[0]), zap.String("to", pair[1]), zap.Float64("rate", rate.Value))
			s.graph.AddBidirectionalEdge(pair[0], pair[1], rate.Value, p.Name())
		} else {
			s.logger.Warn("Failed to get rate for pair", zap.String("pair", pair[0]+"/"+pair[1]), zap.Error(err))
		}
	}
}

// GetRate retrieves the best rate for a base/quote pair.
func (s *RateService) GetRate(ctx context.Context, base, quote string) (*provider.Rate, error) {
	base, quote = normalizePair(base, quote)

	// Check cache first
	if s.rateCache != nil {
		cached, err := s.rateCache.GetRate(ctx, base, quote)
		if err == nil && cached != nil {
			s.logger.Debug("Cache hit",
				zap.String("base", base),
				zap.String("quote", quote))

			// Check if still valid
			if time.Now().Before(cached.ExpiresAt) {
				return &provider.Rate{
					Base:      base,
					Quote:     quote,
					Value:     cached.Value,
					Source:    cached.Source,
					UpdatedAt: cached.CachedAt,
				}, nil
			}
		}
	}

	// Try providers in priority order (aggregator returns first successful rate)
	rate, err := s.aggregator.GetBestRate(ctx, base, quote)
	if err == nil {
		// Success from provider, cache and return
		if s.rateCache != nil {
			ttl := s.providerTTL(rate.Source)
			if ttl == 0 {
				ttl = 5 * time.Minute
			}
			if err := s.rateCache.SetRate(ctx, base, quote, rate.Value, rate.Source, ttl); err != nil {
				s.logger.Warn("Failed to cache rate", zap.Error(err))
			}
		}
		return rate, nil
	}

	// All providers failed, try graph path as fallback ONLY if both currencies exist in graph
	if base != quote {
		// Check if both currencies exist in the graph
		hasBase := s.graph.HasCurrency(base)
		hasQuote := s.graph.HasCurrency(quote)
		if hasBase && hasQuote {
			path, err := s.graph.FindBestPath(base, quote)
			if err == nil && path != nil && len(path.Edges) > 0 {
				s.logger.Debug("Path found as fallback",
					zap.String("base", base),
					zap.String("quote", quote),
					zap.Float64("rate", path.Rate))

				fallbackRate := &provider.Rate{
					Base:      base,
					Quote:     quote,
					Value:     path.Rate,
					Source:    "path",
					UpdatedAt: time.Now(),
				}

				// Cache the fallback rate
				if s.rateCache != nil {
					ttl := 2 * time.Minute
					if err := s.rateCache.SetRate(ctx, base, quote, fallbackRate.Value, fallbackRate.Source, ttl); err != nil {
						s.logger.Warn("Failed to cache fallback rate", zap.Error(err))
					}
				}
				return fallbackRate, nil
			}
		}
	}

	return nil, fmt.Errorf("rate not found for %s/%s: %w", base, quote, err)
}

// GetRateBatch retrieves rates for multiple pairs.
func (s *RateService) GetRateBatch(ctx context.Context, pairs [][2]string) ([]*provider.Rate, error) {
	var wg sync.WaitGroup
	mu := sync.Mutex{}
	var rates []*provider.Rate
	errors := make(chan error, len(pairs))

	for _, pair := range pairs {
		wg.Add(1)
		go func(p [2]string) {
			defer wg.Done()

			rate, err := s.GetRate(ctx, p[0], p[1])
			if err != nil {
				errors <- fmt.Errorf("failed to get rate for %s/%s: %w", p[0], p[1], err)
				return
			}

			mu.Lock()
			rates = append(rates, rate)
			mu.Unlock()
		}(pair)
	}

	wg.Wait()
	close(errors)

	for err := range errors {
		if err != nil {
			return nil, err
		}
	}

	return rates, nil
}

// GetSupportedPairs returns all supported trading pairs.
func (s *RateService) GetSupportedPairs() [][2]string {
	return s.aggregator.SupportedPairs()
}

// GetProviders returns all registered providers.
func (s *RateService) GetProviders() []provider.Provider {
	return s.aggregator.GetProviders()
}

// RefreshRate requests an async refresh of a rate.
func (s *RateService) RefreshRate(ctx context.Context, base, quote string) {
	if s.asyncRefresher == nil {
		return
	}
	if ctx.Err() != nil {
		return
	}

	base, quote = normalizePair(base, quote)
	s.asyncRefresher.RequestRefresh(cache.RefreshRequest{
		Base:  base,
		Quote: quote,
	})
}

// Convert converts an amount from one currency to another.
func (s *RateService) Convert(ctx context.Context, amount float64, from, to string) (float64, error) {
	from, to = normalizePair(from, to)
	if from == to {
		return amount, nil
	}

	rate, err := s.GetRate(ctx, from, to)
	if err != nil {
		return 0, fmt.Errorf("conversion failed: %w", err)
	}

	return amount * rate.Value, nil
}

// ConvertBatch converts multiple amounts between currencies.
func (s *RateService) ConvertBatch(ctx context.Context, conversions []ConversionRequest) ([]ConversionResult, error) {
	var wg sync.WaitGroup
	var mu sync.Mutex
	results := make([]ConversionResult, 0, len(conversions))
	errors := make(chan error, len(conversions))

	for _, conv := range conversions {
		wg.Add(1)
		go func(req ConversionRequest) {
			defer wg.Done()

			converted, err := s.Convert(ctx, req.Amount, req.From, req.To)
			if err != nil {
				errors <- err
				return
			}

			mu.Lock()
			results = append(results, ConversionResult{
				From:      req.From,
				To:        req.To,
				Amount:    req.Amount,
				Converted: converted,
			})
			mu.Unlock()
		}(conv)
	}

	wg.Wait()
	close(errors)

	for err := range errors {
		if err != nil {
			return nil, err
		}
	}

	return results, nil
}

// ConversionRequest represents a currency conversion request.
type ConversionRequest struct {
	From   string
	To     string
	Amount float64
}

// ConversionResult represents the result of a currency conversion.
type ConversionResult struct {
	From      string
	To        string
	Amount    float64
	Converted float64
}

// GetGraph returns the rate graph for visualization or analysis.
func (s *RateService) GetGraph() *graph.RateGraph {
	return s.graph
}

// Stop gracefully stops the service.
func (s *RateService) Stop() {
	if s.asyncRefresher != nil {
		s.asyncRefresher.Stop()
	}
}

func (s *RateService) handleRefreshRequest(ctx context.Context, req cache.RefreshRequest) cache.RefreshResult {
	base, quote := normalizePair(req.Base, req.Quote)
	result := cache.RefreshResult{
		Base:     base,
		Quote:    quote,
		Provider: req.Provider,
	}

	rate, err := s.aggregator.GetBestRate(ctx, base, quote)
	if err != nil {
		result.Error = err
		return result
	}

	result.Value = rate.Value
	result.Source = rate.Source

	if s.rateCache != nil {
		ttl := s.providerTTL(rate.Source)
		if ttl == 0 {
			ttl = 5 * time.Minute
		}
		if err := s.rateCache.SetRate(ctx, base, quote, rate.Value, rate.Source, ttl); err != nil {
			s.logger.Warn("Failed to cache async refreshed rate",
				zap.String("base", base),
				zap.String("quote", quote),
				zap.Error(err))
		}
	}

	return result
}

func (s *RateService) providerTTL(source string) time.Duration {
	s.mu.RLock()
	p, ok := s.providers[source]
	s.mu.RUnlock()
	if ok {
		return p.TTL()
	}
	return s.aggregator.TTL()
}

func normalizePair(base, quote string) (string, string) {
	return strings.ToUpper(strings.TrimSpace(base)), strings.ToUpper(strings.TrimSpace(quote))
}
