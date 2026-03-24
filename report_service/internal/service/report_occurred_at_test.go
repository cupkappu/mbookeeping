package service

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/mbookeeping/report_service/internal/client"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSummaryReportUsesOccurredAtForPeriod(t *testing.T) {
	svc, txClient, _, _ := newTestReportService()
	tenantID := uuid.New()

	txClient.AddTransaction(&client.TransactionInfo{
		ID:          uuid.New(),
		Description: "Should be excluded (occurred in Feb)",
		Type:        "EXPENSE",
		Status:      "COMPLETED",
		Amount:      decimal.NewFromInt(100),
		Currency:    "HKD",
		CreatedAt:   time.Date(2024, time.January, 15, 0, 0, 0, 0, time.UTC),
		OccurredAt:  time.Date(2024, time.February, 1, 0, 0, 0, 0, time.UTC),
	})
	txClient.AddTransaction(&client.TransactionInfo{
		ID:          uuid.New(),
		Description: "Should be included (occurred in Jan)",
		Type:        "EXPENSE",
		Status:      "COMPLETED",
		Amount:      decimal.NewFromInt(40),
		Currency:    "HKD",
		CreatedAt:   time.Date(2024, time.February, 1, 0, 0, 0, 0, time.UTC),
		OccurredAt:  time.Date(2024, time.January, 20, 0, 0, 0, 0, time.UTC),
	})

	report, err := svc.GetSummaryReport(context.Background(), tenantID, "2024-01")
	require.NoError(t, err)
	assert.Equal(t, decimal.Zero, report.Income)
	assert.Equal(t, decimal.NewFromInt(40), report.Expense)
}

func TestTrendReportUsesOccurredAtForBuckets(t *testing.T) {
	svc, txClient, _, _ := newTestReportService()
	tenantID := uuid.New()

	txClient.AddTransaction(&client.TransactionInfo{
		ID:          uuid.New(),
		Description: "Jan by occurred_at",
		Type:        "INCOME",
		Status:      "COMPLETED",
		Amount:      decimal.NewFromInt(30),
		Currency:    "HKD",
		CreatedAt:   time.Date(2024, time.February, 2, 0, 0, 0, 0, time.UTC),
		OccurredAt:  time.Date(2024, time.January, 15, 0, 0, 0, 0, time.UTC),
	})
	txClient.AddTransaction(&client.TransactionInfo{
		ID:          uuid.New(),
		Description: "Feb by occurred_at",
		Type:        "INCOME",
		Status:      "COMPLETED",
		Amount:      decimal.NewFromInt(80),
		Currency:    "HKD",
		CreatedAt:   time.Date(2024, time.January, 10, 0, 0, 0, 0, time.UTC),
		OccurredAt:  time.Date(2024, time.February, 5, 0, 0, 0, 0, time.UTC),
	})

	report, err := svc.GetTrendReport(context.Background(), tenantID, "2024-01", 2)
	require.NoError(t, err)
	require.Len(t, report.Comparisons, 2)
	assert.Equal(t, "2024-01", report.Comparisons[0].Period)
	assert.Equal(t, "2024-02", report.Comparisons[1].Period)
	assert.Equal(t, decimal.NewFromInt(30), report.Comparisons[0].Income)
	assert.Equal(t, decimal.NewFromInt(80), report.Comparisons[1].Income)
}

func TestByCategoryReportUsesOccurredAtForPeriod(t *testing.T) {
	svc, txClient, _, categoryClient := newTestReportService()
	tenantID := uuid.New()
	categoryID := uuid.New()
	categoryClient.AddCategory(&client.CategoryInfo{
		ID:   categoryID,
		Name: "餐饮",
		Type: "EXPENSE",
	})

	txClient.AddTransaction(&client.TransactionInfo{
		ID:          uuid.New(),
		Description: "Included",
		Type:        "EXPENSE",
		Status:      "COMPLETED",
		Amount:      decimal.NewFromInt(60),
		Currency:    "HKD",
		CategoryID:  &categoryID,
		CreatedAt:   time.Date(2024, time.February, 1, 0, 0, 0, 0, time.UTC),
		OccurredAt:  time.Date(2024, time.January, 7, 0, 0, 0, 0, time.UTC),
	})
	txClient.AddTransaction(&client.TransactionInfo{
		ID:          uuid.New(),
		Description: "Excluded",
		Type:        "EXPENSE",
		Status:      "COMPLETED",
		Amount:      decimal.NewFromInt(90),
		Currency:    "HKD",
		CategoryID:  &categoryID,
		CreatedAt:   time.Date(2024, time.January, 7, 0, 0, 0, 0, time.UTC),
		OccurredAt:  time.Date(2024, time.February, 2, 0, 0, 0, 0, time.UTC),
	})

	report, err := svc.GetByCategoryReport(context.Background(), tenantID, "2024-01", "EXPENSE")
	require.NoError(t, err)
	require.Len(t, report.Categories, 1)
	assert.Equal(t, "餐饮", report.Categories[0].Category)
	assert.Equal(t, decimal.NewFromInt(60), report.Categories[0].Amount)
}
