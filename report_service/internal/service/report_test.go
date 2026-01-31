package service

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/mbookeeping/report_service/internal/client"
	"github.com/mbookeeping/report_service/internal/models"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func newTestReportService() (*ReportService, *client.MockTransactionClient, *client.MockJournalClient, *client.MockCategoryClient) {
	logger := zap.NewNop()
	txClient := client.NewMockTransactionClient()
	journalClient := client.NewMockJournalClient()
	categoryClient := client.NewMockCategoryClient()
	svc := NewReportService(txClient, journalClient, categoryClient, logger)
	return svc, txClient, journalClient, categoryClient
}

func TestParsePeriod(t *testing.T) {
	tests := []struct {
		name      string
		period    string
		wantFrom  time.Time
		wantTo    time.Time
		wantError bool
	}{
		{
			name:    "valid period",
			period:  "2024-01",
			wantFrom: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			wantTo:   time.Date(2024, 1, 31, 23, 59, 59, 0, time.UTC),
		},
		{
			name:    "valid period february",
			period:  "2024-02",
			wantFrom: time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC),
			wantTo:   time.Date(2024, 2, 29, 23, 59, 59, 0, time.UTC), // Leap year
		},
		{
			name:      "invalid format",
			period:    "2024/01",
			wantError: true,
		},
		{
			name:      "invalid month",
			period:    "2024-13",
			wantError: true,
		},
		{
			name:      "empty period",
			period:    "",
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			from, to, err := parsePeriod(tt.period)
			if tt.wantError {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.wantFrom, from)
			assert.Equal(t, tt.wantTo, to)
		})
	}
}

func TestGetSummaryReport(t *testing.T) {
	svc, txClient, _, categoryClient := newTestReportService()
	ctx := context.Background()
	tenantID := uuid.New()

	t.Run("empty report when no transactions", func(t *testing.T) {
		report, err := svc.GetSummaryReport(ctx, tenantID, "2024-01")
		require.NoError(t, err)
		assert.NotNil(t, report)
		assert.Equal(t, "2024-01", report.Period)
		assert.True(t, report.Income.IsZero())
		assert.True(t, report.Expense.IsZero())
		assert.True(t, report.Balance.IsZero())
	})

	t.Run("report with income and expenses", func(t *testing.T) {
		// Add categories
		foodID := uuid.New()
		categoryClient.AddCategory(&client.CategoryInfo{
			ID:   foodID,
			Name: "餐饮",
			Type: "EXPENSE",
		})
		salaryID := uuid.New()
		categoryClient.AddCategory(&client.CategoryInfo{
			ID:   salaryID,
			Name: "工资",
			Type: "INCOME",
		})

		// Add transactions
		txClient.AddTransaction(&client.TransactionInfo{
			ID:          uuid.New(),
			Description: "Salary",
			Type:        "INCOME",
			Amount:      decimal.NewFromInt(15000),
			Currency:    "HKD",
			CategoryID:  &salaryID,
			CreatedAt:   time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
		})
		txClient.AddTransaction(&client.TransactionInfo{
			ID:          uuid.New(),
			Description: "Lunch",
			Type:        "EXPENSE",
			Amount:      decimal.NewFromInt(50),
			Currency:    "HKD",
			CategoryID:  &foodID,
			CreatedAt:   time.Date(2024, 1, 20, 0, 0, 0, 0, time.UTC),
		})
		txClient.AddTransaction(&client.TransactionInfo{
			ID:          uuid.New(),
			Description: "Dinner",
			Type:        "EXPENSE",
			Amount:      decimal.NewFromInt(100),
			Currency:    "HKD",
			CategoryID:  &foodID,
			CreatedAt:   time.Date(2024, 1, 21, 0, 0, 0, 0, time.UTC),
		})

		report, err := svc.GetSummaryReport(ctx, tenantID, "2024-01")
		require.NoError(t, err)

		assert.Equal(t, decimal.NewFromInt(15000), report.Income)
		assert.Equal(t, decimal.NewFromInt(150), report.Expense)
		assert.Equal(t, decimal.NewFromInt(14850), report.Balance)
		assert.Len(t, report.ByCategory, 2)

		// Check category breakdown
		for _, cat := range report.ByCategory {
			if cat.Category == "餐饮" && cat.Type == "EXPENSE" {
				assert.Equal(t, decimal.NewFromInt(150), cat.Amount)
			}
			if cat.Category == "工资" && cat.Type == "INCOME" {
				assert.Equal(t, decimal.NewFromInt(15000), cat.Amount)
			}
		}
	})

	t.Run("invalid period format", func(t *testing.T) {
		_, err := svc.GetSummaryReport(ctx, tenantID, "invalid")
		assert.ErrorIs(t, err, ErrInvalidPeriod)
	})
}

