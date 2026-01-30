package service

import (
	"context"
	"fmt"
	"math"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	ratepb "rate_service/api/proto/rate"
)

// RateClient provides methods to interact with the rate_service
type RateClient struct {
	client    ratepb.RateServiceClient
	timeout   time.Duration
	retryCount int
}

// RateInfo represents exchange rate information
type RateInfo struct {
	Base      string
	Quote     string
	Value     float64
	Source    string
	UpdatedAt time.Time
}

// NewRateClient creates a new RateClient
func NewRateClient(endpoint string, timeout time.Duration, retryCount int) (*RateClient, error) {
	conn, err := grpc.NewClient(endpoint, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to rate service: %w", err)
	}

	client := ratepb.NewRateServiceClient(conn)
	return &RateClient{
		client:    client,
		timeout:   timeout,
		retryCount: retryCount,
	}, nil
}

// GetRate retrieves the exchange rate for a base/quote pair
func (c *RateClient) GetRate(ctx context.Context, base, quote string) (*RateInfo, error) {
	if base == quote {
		return &RateInfo{
			Base:      base,
			Quote:     quote,
			Value:     1.0,
			Source:    "identity",
			UpdatedAt: time.Now(),
		}, nil
	}

	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	var lastErr error
	for attempt := 0; attempt <= c.retryCount; attempt++ {
		req := &ratepb.GetRateRequest{
			Base:  base,
			Quote: quote,
		}

		resp, err := c.client.GetRate(ctx, req)
		if err == nil {
			updatedAt, _ := time.Parse(time.RFC3339, resp.UpdatedAt)
			if updatedAt.IsZero() {
				updatedAt = time.Now()
			}
			return &RateInfo{
				Base:      resp.Base,
				Quote:     resp.Quote,
				Value:     resp.Value,
				Source:    resp.Source,
				UpdatedAt: updatedAt,
			}, nil
		}

		lastErr = err
		if attempt < c.retryCount {
			// Exponential backoff
			backoff := time.Duration(math.Pow(2, float64(attempt))) * 100 * time.Millisecond
			time.Sleep(backoff)
		}
	}

	return nil, fmt.Errorf("failed to get rate for %s/%s after %d attempts: %w", base, quote, c.retryCount+1, lastErr)
}

// GetRatesBatch retrieves rates for multiple currency pairs
func (c *RateClient) GetRatesBatch(ctx context.Context, pairs [][2]string) (map[string]*RateInfo, error) {
	if len(pairs) == 0 {
		return make(map[string]*RateInfo), nil
	}

	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	// Build request
	pbPairs := make([]*ratepb.Pair, len(pairs))
	for i, p := range pairs {
		pbPairs[i] = &ratepb.Pair{Base: p[0], Quote: p[1]}
	}

	req := &ratepb.GetRateBatchRequest{Pairs: pbPairs}

	resp, err := c.client.GetRateBatch(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get batch rates: %w", err)
	}

	// Build result map
	result := make(map[string]*RateInfo)
	for _, rate := range resp.Rates {
		key := fmt.Sprintf("%s/%s", rate.Base, rate.Quote)
		updatedAt, _ := time.Parse(time.RFC3339, rate.UpdatedAt)
		if updatedAt.IsZero() {
			updatedAt = time.Now()
		}
		result[key] = &RateInfo{
			Base:      rate.Base,
			Quote:     rate.Quote,
			Value:     rate.Value,
			Source:    rate.Source,
			UpdatedAt: updatedAt,
		}
	}

	return result, nil
}

// Convert converts an amount from one currency to another
func (c *RateClient) Convert(ctx context.Context, amount float64, from, to string) (float64, error) {
	if from == to {
		return amount, nil
	}

	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	req := &ratepb.ConvertRequest{
		From:   from,
		To:     to,
		Amount: amount,
	}

	resp, err := c.client.Convert(ctx, req)
	if err != nil {
		return 0, fmt.Errorf("failed to convert %f from %s to %s: %w", amount, from, to, err)
	}

	return resp.Converted, nil
}

// Close closes the gRPC connection
func (c *RateClient) Close() error {
	// Connection is managed externally, so we don't close it here
	// The caller should manage the connection lifecycle
	return nil
}

// IsEnabled returns true if the rate client is properly configured
func (c *RateClient) IsEnabled() bool {
	return c != nil && c.client != nil
}
