package grpchandler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/mbookeeping/transaction_service/api/proto/transaction"
	"github.com/mbookeeping/transaction_service/internal/models"
	"github.com/mbookeeping/transaction_service/internal/service"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// TransactionServer implements the transaction gRPC service
type TransactionServer struct {
	transaction.UnimplementedTransactionServiceServer
	txService *service.TransactionService
	logger    *zap.Logger
}

// NewTransactionServer creates a new transaction gRPC server
func NewTransactionServer(
	txService *service.TransactionService,
	logger *zap.Logger,
) *TransactionServer {
	return &TransactionServer{
		txService: txService,
		logger:    logger,
	}
}

// CreateTransaction creates a new transaction
func (s *TransactionServer) CreateTransaction(ctx context.Context, req *transaction.CreateTransactionRequest) (*transaction.CreateTransactionResponse, error) {
	tenantID, err := uuid.Parse(req.TenantId)
	if err != nil {
		return &transaction.CreateTransactionResponse{
			ErrorMessage: "invalid tenant_id",
		}, nil
	}

	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return &transaction.CreateTransactionResponse{
			ErrorMessage: "invalid user_id",
		}, nil
	}

	txType := protoToTransactionType(req.Type)
	legs := make([]service.CreateLegInput, len(req.Legs))
	for i, leg := range req.Legs {
		var fromUserID, toUserID *uuid.UUID
		if leg.FromPartyUserId != "" {
			uid, err := uuid.Parse(leg.FromPartyUserId)
			if err != nil {
				return &transaction.CreateTransactionResponse{
					ErrorMessage: "invalid from_party_user_id: " + err.Error(),
				}, nil
			}
			fromUserID = &uid
		}
		if leg.ToPartyUserId != "" {
			uid, err := uuid.Parse(leg.ToPartyUserId)
			if err != nil {
				return &transaction.CreateTransactionResponse{
					ErrorMessage: "invalid to_party_user_id: " + err.Error(),
				}, nil
			}
			toUserID = &uid
		}

		amount, err := decimal.NewFromString(leg.Amount)
		if err != nil {
			return &transaction.CreateTransactionResponse{
				ErrorMessage: "invalid amount: " + err.Error(),
			}, nil
		}

		legs[i] = service.CreateLegInput{
			FromPartyType:   protoToPartyType(leg.FromPartyType),
			FromPartyUserID: fromUserID,
			FromPartyName:   leg.FromPartyName,
			ToPartyType:     protoToPartyType(leg.ToPartyType),
			ToPartyUserID:   toUserID,
			ToPartyName:     leg.ToPartyName,
			Amount:          amount,
			Direction:       protoToDirection(leg.Direction),
		}
	}

	input := service.CreateTransactionInput{
		Type:                 txType,
		Description:          req.Description,
		Currency:             req.Currency,
		Legs:                 legs,
		CategoryID:           extractCategoryID(req.CategoryId, req.Metadata),
		Metadata:             normalizeMetadata(req.Metadata),
		OccurredAt:           extractOccurredAt(req.OccurredAt, req.Metadata),
		SourceAccountID:      parseOptionalString(req.SourceAccountId, extractFirstMetadataField(req.Metadata, "source_account_id", "from_account_id")),
		DestinationAccountID: parseOptionalString(req.DestinationAccountId, extractFirstMetadataField(req.Metadata, "destination_account_id", "to_account_id")),
	}

	tx, err := s.txService.Create(ctx, tenantID, userID, input)
	if err != nil {
		s.logger.Error("failed to create transaction", zap.Error(err))
		return &transaction.CreateTransactionResponse{
			ErrorMessage: err.Error(),
		}, nil
	}

	return &transaction.CreateTransactionResponse{
		Transaction: transactionToProto(tx),
	}, nil
}

