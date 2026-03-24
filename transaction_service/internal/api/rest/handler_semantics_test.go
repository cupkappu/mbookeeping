package rest

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/mbookeeping/transaction_service/internal/models"
	"github.com/mbookeeping/transaction_service/internal/repository"
	"github.com/mbookeeping/transaction_service/internal/service"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestGetBalanceExcludesCompletedTransfersFromOperatingSummary(t *testing.T) {
	repo := repository.NewMockTransactionRepository()
	svc := service.NewTransactionService(repo, nil, nil, zap.NewNop())
	handler := NewHandler(svc)

	tenantID := uuid.New()
	userID := uuid.New()
	otherUserID := uuid.New()
	now := time.Date(2026, time.March, 24, 10, 0, 0, 0, time.UTC)

	require.NoError(t, repo.Create(context.Background(), &models.Transaction{
		ID:         uuid.New(),
		TenantID:   tenantID,
		UserID:     userID,
		Type:       models.TransactionTypeExpense,
		Status:     models.TransactionStatusCompleted,
		OccurredAt: now,
		CreatedAt:  now,
		UpdatedAt:  now,
		Legs: []*models.Leg{
			{
				ID:        uuid.New(),
				FromParty: models.Party{Type: models.PartyTypeUser, UserID: &userID},
				ToParty:   models.Party{Type: models.PartyTypeExternal, Name: "Merchant"},
				Amount:    decimal.NewFromInt(120),
				Currency:  "HKD",
				Direction: models.DirectionExpense,
				Status:    models.TransactionStatusCompleted,
				CreatedAt: now,
			},
		},
	}))
	require.NoError(t, repo.Create(context.Background(), &models.Transaction{
		ID:         uuid.New(),
		TenantID:   tenantID,
		UserID:     userID,
		Type:       models.TransactionTypeIncome,
		Status:     models.TransactionStatusCompleted,
		OccurredAt: now,
		CreatedAt:  now,
		UpdatedAt:  now,
		Legs: []*models.Leg{
			{
				ID:        uuid.New(),
				FromParty: models.Party{Type: models.PartyTypeExternal, Name: "Employer"},
				ToParty:   models.Party{Type: models.PartyTypeUser, UserID: &userID},
				Amount:    decimal.NewFromInt(500),
				Currency:  "HKD",
				Direction: models.DirectionIncome,
				Status:    models.TransactionStatusCompleted,
				CreatedAt: now,
			},
		},
	}))
	require.NoError(t, repo.Create(context.Background(), &models.Transaction{
		ID:         uuid.New(),
		TenantID:   tenantID,
		UserID:     userID,
		Type:       models.TransactionTypeTransfer,
		Status:     models.TransactionStatusCompleted,
		OccurredAt: now,
		CreatedAt:  now,
		UpdatedAt:  now,
		Legs: []*models.Leg{
			{
				ID:        uuid.New(),
				FromParty: models.Party{Type: models.PartyTypeUser, UserID: &userID},
				ToParty:   models.Party{Type: models.PartyTypeUser, UserID: &otherUserID},
				Amount:    decimal.NewFromInt(75),
				Currency:  "HKD",
				Direction: models.DirectionExpense,
				Status:    models.TransactionStatusCompleted,
				CreatedAt: now,
			},
		},
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/transactions/balance", nil)
	req = req.WithContext(context.WithValue(req.Context(), "tenant_id", tenantID))
	req = req.WithContext(context.WithValue(req.Context(), "user_id", userID))
	recorder := httptest.NewRecorder()

	handler.GetBalance(recorder, req)

	require.Equal(t, http.StatusOK, recorder.Code)
	var response BalanceResponse
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &response))
	assert.Equal(t, "500", response.Income)
	assert.Equal(t, "120", response.Expense)
	assert.Equal(t, "380", response.Total)
}

func TestGetMonthlyStatsExcludesCompletedTransfersFromOperatingSummary(t *testing.T) {
	repo := repository.NewMockTransactionRepository()
	svc := service.NewTransactionService(repo, nil, nil, zap.NewNop())
	handler := NewHandler(svc)

	tenantID := uuid.New()
	userID := uuid.New()
	otherUserID := uuid.New()
	now := time.Date(2026, time.March, 24, 10, 0, 0, 0, time.UTC)

	require.NoError(t, repo.Create(context.Background(), &models.Transaction{
		ID:         uuid.New(),
		TenantID:   tenantID,
		UserID:     userID,
		Type:       models.TransactionTypeExpense,
		Status:     models.TransactionStatusCompleted,
		OccurredAt: now,
		CreatedAt:  now,
		UpdatedAt:  now,
		Legs: []*models.Leg{
			{
				ID:        uuid.New(),
				FromParty: models.Party{Type: models.PartyTypeUser, UserID: &userID},
				ToParty:   models.Party{Type: models.PartyTypeExternal, Name: "Merchant"},
				Amount:    decimal.NewFromInt(120),
				Currency:  "HKD",
				Direction: models.DirectionExpense,
				Status:    models.TransactionStatusCompleted,
				CreatedAt: now,
			},
		},
	}))
	require.NoError(t, repo.Create(context.Background(), &models.Transaction{
		ID:         uuid.New(),
		TenantID:   tenantID,
		UserID:     userID,
		Type:       models.TransactionTypeIncome,
		Status:     models.TransactionStatusCompleted,
		OccurredAt: now,
		CreatedAt:  now,
		UpdatedAt:  now,
		Legs: []*models.Leg{
			{
				ID:        uuid.New(),
				FromParty: models.Party{Type: models.PartyTypeExternal, Name: "Employer"},
				ToParty:   models.Party{Type: models.PartyTypeUser, UserID: &userID},
				Amount:    decimal.NewFromInt(500),
				Currency:  "HKD",
				Direction: models.DirectionIncome,
				Status:    models.TransactionStatusCompleted,
				CreatedAt: now,
			},
		},
	}))
	require.NoError(t, repo.Create(context.Background(), &models.Transaction{
		ID:         uuid.New(),
		TenantID:   tenantID,
		UserID:     userID,
		Type:       models.TransactionTypeTransfer,
		Status:     models.TransactionStatusCompleted,
		OccurredAt: now,
		CreatedAt:  now,
		UpdatedAt:  now,
		Legs: []*models.Leg{
			{
				ID:        uuid.New(),
				FromParty: models.Party{Type: models.PartyTypeUser, UserID: &userID},
				ToParty:   models.Party{Type: models.PartyTypeUser, UserID: &otherUserID},
				Amount:    decimal.NewFromInt(75),
				Currency:  "HKD",
				Direction: models.DirectionExpense,
				Status:    models.TransactionStatusCompleted,
				CreatedAt: now,
			},
		},
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/transactions/monthly-stats?month=2026-03", nil)
	req = req.WithContext(context.WithValue(req.Context(), "tenant_id", tenantID))
	req = req.WithContext(context.WithValue(req.Context(), "user_id", userID))
	recorder := httptest.NewRecorder()

	handler.GetMonthlyStats(recorder, req)

	require.Equal(t, http.StatusOK, recorder.Code)
	var response MonthlyStatsResponse
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &response))
	require.Len(t, response.Stats, 1)
	assert.Equal(t, "2026-03", response.Stats[0].Month)
	assert.Equal(t, "500", response.Stats[0].Income)
	assert.Equal(t, "120", response.Stats[0].Expense)
	assert.Equal(t, "380", response.Stats[0].Net)
}

func TestBuildCreateInputExplicitFieldsAndLegacyMetadata(t *testing.T) {
	userID := uuid.New()
	explicitCategoryID := uuid.New()
	legacyCategoryID := uuid.New()
	occurredAtRaw := "2026-03-14T08:30:00Z"
	metadata := `{"note":"lunch","category_id":"` + legacyCategoryID.String() + `","date":"2026-03-01","source_account_id":"legacy-source","destination_account_id":"legacy-destination"}`
	amount := 123.45

	input, err := buildCreateInput(CreateTransactionRequest{
		Type:                 "expense",
		Description:          "Lunch",
		Currency:             "hkd",
		Amount:               &amount,
		CategoryID:           stringPtr(explicitCategoryID.String()),
		OccurredAt:           &occurredAtRaw,
		Metadata:             &metadata,
		SourceAccountID:      stringPtr("explicit-source"),
		DestinationAccountID: stringPtr("explicit-destination"),
	}, userID)
	require.NoError(t, err)

	require.NotNil(t, input.CategoryID)
	assert.Equal(t, explicitCategoryID, *input.CategoryID)
	require.NotNil(t, input.OccurredAt)
	assert.True(t, input.OccurredAt.Equal(time.Date(2026, time.March, 14, 8, 30, 0, 0, time.UTC)))
	require.NotNil(t, input.SourceAccountID)
	assert.Equal(t, "explicit-source", *input.SourceAccountID)
	require.NotNil(t, input.DestinationAccountID)
	assert.Equal(t, "explicit-destination", *input.DestinationAccountID)

	require.NotNil(t, input.Metadata)
	var payload map[string]string
	require.NoError(t, json.Unmarshal([]byte(*input.Metadata), &payload))
	assert.Equal(t, "lunch", payload["note"])
	assert.Equal(t, explicitCategoryID.String(), payload["category_id"])
	assert.Equal(t, "2026-03-14", payload["date"])
	assert.Equal(t, "explicit-source", payload["source_account_id"])
	assert.Equal(t, "explicit-destination", payload["destination_account_id"])
}

func TestBuildCreateInputFallsBackToLegacyMetadataFields(t *testing.T) {
	userID := uuid.New()
	legacyCategoryID := uuid.New()
	metadata := `{"category_id":"` + legacyCategoryID.String() + `","date":"2026-03-21","source_account_id":"legacy-source","destination_account_id":"legacy-destination"}`
	amount := 99.0

	input, err := buildCreateInput(CreateTransactionRequest{
		Type:        "EXPENSE",
		Description: "Legacy",
		Currency:    "HKD",
		Amount:      &amount,
		Metadata:    &metadata,
	}, userID)
	require.NoError(t, err)

	require.NotNil(t, input.CategoryID)
	assert.Equal(t, legacyCategoryID, *input.CategoryID)
	require.NotNil(t, input.OccurredAt)
	assert.True(t, input.OccurredAt.Equal(time.Date(2026, time.March, 21, 0, 0, 0, 0, time.UTC)))
	require.NotNil(t, input.SourceAccountID)
	assert.Equal(t, "legacy-source", *input.SourceAccountID)
	require.NotNil(t, input.DestinationAccountID)
	assert.Equal(t, "legacy-destination", *input.DestinationAccountID)
}

func TestBuildCreateInputAcceptsFromToAccountAliases(t *testing.T) {
	userID := uuid.New()
	metadata := `{"from_account_id":"legacy-from","to_account_id":"legacy-to"}`
	amount := 55.0

	input, err := buildCreateInput(CreateTransactionRequest{
		Type:          "TRANSFER",
		Description:   "Alias transfer",
		Currency:      "HKD",
		Amount:        &amount,
		Metadata:      &metadata,
		FromAccountID: stringPtr("explicit-from"),
		ToAccountID:   stringPtr("explicit-to"),
		Legs: []CreateLegRequest{
			{
				FromPartyType: "USER",
				ToPartyType:   "USER",
				Amount:        "55",
				Direction:     "EXPENSE",
			},
		},
	}, userID)
	require.NoError(t, err)
	require.NotNil(t, input.SourceAccountID)
	require.NotNil(t, input.DestinationAccountID)
	assert.Equal(t, "explicit-from", *input.SourceAccountID)
	assert.Equal(t, "explicit-to", *input.DestinationAccountID)

	require.NotNil(t, input.Metadata)
	var payload map[string]string
	require.NoError(t, json.Unmarshal([]byte(*input.Metadata), &payload))
	assert.Equal(t, "explicit-from", payload["source_account_id"])
	assert.Equal(t, "explicit-to", payload["destination_account_id"])
	assert.Equal(t, "explicit-from", payload["from_account_id"])
	assert.Equal(t, "explicit-to", payload["to_account_id"])
}

func TestBuildCreateInputSupportsTransferDestinationOverride(t *testing.T) {
	userID := uuid.New()
	amount := 100.0
	destinationAmount := 780.0

	input, err := buildCreateInput(CreateTransactionRequest{
		Type:                 "TRANSFER",
		Description:          "FX transfer",
		Currency:             "USD",
		Amount:               &amount,
		DestinationAmount:    &destinationAmount,
		DestinationCurrency:  stringPtr("HKD"),
		SourceAccountID:      stringPtr("source-1"),
		DestinationAccountID: stringPtr("destination-1"),
	}, userID)
	require.NoError(t, err)
	require.Len(t, input.Legs, 1)
	assert.Equal(t, models.TransactionTypeTransfer, input.Type)
	assert.True(t, input.Legs[0].Amount.Equal(decimal.RequireFromString("100")))

	require.NotNil(t, input.Metadata)
	var payload map[string]string
	require.NoError(t, json.Unmarshal([]byte(*input.Metadata), &payload))
	assert.Equal(t, "780", payload["destination_amount"])
	assert.Equal(t, "HKD", payload["destination_currency"])
}

func TestBuildCreateInputRejectsSameCurrencyTransferMismatch(t *testing.T) {
	userID := uuid.New()
	amount := 100.0
	destinationAmount := 98.0

	_, err := buildCreateInput(CreateTransactionRequest{
		Type:                 "TRANSFER",
		Description:          "Mismatch transfer",
		Currency:             "HKD",
		Amount:               &amount,
		DestinationAmount:    &destinationAmount,
		DestinationCurrency:  stringPtr("HKD"),
		SourceAccountID:      stringPtr("source-1"),
		DestinationAccountID: stringPtr("destination-1"),
	}, userID)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "same-currency transfers must use identical source and destination amounts")
}

func TestBuildCreateInputRejectsInvalidLegacyCategoryID(t *testing.T) {
	userID := uuid.New()
	metadata := `{"category_id":"not-a-uuid"}`
	amount := 10.0

	_, err := buildCreateInput(CreateTransactionRequest{
		Type:     "EXPENSE",
		Currency: "HKD",
		Amount:   &amount,
		Metadata: &metadata,
	}, userID)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid category_id")
}

func TestTransactionToResponseFallsBackToLegacyMetadata(t *testing.T) {
	tenantID := uuid.New()
	userID := uuid.New()
	metadata := `{"category_id":"` + uuid.NewString() + `","journal_entry_id":"journal-legacy","source_account_id":"acc-source","destination_account_id":"acc-destination"}`
	createdAt := time.Date(2026, time.March, 1, 12, 0, 0, 0, time.UTC)

	resp := transactionToResponse(&models.Transaction{
		ID:          uuid.New(),
		TenantID:    tenantID,
		UserID:      userID,
		Type:        models.TransactionTypeExpense,
		Status:      models.TransactionStatusPending,
		Metadata:    &metadata,
		CreatedAt:   createdAt,
		UpdatedAt:   createdAt,
		OccurredAt:  time.Time{},
		Description: "Legacy metadata tx",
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
				CreatedAt:     createdAt,
			},
		},
	})

	require.NotNil(t, resp.CategoryID)
	assert.NotEmpty(t, *resp.CategoryID)
	require.NotNil(t, resp.JournalEntryID)
	assert.Equal(t, "journal-legacy", *resp.JournalEntryID)
	require.NotNil(t, resp.SourceAccountID)
	assert.Equal(t, "acc-source", *resp.SourceAccountID)
	require.NotNil(t, resp.DestinationAccountID)
	assert.Equal(t, "acc-destination", *resp.DestinationAccountID)
	assert.True(t, resp.OccurredAt.Equal(createdAt))
}