func TestGetAAReport(t *testing.T) {
	svc, txClient, _, _ := newTestReportService()
	ctx := context.Background()
	tenantID := uuid.New()

	t.Run("empty AA report", func(t *testing.T) {
		report, err := svc.GetAAReport(ctx, tenantID, "2024-01")
		require.NoError(t, err)
		assert.NotNil(t, report)
		assert.Equal(t, "2024-01", report.Period)
		assert.True(t, report.AASummary.TotalAAIncome.IsZero())
		assert.True(t, report.AASummary.NetBalance.IsZero())
	})

	t.Run("AA report with debts", func(t *testing.T) {
		userA := uuid.New()
		userB := uuid.New()

		// Add pending debt
		txClient.AddDebt(&client.DebtInfo{
			ID:            uuid.New(),
			TransactionID: uuid.New(),
			Debtor:        userB,
			Creditor:      userA,
			Amount:        decimal.NewFromInt(200),
			Currency:      "HKD",
			Status:        "PENDING",
			CreatedAt:     time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
		})

		report, err := svc.GetAAReport(ctx, tenantID, "2024-01")
		require.NoError(t, err)

		assert.Equal(t, decimal.NewFromInt(200), report.AASummary.TotalAAIncome)
		assert.Len(t, report.PendingDebts, 1)
		assert.Equal(t, "RECEIVABLE", report.PendingDebts[0].Type)
	})
}

func TestGetTrendReport(t *testing.T) {
	// Note: These tests verify the trend report structure
	// Full integration testing would require isolated mock data
	t.Run("trend report returns correct structure", func(t *testing.T) {
		svc, txClient, _, _ := newTestReportService()
		ctx := context.Background()
		tenantID := uuid.New()

		// Add a transaction
		txClient.AddTransaction(&client.TransactionInfo{
			ID:          uuid.New(),
			Description: "Income",
			Type:        "INCOME",
			Amount:      decimal.NewFromInt(10000),
			Currency:    "HKD",
			CreatedAt:   time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
		})

		report, err := svc.GetTrendReport(ctx, tenantID, "2024-01", 3)
		require.NoError(t, err)
		assert.NotNil(t, report)
		assert.Equal(t, "2024-01", report.Period)
		assert.Len(t, report.Comparisons, 3)
	})

	t.Run("trend report first period has no change", func(t *testing.T) {
		svc, txClient, _, _ := newTestReportService()
		ctx := context.Background()
		tenantID := uuid.New()

		txClient.AddTransaction(&client.TransactionInfo{
			ID:          uuid.New(),
			Description: "Test",
			Type:        "INCOME",
			Amount:      decimal.NewFromInt(5000),
			Currency:    "HKD",
			CreatedAt:   time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC),
		})

		report, err := svc.GetTrendReport(ctx, tenantID, "2024-06", 2)
		require.NoError(t, err)

		// First period should have zero change (no previous to compare)
		assert.True(t, report.Comparisons[0].IncomeChange.IsZero())
	})
}

func TestGetByCategoryReport(t *testing.T) {
	svc, txClient, _, categoryClient := newTestReportService()
	ctx := context.Background()
	tenantID := uuid.New()

	t.Run("category report filtered by type", func(t *testing.T) {
		foodID := uuid.New()
		transportID := uuid.New()
		categoryClient.AddCategory(&client.CategoryInfo{
			ID:   foodID,
			Name: "餐饮",
			Type: "EXPENSE",
		})
		categoryClient.AddCategory(&client.CategoryInfo{
			ID:   transportID,
			Name: "交通",
			Type: "EXPENSE",
		})

		txClient.AddTransaction(&client.TransactionInfo{
			ID:          uuid.New(),
			Description: "Lunch",
			Type:        "EXPENSE",
			Amount:      decimal.NewFromInt(50),
			Currency:    "HKD",
			CategoryID:  &foodID,
			CreatedAt:   time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
		})
		txClient.AddTransaction(&client.TransactionInfo{
			ID:          uuid.New(),
			Description: "Taxi",
			Type:        "EXPENSE",
			Amount:      decimal.NewFromInt(100),
			Currency:    "HKD",
			CategoryID:  &transportID,
			CreatedAt:   time.Date(2024, 1, 20, 0, 0, 0, 0, time.UTC),
		})

		report, err := svc.GetByCategoryReport(ctx, tenantID, "2024-01", "EXPENSE")
		require.NoError(t, err)

		assert.Len(t, report.Categories, 2)
		var total decimal.Decimal
		for _, cat := range report.Categories {
			total = total.Add(cat.Amount)
		}
		assert.Equal(t, decimal.NewFromInt(150), total)
	})

	t.Run("category report with uncategorized", func(t *testing.T) {
		txClient.AddTransaction(&client.TransactionInfo{
			ID:          uuid.New(),
			Description: "Uncategorized",
			Type:        "EXPENSE",
			Amount:      decimal.NewFromInt(200),
			Currency:    "HKD",
			CategoryID:  nil,
			CreatedAt:   time.Date(2024, 1, 25, 0, 0, 0, 0, time.UTC),
		})

		report, err := svc.GetByCategoryReport(ctx, tenantID, "2024-01", "EXPENSE")
		require.NoError(t, err)

		// Should have the uncategorized entry
		var found bool
		for _, cat := range report.Categories {
			if cat.Category == "" {
				found = true
				assert.Equal(t, decimal.NewFromInt(200), cat.Amount)
			}
		}
		assert.True(t, found)
	})
}

