package grpchandler

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/mbookeeping/transaction_service/api/proto/transaction"
	"github.com/mbookeeping/transaction_service/internal/models"
	"github.com/mbookeeping/transaction_service/internal/repository"
	"github.com/mbookeeping/transaction_service/internal/service"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestTransactionToProtoUsesExplicitFields(t *testing.T) {
	categoryID := uuid.New()
	journalEntryID := "journal-explicit"
	occurredAt := time.Date(2026, time.March, 10, 9, 30, 0, 0, time.UTC)
	completedAt := time.Date(2026, time.March, 11, 12, 0, 0, 0, time.UTC)

	protoTx := transactionToProto(&models.Transaction{
		ID:             uuid.New(),
		TenantID:       uuid.New(),
		UserID:         uuid.New(),
		Type:           models.TransactionTypeExpense,
		Status:         models.TransactionStatusCompleted,
		Description:    "explicit",
		CategoryID:     &categoryID,
		JournalEntryID: &journalEntryID,
		OccurredAt:     occurredAt,
		CompletedAt:    &completedAt,
		CreatedAt:      occurredAt.Add(-time.Hour),
		UpdatedAt:      completedAt,
		Legs: []*models.Leg{
			{
				ID:            uuid.New(),
				TransactionID: uuid.New(),
				FromParty:     models.Party{Type: models.PartyTypeUser},
				ToParty:       models.Party{Type: models.PartyTypeExternal},
				Amount:        decimal.NewFromInt(100),
				Currency:      "HKD",
				Direction:     models.DirectionExpense,
				Status:        models.TransactionStatusPending,
				CreatedAt:     occurredAt,
			},
		},
	})

	assert.Equal(t, categoryID.String(), protoTx.CategoryId)
	assert.Equal(t, journalEntryID, protoTx.JournalEntryId)
	assert.True(t, protoTx.OccurredAt.AsTime().Equal(occurredAt))
	require.NotNil(t, protoTx.CompletedAt)
	assert.True(t, protoTx.CompletedAt.AsTime().Equal(completedAt))
}

func TestTransactionToProtoFallsBackToMetadata(t *testing.T) {
	createdAt := time.Date(2026, time.March, 1, 8, 0, 0, 0, time.UTC)
	categoryID := uuid.New()
	metadata := `{"category_id":"` + categoryID.String() + `","journal_entry_id":"journal-legacy","source_account_id":"acc-source","destination_account_id":"acc-destination"}`

	protoTx := transactionToProto(&models.Transaction{
		ID:          uuid.New(),
		TenantID:    uuid.New(),
		UserID:      uuid.New(),
		Type:        models.TransactionTypeExpense,
		Status:      models.TransactionStatusPending,
		Description: "legacy",
		Metadata:    &metadata,
		CreatedAt:   createdAt,
		UpdatedAt:   createdAt,
		Legs: []*models.Leg{
			{
				ID:            uuid.New(),
				TransactionID: uuid.New(),
				FromParty:     models.Party{Type: models.PartyTypeUser},
				ToParty:       models.Party{Type: models.PartyTypeExternal},
				Amount:        decimal.NewFromInt(66),
				Currency:      "HKD",
				Direction:     models.DirectionExpense,
				Status:        models.TransactionStatusPending,
				CreatedAt:     createdAt,
			},
		},
	})

	assert.Equal(t, categoryID.String(), protoTx.CategoryId)
	assert.Equal(t, "journal-legacy", protoTx.JournalEntryId)
	assert.Equal(t, "acc-source", protoTx.SourceAccountId)
	assert.Equal(t, "acc-destination", protoTx.DestinationAccountId)
	assert.True(t, protoTx.OccurredAt.AsTime().Equal(createdAt))
	assert.Nil(t, protoTx.CompletedAt)
}

func TestExtractOccurredAtPrimaryAndLegacyFallback(t *testing.T) {
	primary := timestamppb.New(time.Date(2026, time.March, 20, 10, 0, 0, 0, time.UTC))
	legacy := `{"date":"2026-03-21"}`

	occurred := extractOccurredAt(primary, legacy)
	require.NotNil(t, occurred)
	assert.True(t, occurred.Equal(primary.AsTime()))

	occurred = extractOccurredAt(nil, legacy)
	require.NotNil(t, occurred)
	assert.True(t, occurred.Equal(time.Date(2026, time.March, 21, 0, 0, 0, 0, time.UTC)))
}

func TestCancelTransactionReturnsConflictForCompleted(t *testing.T) {
	repo := repository.NewMockTransactionRepository()
	svc := service.NewTransactionService(repo, nil, nil, zap.NewNop())
	server := NewTransactionServer(svc, zap.NewNop())

	ctx := context.Background()
	tenantID := uuid.New()
	userID := uuid.New()
	toUserID := uuid.New()

	tx, err := svc.Create(ctx, tenantID, userID, service.CreateTransactionInput{
		Type:        models.TransactionTypeExchange,
		Description: "exchange",
		Currency:    "HKD",
		Legs: []service.CreateLegInput{
			{
				FromPartyType:   models.PartyTypeUser,
				FromPartyUserID: &userID,
				ToPartyType:     models.PartyTypeUser,
				ToPartyUserID:   &toUserID,
				Amount:          decimal.NewFromInt(50),
				Direction:       models.DirectionExpense,
			},
			{
				FromPartyType:   models.PartyTypeUser,
				FromPartyUserID: &toUserID,
				ToPartyType:     models.PartyTypeUser,
				ToPartyUserID:   &userID,
				Amount:          decimal.NewFromInt(50),
				Direction:       models.DirectionIncome,
			},
		},
	})
	require.NoError(t, err)

	_, err = svc.Complete(ctx, tenantID, tx.ID)
	require.NoError(t, err)

	resp, err := server.CancelTransaction(ctx, &transaction.CancelTransactionRequest{
		TenantId:      tenantID.String(),
		TransactionId: tx.ID.String(),
	})
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Contains(t, resp.ErrorMessage, "conflict:")
	assert.Contains(t, resp.ErrorMessage, "only pending transactions can be cancelled")
}
