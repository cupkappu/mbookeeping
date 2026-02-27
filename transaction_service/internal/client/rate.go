package client

import (
	"context"
	"fmt"

	"github.com/mbookeeping/transaction_service/internal/service"
	ratepb "rate_service/api/proto/rate"
	"github.com/shopspring/decimal"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// RateClient implements service.RateClient interface
type RateClient struct {
	client ratepb.RateServiceClient
	conn   *grpc.ClientConn
}

// NewRateClient creates a new rate service client
func NewRateClient(grpcAddr string) (service.RateClient, error) {
	conn, err := grpc.NewClient(grpcAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to rate service: %w", err)
	}

	client := ratepb.NewRateServiceClient(conn)
	return &RateClient{
		client: client,
		conn:   conn,
	}, nil
}

// Close closes the gRPC connection
func (c *RateClient) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// GetRate retrieves the exchange rate for a currency pair
func (c *RateClient) GetRate(ctx context.Context, fromCurrency, toCurrency string) (decimal.Decimal, error) {
	req := &ratepb.GetRateRequest{
		Base:  fromCurrency,
		Quote: toCurrency,
	}

	resp, err := c.client.GetRate(ctx, req)
	if err != nil {
		return decimal.Zero, fmt.Errorf("failed to get rate: %w", err)
	}

	rate := decimal.NewFromFloat(resp.Value)
	return rate, nil
}

// Convert converts an amount from one currency to another
func (c *RateClient) Convert(ctx context.Context, amount decimal.Decimal, fromCurrency, toCurrency string) (decimal.Decimal, error) {
	// Convert decimal to float64 for gRPC
	amountFloat, _ := amount.Float64()

	req := &ratepb.ConvertRequest{
		From:   fromCurrency,
		To:     toCurrency,
		Amount: amountFloat,
	}

	resp, err := c.client.Convert(ctx, req)
	if err != nil {
		return decimal.Zero, fmt.Errorf("failed to convert: %w", err)
	}

	converted := decimal.NewFromFloat(resp.Converted)
	return converted, nil
}

// Ensure RateClient implements the interface
var _ service.RateClient = (*RateClient)(nil)
