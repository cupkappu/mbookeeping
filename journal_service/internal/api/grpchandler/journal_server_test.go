package grpchandler

import (
	"context"
	"testing"

	"github.com/mbookeeping/journal_service/api/proto/journal"
	"github.com/mbookeeping/journal_service/internal/models"
	"github.com/mbookeeping/journal_service/internal/service"
	"github.com/mbookeeping/journal_service/tests/mocks"
	"github.com/mbookeeping/pkg/security"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestResolveTenantID(t *testing.T) {
	t.Run("uses authenticated tenant when request omits tenant id", func(t *testing.T) {
		ctx := security.WithTenantID(context.Background(), "tenant-a")

		tenantID, err := resolveTenantID(ctx, "")
		require.NoError(t, err)
		assert.Equal(t, "tenant-a", tenantID)
	})

	t.Run("rejects mismatched requested tenant", func(t *testing.T) {
		ctx := security.WithTenantID(context.Background(), "tenant-a")

		_, err := resolveTenantID(ctx, "tenant-b")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "tenant id does not match authenticated tenant")
	})

	t.Run("rejects unauthenticated requests even when tenant id is supplied", func(t *testing.T) {
		_, err := resolveTenantID(context.Background(), "tenant-a")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "authenticated tenant is required")
	})
}

func TestGetJournalEntryRejectsTenantSelectionWithoutAuthContext(t *testing.T) {
	server := NewJournalServer(nil, zap.NewNop())

	resp, err := server.GetJournalEntry(context.Background(), &journal.GetJournalEntryRequest{
		TenantId: "tenant-a",
		EntryId:  "entry-1",
	})

	require.NoError(t, err)
	assert.False(t, resp.Found)
	assert.Equal(t, "authenticated tenant is required", resp.ErrorMessage)
}

