package client

import (
	"context"
	"errors"
	"testing"
	"time"

	journalpb "github.com/mbookeeping/journal_service/api/proto/journal"
	"github.com/mbookeeping/transaction_service/internal/models"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type stubJournalServiceClient struct {
	req  *journalpb.PostTransactionEffectRequest
	ctx  context.Context
	resp *journalpb.PostTransactionEffectResponse
	err  error
}

func (s *stubJournalServiceClient) PostTransactionEffect(ctx context.Context, in *journalpb.PostTransactionEffectRequest, _ ...grpc.CallOption) (*journalpb.PostTransactionEffectResponse, error) {
	s.ctx = ctx
	s.req = in
	return s.resp, s.err
}

func TestNormalizeJournalTarget(t *testing.T) {
	t.Run("keeps grpc target untouched", func(t *testing.T) {
		target, err := normalizeJournalTarget("journal_service:50052")
		require.NoError(t, err)
		assert.Equal(t, "journal_service:50052", target)
	})

	t.Run("maps legacy graphql endpoint to journal grpc port", func(t *testing.T) {
		t.Setenv("JOURNAL_GRPC_ADDR", "")

		target, err := normalizeJournalTarget("http://journal_service:8081/graphql")
		require.NoError(t, err)
		assert.Equal(t, "journal_service:50052", target)
	})

	t.Run("prefers explicit grpc env for legacy endpoint", func(t *testing.T) {
		t.Setenv("JOURNAL_GRPC_ADDR", "journal-grpc.internal:19090")

		target, err := normalizeJournalTarget("http://journal_service:8081/graphql")
		require.NoError(t, err)
		assert.Equal(t, "journal-grpc.internal:19090", target)
	})
}

func TestPostTransactionEffect(t *testing.T) {
	occurredAt := time.Date(2026, 3, 24, 8, 30, 0, 0, time.UTC)
	stub := &stubJournalServiceClient{
		resp: &journalpb.PostTransactionEffectResponse{
			Entry: &journalpb.JournalEntryProto{Id: "entry-1"},
		},
	}
	client := &JournalClient{client: stub}

	ctx := context.WithValue(context.Background(), "auth_token", "token-123")
	result, err := client.PostTransactionEffect(ctx, "tenant-1", &models.TransactionEffectInput{
		TransactionID:        "tx-1",
		TransactionType:      "EXPENSE",
		Description:          "Taxi",
		Currency:             "hkd",
		OccurredAt:           occurredAt,
		SourceAccountID:      "acc-source",
		DestinationAccountID: "acc-destination",
		DestinationAmount:    decimalPtr(decimal.RequireFromString("780.00")),
		DestinationCurrency:  "hkd",
		Legs: []models.TransactionEffectLegInput{
			{
				FromPartyType: "USER",
				ToPartyType:   "EXTERNAL",
				Direction:     "EXPENSE",
				Amount:        decimal.RequireFromString("88.50"),
			},
		},
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "entry-1", result.EntryID)
	assert.False(t, result.Skipped)

	require.NotNil(t, stub.req)
	assert.Equal(t, "tenant-1", stub.req.TenantId)
	assert.Equal(t, "tx-1", stub.req.TransactionId)
	assert.Equal(t, "EXPENSE", stub.req.TransactionType)
	assert.Equal(t, "Taxi", stub.req.Description)
	assert.Equal(t, "HKD", stub.req.Currency)
	require.NotNil(t, stub.req.OccurredAt)
	assert.True(t, stub.req.OccurredAt.AsTime().Equal(occurredAt))
	require.Len(t, stub.req.Legs, 1)
	assert.Equal(t, "USER", stub.req.Legs[0].FromPartyType)
	assert.Equal(t, "EXTERNAL", stub.req.Legs[0].ToPartyType)
	assert.Equal(t, "EXPENSE", stub.req.Legs[0].Direction)
	assert.Equal(t, "88.5", stub.req.Legs[0].Amount)

	md, ok := metadata.FromOutgoingContext(stub.ctx)
	require.True(t, ok)
	assert.Equal(t, []string{"Bearer token-123"}, md.Get("authorization"))
	assert.Equal(t, []string{"acc-source"}, md.Get("x-source-account-id"))
	assert.Equal(t, []string{"acc-source"}, md.Get("x-from-account-id"))
	assert.Equal(t, []string{"acc-destination"}, md.Get("x-destination-account-id"))
	assert.Equal(t, []string{"acc-destination"}, md.Get("x-to-account-id"))
	assert.Equal(t, []string{"780"}, md.Get("x-destination-amount"))
	assert.Equal(t, []string{"HKD"}, md.Get("x-destination-currency"))
}

func TestPostTransactionEffectReturnsSkippedResult(t *testing.T) {
	stub := &stubJournalServiceClient{
		resp: &journalpb.PostTransactionEffectResponse{
			Skipped: true,
		},
	}
	client := &JournalClient{client: stub}

	result, err := client.PostTransactionEffect(context.Background(), "tenant-1", &models.TransactionEffectInput{
		TransactionID:   "tx-transfer",
		TransactionType: "TRANSFER",
		Currency:        "HKD",
		OccurredAt:      time.Now().UTC(),
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.True(t, result.Skipped)
	assert.Empty(t, result.EntryID)
}

func TestPostTransactionEffectRejectsNilEffect(t *testing.T) {
	client := &JournalClient{client: &stubJournalServiceClient{}}

	_, err := client.PostTransactionEffect(context.Background(), "tenant-1", nil)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "transaction effect is required")
}

func TestPostTransactionEffectSurfacesErrors(t *testing.T) {
	t.Run("grpc transport error", func(t *testing.T) {
		client := &JournalClient{
			client: &stubJournalServiceClient{
				err: errors.New("connection refused"),
			},
		}

		_, err := client.PostTransactionEffect(context.Background(), "tenant-1", &models.TransactionEffectInput{
			TransactionID:   "tx-1",
			TransactionType: "EXPENSE",
			Currency:        "HKD",
			OccurredAt:      time.Now().UTC(),
		})

		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to post transaction effect")
		assert.Contains(t, err.Error(), "connection refused")
	})

	t.Run("journal service domain error", func(t *testing.T) {
		client := &JournalClient{
			client: &stubJournalServiceClient{
				resp: &journalpb.PostTransactionEffectResponse{
					ErrorMessage: "transaction effect is not supported",
				},
			},
		}

		_, err := client.PostTransactionEffect(context.Background(), "tenant-1", &models.TransactionEffectInput{
			TransactionID:   "tx-1",
			TransactionType: "UNKNOWN",
			Currency:        "HKD",
			OccurredAt:      time.Now().UTC(),
		})

		require.Error(t, err)
		assert.Contains(t, err.Error(), "journal service error")
		assert.Contains(t, err.Error(), "transaction effect is not supported")
	})
}

func decimalPtr(value decimal.Decimal) *decimal.Decimal {
	return &value
}