func TestTransactionToResponseExposesSettlementOverrides(t *testing.T) {
	tenantID := uuid.New()
	userID := uuid.New()
	createdAt := time.Date(2026, time.March, 2, 9, 0, 0, 0, time.UTC)
	metadata := `{"source_amount":"624.50","source_currency":"HKD","destination_amount":"780.00","destination_currency":"HKD"}`

	resp := transactionToResponse(&models.Transaction{
		ID:          uuid.New(),
		TenantID:    tenantID,
		UserID:      userID,
		Type:        models.TransactionTypeTransfer,
		Status:      models.TransactionStatusCompleted,
		Metadata:    &metadata,
		CreatedAt:   createdAt,
		UpdatedAt:   createdAt,
		Description: "FX transfer",
		Legs: []*models.Leg{
			{
				ID:            uuid.New(),
				TransactionID: uuid.New(),
				FromParty:     models.Party{Type: models.PartyTypeUser},
				ToParty:       models.Party{Type: models.PartyTypeUser},
				Amount:        decimal.RequireFromString("100"),
				Currency:      "USD",
				Direction:     models.DirectionExpense,
				Status:        models.TransactionStatusCompleted,
				CreatedAt:     createdAt,
			},
		},
	})

	require.NotNil(t, resp.SourceAmount)
	require.NotNil(t, resp.SourceCurrency)
	require.NotNil(t, resp.DestinationAmount)
	require.NotNil(t, resp.DestinationCurrency)
	assert.Equal(t, 624.5, *resp.SourceAmount)
	assert.Equal(t, "HKD", *resp.SourceCurrency)
	assert.Equal(t, 780.0, *resp.DestinationAmount)
	assert.Equal(t, "HKD", *resp.DestinationCurrency)
}

