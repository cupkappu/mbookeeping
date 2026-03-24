package client

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/mbookeeping/transaction_service/api/proto/transaction"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestConvertTransactionUsesExplicitFields(t *testing.T) {
	c := &TransactionGRPCClient{logger: zap.NewNop()}
	txID := uuid.New()
	userID := uuid.New()
	categoryID := uuid.New()
	occurredAt := time.Date(2026, time.March, 11, 9, 0, 0, 0, time.UTC)
	completedAt := time.Date(2026, time.March, 11, 10, 0, 0, 0, time.UTC)

	info, err := c.convertTransaction(&transaction.Transaction{
		Id:             txID.String(),
		UserId:         userID.String(),
		Description:    "explicit",
		Type:           transaction.TransactionType_TX_TYPE_EXPENSE,
		Status:         transaction.TransactionStatus_TX_STATUS_COMPLETED,
		CategoryId:     categoryID.String(),
		JournalEntryId: "journal-explicit",
		OccurredAt:     timestamppb.New(occurredAt),
		CompletedAt:    timestamppb.New(completedAt),
		CreatedAt:      timestamppb.New(occurredAt.Add(-time.Hour)),
		Legs: []*transaction.Leg{
			{
				Id:        uuid.NewString(),
				Amount:    "88",
				Currency:  "HKD",
				Direction: transaction.Direction_DIR_EXPENSE,
			},
		},
	})
	require.NoError(t, err)
	require.NotNil(t, info.CategoryID)
	require.NotNil(t, info.JournalEntryID)
	require.NotNil(t, info.CompletedAt)
	assert.Equal(t, categoryID, *info.CategoryID)
	assert.Equal(t, "journal-explicit", *info.JournalEntryID)
	assert.True(t, info.OccurredAt.Equal(occurredAt))
	assert.True(t, info.CompletedAt.Equal(completedAt))
	assert.Equal(t, "EXPENSE", info.Type)
	assert.Equal(t, "COMPLETED", info.Status)
}

func TestConvertTransactionFallsBackToMetadataAndCreatedAt(t *testing.T) {
	c := &TransactionGRPCClient{logger: zap.NewNop()}
	txID := uuid.New()
	userID := uuid.New()
	categoryID := uuid.New()
	createdAt := time.Date(2026, time.March, 5, 6, 0, 0, 0, time.UTC)
	metadata := `{"category_id":"` + categoryID.String() + `","journal_entry_id":"journal-legacy"}`

	info, err := c.convertTransaction(&transaction.Transaction{
		Id:          txID.String(),
		UserId:      userID.String(),
		Description: "legacy",
		Type:        transaction.TransactionType_TX_TYPE_INCOME,
		Status:      transaction.TransactionStatus_TX_STATUS_PENDING,
		Metadata:    metadata,
		CreatedAt:   timestamppb.New(createdAt),
		Legs: []*transaction.Leg{
			{
				Id:        uuid.NewString(),
				Amount:    "120",
				Currency:  "HKD",
				Direction: transaction.Direction_DIR_INCOME,
			},
		},
	})
	require.NoError(t, err)
	require.NotNil(t, info.CategoryID)
	require.NotNil(t, info.JournalEntryID)
	assert.Equal(t, categoryID, *info.CategoryID)
	assert.Equal(t, "journal-legacy", *info.JournalEntryID)
	assert.True(t, info.OccurredAt.Equal(createdAt))
	assert.Nil(t, info.CompletedAt)
	assert.Equal(t, "INCOME", info.Type)
	assert.Equal(t, "PENDING", info.Status)
}
