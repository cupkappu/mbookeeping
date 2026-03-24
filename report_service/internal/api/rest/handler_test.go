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
	"github.com/mbookeeping/report_service/internal/client"
	"github.com/mbookeeping/report_service/internal/models"
	"github.com/mbookeeping/report_service/internal/service"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestReportHandlers_InvalidPeriodReturnsBadRequest(t *testing.T) {
	logger := zap.NewNop()
	svc := service.NewReportService(
		client.NewMockTransactionClient(),
		client.NewMockJournalClient(),
		client.NewMockCategoryClient(),
		logger,
	)
	handler := NewHandler(svc, logger)

	tests := []struct {
		name string
		path string
	}{
		{name: "summary", path: "/api/v1/reports/summary?period=bad"},
		{name: "aa", path: "/api/v1/reports/aa?period=bad"},
		{name: "trend", path: "/api/v1/reports/trend?period=bad&months=2"},
		{name: "by-category", path: "/api/v1/reports/by-category?period=bad&type=EXPENSE"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := chi.NewRouter()
			handler.RegisterRoutes(router)

			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			req = req.WithContext(context.WithValue(req.Context(), "tenant_id", uuid.New()))
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			assert.Equal(t, http.StatusBadRequest, rec.Code)
			assert.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
		})
	}
}

func TestGetTrendReport_InvalidMonthsReturnsBadRequest(t *testing.T) {
	logger := zap.NewNop()
	svc := service.NewReportService(
		client.NewMockTransactionClient(),
		client.NewMockJournalClient(),
		client.NewMockCategoryClient(),
		logger,
	)
	handler := NewHandler(svc, logger)

	router := chi.NewRouter()
	handler.RegisterRoutes(router)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/reports/trend?period=2026-03&months=99", nil)
	req = req.WithContext(context.WithValue(req.Context(), "tenant_id", uuid.New()))
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Contains(t, rec.Body.String(), "months must be between 1 and 24")
}

func TestReportHandlers_MissingTenantContextReturnsUnauthorized(t *testing.T) {
	logger := zap.NewNop()
	svc := service.NewReportService(
		client.NewMockTransactionClient(),
		client.NewMockJournalClient(),
		client.NewMockCategoryClient(),
		logger,
	)
	handler := NewHandler(svc, logger)

	tests := []struct {
		name string
		path string
	}{
		{name: "summary", path: "/api/v1/reports/summary?period=2026-03"},
		{name: "aa", path: "/api/v1/reports/aa?period=2026-03"},
		{name: "trend", path: "/api/v1/reports/trend?period=2026-03&months=2"},
		{name: "by-category", path: "/api/v1/reports/by-category?period=2026-03&type=EXPENSE"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := chi.NewRouter()
			handler.RegisterRoutes(router)

			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			assert.Equal(t, http.StatusUnauthorized, rec.Code)
			assert.Equal(t, "DENY", rec.Header().Get("X-Frame-Options"))
			assert.Equal(t, "no-referrer", rec.Header().Get("Referrer-Policy"))

			var resp APIError
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
			assert.Equal(t, ErrCodeUnauthorized, resp.Code)
		})
	}
}

func TestGetSummaryReport_Smoke(t *testing.T) {
	logger := zap.NewNop()
	txClient := client.NewMockTransactionClient()
	journalClient := client.NewMockJournalClient()
	categoryClient := client.NewMockCategoryClient()
	svc := service.NewReportService(txClient, journalClient, categoryClient, logger)
	handler := NewHandler(svc, logger)
	router := chi.NewRouter()
	handler.RegisterRoutes(router)

	tenantID := uuid.New()
	categoryID := uuid.New()
	categoryClient.AddCategory(&client.CategoryInfo{
		ID:   categoryID,
		Name: "Meals",
		Type: "EXPENSE",
	})
	txClient.AddTransaction(&client.TransactionInfo{
		ID:          uuid.New(),
		Description: "Team lunch",
		Type:        "EXPENSE",
		Status:      "COMPLETED",
		Amount:      decimal.RequireFromString("120.50"),
		Currency:    "HKD",
		CategoryID:  &categoryID,
		UserID:      uuid.New(),
		CreatedAt:   time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC),
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/reports/summary?period=2026-03", nil)
	req = req.WithContext(context.WithValue(req.Context(), "tenant_id", tenantID))
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))

	var resp models.PeriodReport
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, "2026-03", resp.Period)
	assert.True(t, decimal.Zero.Equal(resp.Income))
	assert.True(t, decimal.RequireFromString("120.50").Equal(resp.Expense))
	assert.True(t, decimal.RequireFromString("-120.50").Equal(resp.Balance))
	require.Len(t, resp.ByCategory, 1)
	assert.Equal(t, "Meals", resp.ByCategory[0].Category)
	assert.True(t, decimal.RequireFromString("120.50").Equal(resp.ByCategory[0].Amount))
}