func TestDeleteTransactionReturnsConflictForCompletedTransaction(t *testing.T) {
	repo := repository.NewMockTransactionRepository()
	svc := service.NewTransactionService(repo, nil, nil, zap.NewNop())
	handler := NewHandler(svc)

	tenantID := uuid.New()
	userID := uuid.New()
	toUserID := uuid.New()

	tx, err := svc.Create(context.Background(), tenantID, userID, service.CreateTransactionInput{
		Type:        models.TransactionTypeExchange,
		Description: "exchange",
		Currency:    "HKD",
		Legs: []service.CreateLegInput{
			{
				FromPartyType:   models.PartyTypeUser,
				FromPartyUserID: &userID,
				ToPartyType:     models.PartyTypeUser,
				ToPartyUserID:   &toUserID,
				Amount:          decimal.NewFromInt(88),
				Direction:       models.DirectionExpense,
			},
			{
				FromPartyType:   models.PartyTypeUser,
				FromPartyUserID: &toUserID,
				ToPartyType:     models.PartyTypeUser,
				ToPartyUserID:   &userID,
				Amount:          decimal.NewFromInt(88),
				Direction:       models.DirectionIncome,
			},
		},
	})
	require.NoError(t, err)

	_, err = svc.Complete(context.Background(), tenantID, tx.ID)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/transactions/"+tx.ID.String(), nil)
	req = req.WithContext(context.WithValue(req.Context(), "tenant_id", tenantID))
	routeCtx := chi.NewRouteContext()
	routeCtx.URLParams.Add("id", tx.ID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, routeCtx))
	recorder := httptest.NewRecorder()

	handler.DeleteTransaction(recorder, req)

	assert.Equal(t, http.StatusConflict, recorder.Code)
	assert.Contains(t, recorder.Body.String(), "only pending transactions can be cancelled")
}

func stringPtr(value string) *string {
	return &value
}
