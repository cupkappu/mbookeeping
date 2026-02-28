package client

import (
	"context"
	"fmt"

	"github.com/mbookeeping/transaction_service/internal/models"
	"github.com/mbookeeping/transaction_service/internal/service"
	journalpb "github.com/mbookeeping/journal_service/api/proto/journal"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// JournalClient implements service.JournalClient interface
type JournalClient struct {
	client journalpb.JournalServiceClient
	conn   *grpc.ClientConn
}

// NewJournalClient creates a new journal service client
func NewJournalClient(grpcAddr string) (service.JournalClient, error) {
	conn, err := grpc.NewClient(grpcAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to journal service: %w", err)
	}

	client := journalpb.NewJournalServiceClient(conn)
	return &JournalClient{
		client: client,
		conn:   conn,
	}, nil
}

// Close closes the gRPC connection
func (c *JournalClient) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// CreateJournalEntry creates a journal entry in the journal service
func (c *JournalClient) CreateJournalEntry(ctx context.Context, tenantID string, entry *models.JournalEntryInput) error {
	lines := make([]*journalpb.CreateJournalLineInputProto, len(entry.Lines))
	for i, line := range entry.Lines {
		lines[i] = &journalpb.CreateJournalLineInputProto{
			AccountId: line.AccountID,
			Direction: line.Direction,
			Amount:    line.Amount.String(),
			Currency:  line.Currency,
		}
	}

	req := &journalpb.CreateJournalEntryRequest{
		TenantId:    tenantID,
		Date:        timestamppb.New(entry.Date),
		Description: entry.Description,
		Lines:       lines,
	}

	resp, err := c.client.CreateJournalEntry(ctx, req)
	if err != nil {
		return fmt.Errorf("failed to create journal entry: %w", err)
	}

	if resp.ErrorMessage != "" {
		return fmt.Errorf("journal service error: %s", resp.ErrorMessage)
	}

	return nil
}

// Ensure JournalClient implements the interface
var _ service.JournalClient = (*JournalClient)(nil)
