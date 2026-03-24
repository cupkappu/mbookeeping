package client

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/mbookeeping/transaction_service/api/proto/transaction"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// TransactionGRPCClient is a gRPC client for the transaction service
type TransactionGRPCClient struct {
	client transaction.TransactionServiceClient
	conn   *grpc.ClientConn
	logger *zap.Logger
}

// NewTransactionGRPCClient creates a new gRPC client for transaction service
func NewTransactionGRPCClient(addr string, logger *zap.Logger) (*TransactionGRPCClient, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to transaction service: %w", err)
	}

	client := transaction.NewTransactionServiceClient(conn)
	return &TransactionGRPCClient{
		client: client,
		conn:   conn,
		logger: logger,
	}, nil
}

// Close closes the gRPC connection
func (c *TransactionGRPCClient) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// GetTransactions retrieves transactions for a tenant within a time range
func (c *TransactionGRPCClient) GetTransactions(ctx context.Context, tenantID uuid.UUID, from, to *time.Time) ([]*TransactionInfo, error) {
	req := &transaction.ListTransactionsRequest{
		TenantId: tenantID.String(),
	}
	ctx = withAuthToken(ctx)

	if from != nil {
		req.From = timestamppb.New(*from)
	}
	if to != nil {
		req.To = timestamppb.New(*to)
	}

	resp, err := c.client.ListTransactions(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to list transactions: %w", err)
	}
	if resp.ErrorMessage != "" {
		return nil, fmt.Errorf("failed to list transactions: %s", resp.ErrorMessage)
	}

	var result []*TransactionInfo
	for _, tx := range resp.Transactions {
		info, err := c.convertTransaction(tx)
		if err != nil {
			c.logger.Warn("failed to convert transaction", zap.Error(err))
			continue
		}
		result = append(result, info)
	}

	return result, nil
}

// GetDebts retrieves debts for a tenant within a time range
func (c *TransactionGRPCClient) GetDebts(ctx context.Context, tenantID uuid.UUID, from, to *time.Time) ([]*DebtInfo, error) {
	// For now, we get transactions and extract debts from AA split transactions
	req := &transaction.ListTransactionsRequest{
		TenantId: tenantID.String(),
	}
	ctx = withAuthToken(ctx)

	if from != nil {
		req.From = timestamppb.New(*from)
	}
	if to != nil {
		req.To = timestamppb.New(*to)
	}

	resp, err := c.client.ListTransactions(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to list transactions: %w", err)
	}
	if resp.ErrorMessage != "" {
		return nil, fmt.Errorf("failed to list transactions: %s", resp.ErrorMessage)
	}

	var result []*DebtInfo
	for _, tx := range resp.Transactions {
		if tx.Type == transaction.TransactionType_TX_TYPE_AA_SPLIT {
			debts := c.extractDebtsFromTransaction(tx)
			result = append(result, debts...)
		}
	}

	return result, nil
}

// GetBalance retrieves the balance for a user
func (c *TransactionGRPCClient) GetBalance(ctx context.Context, tenantID, userID uuid.UUID) (decimal.Decimal, error) {
	req := &transaction.GetUserBalanceRequest{
		TenantId: tenantID.String(),
		UserId:   userID.String(),
	}
	ctx = withAuthToken(ctx)

	resp, err := c.client.GetUserBalance(ctx, req)
	if err != nil {
		return decimal.Zero, fmt.Errorf("failed to get user balance: %w", err)
	}
	if resp.ErrorMessage != "" {
		return decimal.Zero, fmt.Errorf("failed to get user balance: %s", resp.ErrorMessage)
	}

	balance, err := decimal.NewFromString(resp.Balance)
	if err != nil {
		return decimal.Zero, fmt.Errorf("failed to parse balance: %w", err)
	}

	return balance, nil
}