// GetTransaction retrieves a transaction by ID
func (s *TransactionServer) GetTransaction(ctx context.Context, req *transaction.GetTransactionRequest) (*transaction.GetTransactionResponse, error) {
	tenantID, err := uuid.Parse(req.TenantId)
	if err != nil {
		return &transaction.GetTransactionResponse{
			Found:        false,
			ErrorMessage: "invalid tenant_id",
		}, nil
	}

	txID, err := uuid.Parse(req.TransactionId)
	if err != nil {
		return &transaction.GetTransactionResponse{
			Found:        false,
			ErrorMessage: "invalid transaction_id",
		}, nil
	}

	tx, err := s.txService.GetByID(ctx, tenantID, txID)
	if err != nil {
		if errors.Is(err, service.ErrTransactionNotFound) {
			return &transaction.GetTransactionResponse{
				Found: false,
			}, nil
		}
		s.logger.Error("failed to get transaction", zap.Error(err))
		return &transaction.GetTransactionResponse{
			ErrorMessage: err.Error(),
		}, nil
	}

	return &transaction.GetTransactionResponse{
		Transaction: transactionToProto(tx),
		Found:       true,
	}, nil
}

// ListTransactions lists transactions with filters
func (s *TransactionServer) ListTransactions(ctx context.Context, req *transaction.ListTransactionsRequest) (*transaction.ListTransactionsResponse, error) {
	tenantID, err := uuid.Parse(req.TenantId)
	if err != nil {
		return &transaction.ListTransactionsResponse{
			ErrorMessage: "invalid tenant_id",
		}, nil
	}

	var fromTime, toTime *time.Time
	if req.From != nil && !req.From.AsTime().IsZero() {
		t := req.From.AsTime()
		fromTime = &t
	}
	if req.To != nil && !req.To.AsTime().IsZero() {
		t := req.To.AsTime()
		toTime = &t
	}

	txs, err := s.txService.List(ctx, tenantID, fromTime, toTime)
	if err != nil {
		s.logger.Error("failed to list transactions", zap.Error(err))
		return &transaction.ListTransactionsResponse{
			ErrorMessage: err.Error(),
		}, nil
	}

	protos := make([]*transaction.Transaction, len(txs))
	for i, tx := range txs {
		protos[i] = transactionToProto(tx)
	}

	return &transaction.ListTransactionsResponse{
		Transactions: protos,
		TotalCount:   int32(len(txs)),
	}, nil
}

// CompleteTransaction marks a transaction as completed
func (s *TransactionServer) CompleteTransaction(ctx context.Context, req *transaction.CompleteTransactionRequest) (*transaction.CompleteTransactionResponse, error) {
	tenantID, err := uuid.Parse(req.TenantId)
	if err != nil {
		return &transaction.CompleteTransactionResponse{
			ErrorMessage: "invalid tenant_id",
		}, nil
	}

	txID, err := uuid.Parse(req.TransactionId)
	if err != nil {
		return &transaction.CompleteTransactionResponse{
			ErrorMessage: "invalid transaction_id",
		}, nil
	}

	tx, err := s.txService.Complete(ctx, tenantID, txID)
	if err != nil {
		s.logger.Error("failed to complete transaction", zap.Error(err))
		if errors.Is(err, service.ErrInvalidTransaction) {
			return &transaction.CompleteTransactionResponse{
				ErrorMessage: "conflict: " + err.Error(),
			}, nil
		}
		return &transaction.CompleteTransactionResponse{
			ErrorMessage: err.Error(),
		}, nil
	}

	return &transaction.CompleteTransactionResponse{
		Transaction: transactionToProto(tx),
	}, nil
}

// CancelTransaction cancels a transaction
func (s *TransactionServer) CancelTransaction(ctx context.Context, req *transaction.CancelTransactionRequest) (*transaction.CancelTransactionResponse, error) {
	tenantID, err := uuid.Parse(req.TenantId)
	if err != nil {
		return &transaction.CancelTransactionResponse{
			ErrorMessage: "invalid tenant_id",
		}, nil
	}

	txID, err := uuid.Parse(req.TransactionId)
	if err != nil {
		return &transaction.CancelTransactionResponse{
			ErrorMessage: "invalid transaction_id",
		}, nil
	}

	tx, err := s.txService.Cancel(ctx, tenantID, txID)
	if err != nil {
		s.logger.Error("failed to cancel transaction", zap.Error(err))
		if errors.Is(err, service.ErrInvalidTransaction) {
			return &transaction.CancelTransactionResponse{
				ErrorMessage: "conflict: " + err.Error(),
			}, nil
		}
		return &transaction.CancelTransactionResponse{
			ErrorMessage: err.Error(),
		}, nil
	}

	return &transaction.CancelTransactionResponse{
		Transaction: transactionToProto(tx),
	}, nil
}