func TestPostTransactionEffect(t *testing.T) {
	t.Run("posts expense transaction through service", func(t *testing.T) {
		entryRepo := mocks.NewMockJournalEntryRepository()
		accountRepo := mocks.NewMockAccountRepository()
		tenantRepo := mocks.NewMockTenantRepository()
		server := NewJournalServer(service.NewJournalEntryService(entryRepo, accountRepo), zap.NewNop()).WithTenantRepository(tenantRepo)
		require.NoError(t, accountRepo.Create(context.Background(), mocks.CreateTestAccount("acc-cash", "1010", "Cash", models.AccountTypeAsset, "HKD")))
		requestCtx := metadata.NewIncomingContext(
			security.WithTenantID(context.Background(), "tenant-a"),
			metadata.Pairs("x-source-account-id", "acc-cash"),
		)

		resp, err := server.PostTransactionEffect(
			requestCtx,
			&journal.PostTransactionEffectRequest{
				TenantId:        "tenant-a",
				TransactionId:   "tx-expense",
				TransactionType: "EXPENSE",
				OccurredAt:      timestamppb.Now(),
				Description:     "Taxi",
				Currency:        "HKD",
				Legs: []*journal.TransactionEffectLegProto{
					{
						FromPartyType: "USER",
						ToPartyType:   "EXTERNAL",
						Direction:     "EXPENSE",
						Amount:        "80",
					},
				},
			},
		)

		require.NoError(t, err)
		require.NotNil(t, resp)
		assert.Empty(t, resp.ErrorMessage)
		assert.False(t, resp.Skipped)
		require.NotNil(t, resp.Entry)
		assert.Equal(t, "txn-tx-expense", resp.Entry.Id)
		assert.Equal(t, "POSTED", resp.Entry.Status)
		assert.Len(t, resp.Entry.Lines, 2)
		tenant, err := tenantRepo.GetByID(context.Background(), "tenant-a")
		require.NoError(t, err)
		require.NotNil(t, tenant)
	})

	t.Run("rejects invalid leg amount format", func(t *testing.T) {
		server := NewJournalServer(nil, zap.NewNop())

		resp, err := server.PostTransactionEffect(
			security.WithTenantID(context.Background(), "tenant-a"),
			&journal.PostTransactionEffectRequest{
				TenantId: "tenant-a",
				Legs: []*journal.TransactionEffectLegProto{
					{Amount: "not-a-decimal"},
				},
			},
		)

		require.NoError(t, err)
		require.NotNil(t, resp)
		assert.Equal(t, "invalid amount format", resp.ErrorMessage)
	})

	t.Run("returns validation error when occurred_at is missing", func(t *testing.T) {
		entryRepo := mocks.NewMockJournalEntryRepository()
		accountRepo := mocks.NewMockAccountRepository()
		server := NewJournalServer(service.NewJournalEntryService(entryRepo, accountRepo), zap.NewNop())

		resp, err := server.PostTransactionEffect(
			security.WithTenantID(context.Background(), "tenant-a"),
			&journal.PostTransactionEffectRequest{
				TenantId:        "tenant-a",
				TransactionId:   "tx-missing-date",
				TransactionType: "EXPENSE",
				Description:     "Missing date",
				Currency:        "HKD",
				Legs: []*journal.TransactionEffectLegProto{
					{
						FromPartyType: "USER",
						ToPartyType:   "EXTERNAL",
						Direction:     "EXPENSE",
						Amount:        "10",
					},
				},
			},
		)

		require.NoError(t, err)
		require.NotNil(t, resp)
		assert.Contains(t, resp.ErrorMessage, "entry date is required")
	})

	t.Run("posts transfer into explicit source and destination accounts", func(t *testing.T) {
		entryRepo := mocks.NewMockJournalEntryRepository()
		accountRepo := mocks.NewMockAccountRepository()
		tenantRepo := mocks.NewMockTenantRepository()
		server := NewJournalServer(service.NewJournalEntryService(entryRepo, accountRepo), zap.NewNop()).WithTenantRepository(tenantRepo)

		require.NoError(t, accountRepo.Create(context.Background(), mocks.CreateTestAccount("acc-source", "1010", "Wallet", models.AccountTypeAsset, "HKD")))
		require.NoError(t, accountRepo.Create(context.Background(), mocks.CreateTestAccount("acc-destination", "1020", "Bank", models.AccountTypeAsset, "HKD")))

		ctx := security.WithTenantID(context.Background(), "tenant-a")
		ctx = metadata.NewIncomingContext(ctx, metadata.Pairs(
			"x-source-account-id", "acc-source",
			"x-destination-account-id", "acc-destination",
		))

		resp, err := server.PostTransactionEffect(ctx, &journal.PostTransactionEffectRequest{
			TenantId:        "tenant-a",
			TransactionId:   "tx-transfer",
			TransactionType: "TRANSFER",
			OccurredAt:      timestamppb.Now(),
			Description:     "Transfer",
			Currency:        "HKD",
			Legs: []*journal.TransactionEffectLegProto{
				{
					FromPartyType: "USER",
					ToPartyType:   "USER",
					Direction:     "EXPENSE",
					Amount:        "50",
				},
			},
		})

		require.NoError(t, err)
		require.NotNil(t, resp)
		assert.Empty(t, resp.ErrorMessage)
		assert.False(t, resp.Skipped)
		require.NotNil(t, resp.Entry)
		assert.Equal(t, "txn-tx-transfer", resp.Entry.Id)

		source, err := accountRepo.GetByID(context.Background(), "acc-source")
		require.NoError(t, err)
		require.NotNil(t, source)
		assert.True(t, source.Balance.Equal(decimal.NewFromInt(-50)))

		destination, err := accountRepo.GetByID(context.Background(), "acc-destination")
		require.NoError(t, err)
		require.NotNil(t, destination)
		assert.True(t, destination.Balance.Equal(decimal.NewFromInt(50)))
	})

	t.Run("posts cross-currency transfer using destination metadata", func(t *testing.T) {
		entryRepo := mocks.NewMockJournalEntryRepository()
		accountRepo := mocks.NewMockAccountRepository()
		tenantRepo := mocks.NewMockTenantRepository()
		server := NewJournalServer(service.NewJournalEntryService(entryRepo, accountRepo), zap.NewNop()).WithTenantRepository(tenantRepo)

		require.NoError(t, accountRepo.Create(context.Background(), mocks.CreateTestAccount("acc-source-usd", "1013", "USD Wallet", models.AccountTypeAsset, "USD")))
		require.NoError(t, accountRepo.Create(context.Background(), mocks.CreateTestAccount("acc-destination-hkd", "1014", "HKD Bank", models.AccountTypeAsset, "HKD")))

		ctx := security.WithTenantID(context.Background(), "tenant-a")
		ctx = metadata.NewIncomingContext(ctx, metadata.Pairs(
			"x-source-account-id", "acc-source-usd",
			"x-destination-account-id", "acc-destination-hkd",
			"x-destination-amount", "780",
			"x-destination-currency", "HKD",
		))

		resp, err := server.PostTransactionEffect(ctx, &journal.PostTransactionEffectRequest{
			TenantId:        "tenant-a",
			TransactionId:   "tx-transfer-fx",
			TransactionType: "TRANSFER",
			OccurredAt:      timestamppb.Now(),
			Description:     "FX transfer",
			Currency:        "USD",
			Legs: []*journal.TransactionEffectLegProto{
				{
					FromPartyType: "USER",
					ToPartyType:   "USER",
					Direction:     "EXPENSE",
					Amount:        "100",
				},
			},
		})

		require.NoError(t, err)
		require.NotNil(t, resp)
		assert.Empty(t, resp.ErrorMessage)
		assert.False(t, resp.Skipped)
		require.NotNil(t, resp.Entry)
		assert.Equal(t, "txn-tx-transfer-fx", resp.Entry.Id)

		source, err := accountRepo.GetByID(context.Background(), "acc-source-usd")
		require.NoError(t, err)
		require.NotNil(t, source)
		assert.True(t, source.Balance.Equal(decimal.NewFromInt(-100)))

		destination, err := accountRepo.GetByID(context.Background(), "acc-destination-hkd")
		require.NoError(t, err)
		require.NotNil(t, destination)
		assert.True(t, destination.Balance.Equal(decimal.NewFromInt(780)))
	})
}