func TestReportBalanceCalculation(t *testing.T) {
	svc, txClient, _, categoryClient := newTestReportService()
	ctx := context.Background()

	t.Run("positive balance", func(t *testing.T) {
		tenantID := uuid.New()
		catID := uuid.New()
		categoryClient.AddCategory(&client.CategoryInfo{
			ID:   catID,
			Name: "测试",
			Type: "EXPENSE",
		})

		txClient.AddTransaction(&client.TransactionInfo{
			ID:          uuid.New(),
			Description: "Income",
			Type:        "INCOME",
			Amount:      decimal.NewFromInt(1000),
			Currency:    "HKD",
			CreatedAt:   time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		})
		txClient.AddTransaction(&client.TransactionInfo{
			ID:          uuid.New(),
			Description: "Expense",
			Type:        "EXPENSE",
			Amount:      decimal.NewFromInt(300),
			Currency:    "HKD",
			CategoryID:  &catID,
			CreatedAt:   time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
		})

		report, err := svc.GetSummaryReport(ctx, tenantID, "2024-01")
		require.NoError(t, err)

		assert.True(t, report.Balance.GreaterThan(decimal.Zero))
		assert.Equal(t, decimal.NewFromInt(700), report.Balance)
	})

	t.Run("negative balance", func(t *testing.T) {
		svc2, txClient2, _, _ := newTestReportService()
		tenantID := uuid.New()

		txClient2.AddTransaction(&client.TransactionInfo{
			ID:          uuid.New(),
			Description: "Income",
			Type:        "INCOME",
			Amount:      decimal.NewFromInt(500),
			Currency:    "HKD",
			CreatedAt:   time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		})
		txClient2.AddTransaction(&client.TransactionInfo{
			ID:          uuid.New(),
			Description: "Expense",
			Type:        "EXPENSE",
			Amount:      decimal.NewFromInt(800),
			Currency:    "HKD",
			CreatedAt:   time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
		})

		report, err := svc2.GetSummaryReport(ctx, tenantID, "2024-01")
		require.NoError(t, err)

		assert.True(t, report.Balance.LessThan(decimal.Zero))
		assert.Equal(t, decimal.NewFromInt(-300), report.Balance)
	})
}

func TestCategorySummaryType(t *testing.T) {
	tests := []struct {
		txType string
		want   string
	}{
		{"INCOME", "INCOME"},
		{"EXPENSE", "EXPENSE"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			summary := &models.CategorySummary{
				Category: "Test",
				Amount:   decimal.NewFromInt(100),
				Type:     tt.txType,
			}
			assert.Equal(t, tt.want, summary.Type)
		})
	}
}

func TestDebtInfoType(t *testing.T) {
	t.Run("receivable debt", func(t *testing.T) {
		info := &models.DebtInfo{
			ID:       "test-id",
			Type:     "RECEIVABLE",
			FromUser: "user-a",
			ToUser:   "user-b",
			Amount:   decimal.NewFromInt(100),
			Currency: "HKD",
		}
		assert.Equal(t, "RECEIVABLE", info.Type)
	})

	t.Run("payable debt", func(t *testing.T) {
		info := &models.DebtInfo{
			ID:       "test-id",
			Type:     "PAYABLE",
			FromUser: "user-a",
			ToUser:   "user-b",
			Amount:   decimal.NewFromInt(100),
			Currency: "HKD",
		}
		assert.Equal(t, "PAYABLE", info.Type)
	})
}