// GetUserBalance gets the balance for a user
func (s *TransactionServer) GetUserBalance(ctx context.Context, req *transaction.GetUserBalanceRequest) (*transaction.GetUserBalanceResponse, error) {
	tenantID, err := uuid.Parse(req.TenantId)
	if err != nil {
		return &transaction.GetUserBalanceResponse{
			ErrorMessage: "invalid tenant_id",
		}, nil
	}

	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return &transaction.GetUserBalanceResponse{
			ErrorMessage: "invalid user_id",
		}, nil
	}

	balance, err := s.txService.GetBalance(ctx, tenantID, userID)
	if err != nil {
		s.logger.Error("failed to get balance", zap.Error(err))
		return &transaction.GetUserBalanceResponse{
			ErrorMessage: err.Error(),
		}, nil
	}

	return &transaction.GetUserBalanceResponse{
		Balance: balance.String(),
	}, nil
}

// CreateExpense creates an expense transaction
func (s *TransactionServer) CreateExpense(ctx context.Context, req *transaction.CreateExpenseRequest) (*transaction.CreateExpenseResponse, error) {
	tenantID, err := uuid.Parse(req.TenantId)
	if err != nil {
		return &transaction.CreateExpenseResponse{
			ErrorMessage: "invalid tenant_id",
		}, nil
	}

	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return &transaction.CreateExpenseResponse{
			ErrorMessage: "invalid user_id",
		}, nil
	}

	amount, err := decimal.NewFromString(req.Amount)
	if err != nil {
		return &transaction.CreateExpenseResponse{
			ErrorMessage: "invalid amount: " + err.Error(),
		}, nil
	}

	tx, err := s.txService.CreateExpense(ctx, tenantID, userID, service.CreateExpenseInput{
		Description:     req.Description,
		Amount:          amount,
		Currency:        req.Currency,
		FromUserID:      userID,
		ToExternal:      req.ToExternal,
		SourceAccountID: req.SourceAccountId,
	})
	if err != nil {
		s.logger.Error("failed to create expense", zap.Error(err))
		return &transaction.CreateExpenseResponse{
			ErrorMessage: err.Error(),
		}, nil
	}

	return &transaction.CreateExpenseResponse{
		Transaction: transactionToProto(tx),
	}, nil
}

// CreateIncome creates an income transaction
func (s *TransactionServer) CreateIncome(ctx context.Context, req *transaction.CreateIncomeRequest) (*transaction.CreateIncomeResponse, error) {
	tenantID, err := uuid.Parse(req.TenantId)
	if err != nil {
		return &transaction.CreateIncomeResponse{
			ErrorMessage: "invalid tenant_id",
		}, nil
	}

	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return &transaction.CreateIncomeResponse{
			ErrorMessage: "invalid user_id",
		}, nil
	}

	amount, err := decimal.NewFromString(req.Amount)
	if err != nil {
		return &transaction.CreateIncomeResponse{
			ErrorMessage: "invalid amount: " + err.Error(),
		}, nil
	}

	tx, err := s.txService.CreateIncome(ctx, tenantID, userID, service.CreateIncomeInput{
		Description:          req.Description,
		Amount:               amount,
		Currency:             req.Currency,
		ToUserID:             userID,
		FromExternal:         req.FromExternal,
		DestinationAccountID: req.DestinationAccountId,
	})
	if err != nil {
		s.logger.Error("failed to create income", zap.Error(err))
		return &transaction.CreateIncomeResponse{
			ErrorMessage: err.Error(),
		}, nil
	}

	return &transaction.CreateIncomeResponse{
		Transaction: transactionToProto(tx),
	}, nil
}