// convertTransaction converts a gRPC transaction to TransactionInfo
func (c *TransactionGRPCClient) convertTransaction(tx *transaction.Transaction) (*TransactionInfo, error) {
	id, err := uuid.Parse(tx.Id)
	if err != nil {
		return nil, fmt.Errorf("invalid transaction ID: %w", err)
	}

	userID, err := uuid.Parse(tx.UserId)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID: %w", err)
	}

	info := &TransactionInfo{
		ID:          id,
		Description: tx.Description,
		UserID:      userID,
		CreatedAt:   tx.CreatedAt.AsTime(),
	}

	occurredAt := info.CreatedAt
	if ts := tx.GetOccurredAt(); ts != nil {
		occurredAt = ts.AsTime()
	}
	info.OccurredAt = occurredAt

	if ts := tx.GetCompletedAt(); ts != nil {
		completed := ts.AsTime()
		info.CompletedAt = &completed
	}

	// Map transaction type to string
	switch tx.Type {
	case transaction.TransactionType_TX_TYPE_EXPENSE:
		info.Type = "EXPENSE"
	case transaction.TransactionType_TX_TYPE_INCOME:
		info.Type = "INCOME"
	case transaction.TransactionType_TX_TYPE_TRANSFER:
		info.Type = "TRANSFER"
	case transaction.TransactionType_TX_TYPE_AA_SPLIT:
		info.Type = "AA_SPLIT"
	case transaction.TransactionType_TX_TYPE_EXCHANGE:
		info.Type = "EXCHANGE"
	case transaction.TransactionType_TX_TYPE_REPAYMENT:
		info.Type = "REPAYMENT"
	default:
		info.Type = "UNKNOWN"
	}

	switch tx.Status {
	case transaction.TransactionStatus_TX_STATUS_COMPLETED:
		info.Status = "COMPLETED"
	case transaction.TransactionStatus_TX_STATUS_CANCELLED:
		info.Status = "CANCELLED"
	default:
		info.Status = "PENDING"
	}

	// Extract amount and currency from legs
	if len(tx.Legs) > 0 {
		leg := tx.Legs[0]
		amount, err := decimal.NewFromString(leg.Amount)
		if err != nil {
			return nil, fmt.Errorf("invalid amount: %w", err)
		}
		info.Amount = amount
		info.Currency = leg.Currency
	}
	if tx.CategoryId != "" {
		if parsed, err := uuid.Parse(tx.CategoryId); err == nil {
			info.CategoryID = &parsed
		}
	} else if tx.Metadata != "" {
		var payload map[string]string
		if err := json.Unmarshal([]byte(tx.Metadata), &payload); err == nil {
			if categoryID := payload["category_id"]; categoryID != "" {
				if parsed, err := uuid.Parse(categoryID); err == nil {
					info.CategoryID = &parsed
				}
			}
		}
	}

	if tx.JournalEntryId != "" {
		value := tx.JournalEntryId
		info.JournalEntryID = &value
	} else if tx.Metadata != "" {
		var payload map[string]string
		if err := json.Unmarshal([]byte(tx.Metadata), &payload); err == nil {
			if journalEntryID := payload["journal_entry_id"]; journalEntryID != "" {
				value := journalEntryID
				info.JournalEntryID = &value
			}
		}
	}

	return info, nil
}

func withAuthToken(ctx context.Context) context.Context {
	token := ctx.Value("auth_token")
	raw, ok := token.(string)
	if !ok || raw == "" {
		return ctx
	}
	return metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+raw)
}

// extractDebtsFromTransaction extracts debt info from an AA split transaction
func (c *TransactionGRPCClient) extractDebtsFromTransaction(tx *transaction.Transaction) []*DebtInfo {
	var debts []*DebtInfo

	txID, err := uuid.Parse(tx.Id)
	if err != nil {
		c.logger.Warn("invalid transaction ID in debt extraction", zap.Error(err))
		return debts
	}

	for _, leg := range tx.Legs {
		if leg.Direction == transaction.Direction_DIR_RECEIVABLE || leg.Direction == transaction.Direction_DIR_PAYABLE {
			debt, err := c.convertLegToDebt(txID, leg)
			if err != nil {
				c.logger.Warn("failed to convert leg to debt", zap.Error(err))
				continue
			}
			debts = append(debts, debt)
		}
	}

	return debts
}

// convertLegToDebt converts a leg to DebtInfo
func (c *TransactionGRPCClient) convertLegToDebt(txID uuid.UUID, leg *transaction.Leg) (*DebtInfo, error) {
	id, err := uuid.Parse(leg.Id)
	if err != nil {
		return nil, fmt.Errorf("invalid leg ID: %w", err)
	}

	var debtor, creditor uuid.UUID

	if leg.FromParty != nil && leg.FromParty.Type == transaction.PartyType_PARTY_TYPE_USER {
		debtor, err = uuid.Parse(leg.FromParty.UserId)
		if err != nil {
			return nil, fmt.Errorf("invalid debtor ID: %w", err)
		}
	}

	if leg.ToParty != nil && leg.ToParty.Type == transaction.PartyType_PARTY_TYPE_USER {
		creditor, err = uuid.Parse(leg.ToParty.UserId)
		if err != nil {
			return nil, fmt.Errorf("invalid creditor ID: %w", err)
		}
	}

	amount, err := decimal.NewFromString(leg.Amount)
	if err != nil {
		return nil, fmt.Errorf("invalid amount: %w", err)
	}

	status := "PENDING"
	if leg.Status == transaction.TransactionStatus_TX_STATUS_COMPLETED {
		status = "SETTLED"
	}

	return &DebtInfo{
		ID:            id,
		TransactionID: txID,
		Debtor:        debtor,
		Creditor:      creditor,
		Amount:        amount,
		Currency:      leg.Currency,
		Status:        status,
		CreatedAt:     leg.CreatedAt.AsTime(),
	}, nil
}