// CreateTransfer creates a transfer transaction
func (s *TransactionServer) CreateTransfer(ctx context.Context, req *transaction.CreateTransferRequest) (*transaction.CreateTransferResponse, error) {
	tenantID, err := uuid.Parse(req.TenantId)
	if err != nil {
		return &transaction.CreateTransferResponse{
			ErrorMessage: "invalid tenant_id",
		}, nil
	}

	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return &transaction.CreateTransferResponse{
			ErrorMessage: "invalid user_id",
		}, nil
	}

	fromUserID, err := uuid.Parse(req.FromUserId)
	if err != nil {
		return &transaction.CreateTransferResponse{
			ErrorMessage: "invalid from_user_id: " + err.Error(),
		}, nil
	}
	toUserID, err := uuid.Parse(req.ToUserId)
	if err != nil {
		return &transaction.CreateTransferResponse{
			ErrorMessage: "invalid to_user_id: " + err.Error(),
		}, nil
	}
	amount, err := decimal.NewFromString(req.Amount)
	if err != nil {
		return &transaction.CreateTransferResponse{
			ErrorMessage: "invalid amount: " + err.Error(),
		}, nil
	}

	tx, err := s.txService.CreateTransfer(ctx, tenantID, userID, service.CreateTransferInput{
		Description:          req.Description,
		Amount:               amount,
		Currency:             req.Currency,
		FromUserID:           fromUserID,
		ToUserID:             toUserID,
		SourceAccountID:      req.SourceAccountId,
		DestinationAccountID: req.DestinationAccountId,
	})
	if err != nil {
		s.logger.Error("failed to create transfer", zap.Error(err))
		return &transaction.CreateTransferResponse{
			ErrorMessage: err.Error(),
		}, nil
	}

	return &transaction.CreateTransferResponse{
		Transaction: transactionToProto(tx),
	}, nil
}

// CreateAASplit creates an AA split transaction
func (s *TransactionServer) CreateAASplit(ctx context.Context, req *transaction.CreateAASplitRequest) (*transaction.CreateAASplitResponse, error) {
	tenantID, err := uuid.Parse(req.TenantId)
	if err != nil {
		return &transaction.CreateAASplitResponse{
			ErrorMessage: "invalid tenant_id",
		}, nil
	}

	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return &transaction.CreateAASplitResponse{
			ErrorMessage: "invalid user_id",
		}, nil
	}

	payerUserID, err := uuid.Parse(req.PayerUserId)
	if err != nil {
		return &transaction.CreateAASplitResponse{
			ErrorMessage: "invalid payer_user_id: " + err.Error(),
		}, nil
	}
	splitAmount, err := decimal.NewFromString(req.SplitAmount)
	if err != nil {
		return &transaction.CreateAASplitResponse{
			ErrorMessage: "invalid split_amount: " + err.Error(),
		}, nil
	}
	totalAmount, err := decimal.NewFromString(req.TotalAmount)
	if err != nil {
		return &transaction.CreateAASplitResponse{
			ErrorMessage: "invalid total_amount: " + err.Error(),
		}, nil
	}

	splitUsers := make([]uuid.UUID, len(req.SplitUserIds))
	for i, id := range req.SplitUserIds {
		parsedID, err := uuid.Parse(id)
		if err != nil {
			return &transaction.CreateAASplitResponse{
				ErrorMessage: "invalid split_user_id at index " + fmt.Sprintf("%d", i) + ": " + err.Error(),
			}, nil
		}
		splitUsers[i] = parsedID
	}

	tx, err := s.txService.CreateAASplit(ctx, tenantID, userID, service.CreateAASplitInput{
		Description: req.Description,
		TotalAmount: totalAmount,
		Currency:    req.Currency,
		PayerUserID: payerUserID,
		SplitUsers:  splitUsers,
		SplitAmount: splitAmount,
	})
	if err != nil {
		s.logger.Error("failed to create AA split", zap.Error(err))
		return &transaction.CreateAASplitResponse{
			ErrorMessage: err.Error(),
		}, nil
	}

	return &transaction.CreateAASplitResponse{
		Transaction: transactionToProto(tx),
	}, nil
}

// CreateRepayment creates a repayment transaction
func (s *TransactionServer) CreateRepayment(ctx context.Context, req *transaction.CreateRepaymentRequest) (*transaction.CreateRepaymentResponse, error) {
	tenantID, err := uuid.Parse(req.TenantId)
	if err != nil {
		return &transaction.CreateRepaymentResponse{
			ErrorMessage: "invalid tenant_id",
		}, nil
	}

	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return &transaction.CreateRepaymentResponse{
			ErrorMessage: "invalid user_id",
		}, nil
	}

	fromUserID, err := uuid.Parse(req.FromUserId)
	if err != nil {
		return &transaction.CreateRepaymentResponse{
			ErrorMessage: "invalid from_user_id: " + err.Error(),
		}, nil
	}
	toUserID, err := uuid.Parse(req.ToUserId)
	if err != nil {
		return &transaction.CreateRepaymentResponse{
			ErrorMessage: "invalid to_user_id: " + err.Error(),
		}, nil
	}
	amount, err := decimal.NewFromString(req.Amount)
	if err != nil {
		return &transaction.CreateRepaymentResponse{
			ErrorMessage: "invalid amount: " + err.Error(),
		}, nil
	}
	waiveAmount, err := decimal.NewFromString(req.WaiveAmount)
	if err != nil {
		return &transaction.CreateRepaymentResponse{
			ErrorMessage: "invalid waive_amount: " + err.Error(),
		}, nil
	}

	tx, err := s.txService.CreateRepayment(ctx, tenantID, userID, service.CreateRepaymentInput{
		Description: req.Description,
		Amount:      amount,
		Currency:    req.Currency,
		FromUserID:  fromUserID,
		ToUserID:    toUserID,
		WaiveAmount: waiveAmount,
	})
	if err != nil {
		s.logger.Error("failed to create repayment", zap.Error(err))
		return &transaction.CreateRepaymentResponse{
			ErrorMessage: err.Error(),
		}, nil
	}

	return &transaction.CreateRepaymentResponse{
		Transaction: transactionToProto(tx),
	}, nil
}

// Helper functions for type conversions
func protoToTransactionType(t transaction.TransactionType) models.TransactionType {
	switch t {
	case transaction.TransactionType_TX_TYPE_EXPENSE:
		return models.TransactionTypeExpense
	case transaction.TransactionType_TX_TYPE_INCOME:
		return models.TransactionTypeIncome
	case transaction.TransactionType_TX_TYPE_TRANSFER:
		return models.TransactionTypeTransfer
	case transaction.TransactionType_TX_TYPE_AA_SPLIT:
		return models.TransactionTypeAASplit
	case transaction.TransactionType_TX_TYPE_EXCHANGE:
		return models.TransactionTypeExchange
	case transaction.TransactionType_TX_TYPE_REPAYMENT:
		return models.TransactionTypeRepayment
	default:
		return models.TransactionTypeExpense
	}
}

func protoToPartyType(t transaction.PartyType) models.PartyType {
	switch t {
	case transaction.PartyType_PARTY_TYPE_USER:
		return models.PartyTypeUser
	case transaction.PartyType_PARTY_TYPE_EXTERNAL:
		return models.PartyTypeExternal
	default:
		return models.PartyTypeExternal
	}
}

func protoToDirection(d transaction.Direction) models.Direction {
	switch d {
	case transaction.Direction_DIR_EXPENSE:
		return models.DirectionExpense
	case transaction.Direction_DIR_INCOME:
		return models.DirectionIncome
	case transaction.Direction_DIR_RECEIVABLE:
		return models.DirectionReceivable
	case transaction.Direction_DIR_PAYABLE:
		return models.DirectionPayable
	case transaction.Direction_DIR_WAIVE:
		return models.DirectionWaive
	default:
		return models.DirectionExpense
	}
}

func protoToStatus(s transaction.TransactionStatus) models.TransactionStatus {
	switch s {
	case transaction.TransactionStatus_TX_STATUS_PENDING:
		return models.TransactionStatusPending
	case transaction.TransactionStatus_TX_STATUS_COMPLETED:
		return models.TransactionStatusCompleted
	case transaction.TransactionStatus_TX_STATUS_CANCELLED:
		return models.TransactionStatusCancelled
	default:
		return models.TransactionStatusPending
	}
}

func transactionToProto(tx *models.Transaction) *transaction.Transaction {
	legs := make([]*transaction.Leg, len(tx.Legs))
	for i, leg := range tx.Legs {
		legs[i] = legToProto(leg)
	}

	var metadata string
	if tx.Metadata != nil {
		metadata = *tx.Metadata
	}
	categoryID := extractCategoryIDFromMetadata(metadata)
	if tx.CategoryID != nil {
		categoryID = tx.CategoryID.String()
	}

	journalEntryID := extractJournalEntryIDFromMetadata(metadata)
	if tx.JournalEntryID != nil {
		journalEntryID = *tx.JournalEntryID
	}

	occurredAt := tx.CreatedAt
	if !tx.OccurredAt.IsZero() {
		occurredAt = tx.OccurredAt
	}

	return &transaction.Transaction{
		Id:                   tx.ID.String(),
		TenantId:             tx.TenantID.String(),
		UserId:               tx.UserID.String(),
		Type:                 transactionTypeToProto(tx.Type),
		Description:          tx.Description,
		Status:               statusToProto(tx.Status),
		Metadata:             metadata,
		Legs:                 legs,
		CreatedAt:            timestamppb.New(tx.CreatedAt),
		UpdatedAt:            timestamppb.New(tx.UpdatedAt),
		CategoryId:           categoryID,
		JournalEntryId:       journalEntryID,
		OccurredAt:           timestamppb.New(occurredAt),
		CompletedAt:          completedAtToProto(tx.CompletedAt),
		SourceAccountId:      transactionAccountValue(tx.SourceAccountID, metadata, "source_account_id", "from_account_id"),
		DestinationAccountId: transactionAccountValue(tx.DestinationAccountID, metadata, "destination_account_id", "to_account_id"),
	}
}

func completedAtToProto(value *time.Time) *timestamppb.Timestamp {
	if value == nil || value.IsZero() {
		return nil
	}
	return timestamppb.New(value.UTC())
}

func normalizeMetadata(raw string) *string {
	value := strings.TrimSpace(raw)
	if value == "" {
		return nil
	}
	return &value
}

func extractCategoryID(rawCategoryID, metadata string) *uuid.UUID {
	if parsed := parseOptionalUUID(rawCategoryID); parsed != nil {
		return parsed
	}
	if parsed := parseOptionalUUID(extractCategoryIDFromMetadata(metadata)); parsed != nil {
		return parsed
	}
	return nil
}

func parseOptionalUUID(raw string) *uuid.UUID {
	value := strings.TrimSpace(raw)
	if value == "" {
		return nil
	}
	parsed, err := uuid.Parse(value)
	if err != nil {
		return nil
	}
	return &parsed
}

func parseOptionalString(values ...string) *string {
	for _, raw := range values {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		return &trimmed
	}
	return nil
}

func extractOccurredAt(primary *timestamppb.Timestamp, metadata string) *time.Time {
	if primary != nil && !primary.AsTime().IsZero() {
		t := primary.AsTime().UTC()
		return &t
	}

	dateRaw := extractMetadataField(metadata, "date")
	if strings.TrimSpace(dateRaw) == "" {
		return nil
	}

	layouts := []string{time.RFC3339, "2006-01-02"}
	for _, layout := range layouts {
		if parsed, err := time.Parse(layout, dateRaw); err == nil {
			t := parsed.UTC()
			return &t
		}
	}

	return nil
}

func extractCategoryIDFromMetadata(metadata string) string {
	return extractMetadataField(metadata, "category_id")
}

func extractJournalEntryIDFromMetadata(metadata string) string {
	return extractMetadataField(metadata, "journal_entry_id")
}

func extractFirstMetadataField(metadata string, keys ...string) string {
	for _, key := range keys {
		if value := extractMetadataField(metadata, key); value != "" {
			return value
		}
	}
	return ""
}

func transactionAccountValue(primary *string, metadata string, keys ...string) string {
	if primary != nil && strings.TrimSpace(*primary) != "" {
		return strings.TrimSpace(*primary)
	}
	return extractFirstMetadataField(metadata, keys...)
}

func extractMetadataField(metadata, key string) string {
	if strings.TrimSpace(metadata) == "" {
		return ""
	}
	var payload map[string]string
	if err := json.Unmarshal([]byte(metadata), &payload); err != nil {
		return ""
	}
	return strings.TrimSpace(payload[key])
}

func legToProto(leg *models.Leg) *transaction.Leg {
	var fromUserID, toUserID string
	if leg.FromParty.UserID != nil {
		fromUserID = leg.FromParty.UserID.String()
	}
	if leg.ToParty.UserID != nil {
		toUserID = leg.ToParty.UserID.String()
	}

	return &transaction.Leg{
		Id:            leg.ID.String(),
		TransactionId: leg.TransactionID.String(),
		FromParty: &transaction.Party{
			Type:   partyTypeToProto(leg.FromParty.Type),
			UserId: fromUserID,
			Name:   leg.FromParty.Name,
		},
		ToParty: &transaction.Party{
			Type:   partyTypeToProto(leg.ToParty.Type),
			UserId: toUserID,
			Name:   leg.ToParty.Name,
		},
		Amount:    leg.Amount.String(),
		Currency:  leg.Currency,
		Direction: directionToProto(leg.Direction),
		Status:    statusToProto(leg.Status),
		CreatedAt: timestamppb.New(leg.CreatedAt),
	}
}

func transactionTypeToProto(t models.TransactionType) transaction.TransactionType {
	switch t {
	case models.TransactionTypeExpense:
		return transaction.TransactionType_TX_TYPE_EXPENSE
	case models.TransactionTypeIncome:
		return transaction.TransactionType_TX_TYPE_INCOME
	case models.TransactionTypeTransfer:
		return transaction.TransactionType_TX_TYPE_TRANSFER
	case models.TransactionTypeAASplit:
		return transaction.TransactionType_TX_TYPE_AA_SPLIT
	case models.TransactionTypeExchange:
		return transaction.TransactionType_TX_TYPE_EXCHANGE
	case models.TransactionTypeRepayment:
		return transaction.TransactionType_TX_TYPE_REPAYMENT
	default:
		return transaction.TransactionType_TX_TYPE_UNSPECIFIED
	}
}

func partyTypeToProto(t models.PartyType) transaction.PartyType {
	switch t {
	case models.PartyTypeUser:
		return transaction.PartyType_PARTY_TYPE_USER
	case models.PartyTypeExternal:
		return transaction.PartyType_PARTY_TYPE_EXTERNAL
	default:
		return transaction.PartyType_PARTY_TYPE_UNSPECIFIED
	}
}

func directionToProto(d models.Direction) transaction.Direction {
	switch d {
	case models.DirectionExpense:
		return transaction.Direction_DIR_EXPENSE
	case models.DirectionIncome:
		return transaction.Direction_DIR_INCOME
	case models.DirectionReceivable:
		return transaction.Direction_DIR_RECEIVABLE
	case models.DirectionPayable:
		return transaction.Direction_DIR_PAYABLE
	case models.DirectionWaive:
		return transaction.Direction_DIR_WAIVE
	default:
		return transaction.Direction_DIR_UNSPECIFIED
	}
}

func statusToProto(s models.TransactionStatus) transaction.TransactionStatus {
	switch s {
	case models.TransactionStatusPending:
		return transaction.TransactionStatus_TX_STATUS_PENDING
	case models.TransactionStatusCompleted:
		return transaction.TransactionStatus_TX_STATUS_COMPLETED
	case models.TransactionStatusCancelled:
		return transaction.TransactionStatus_TX_STATUS_CANCELLED
	default:
		return transaction.TransactionStatus_TX_STATUS_UNSPECIFIED
	}
}
