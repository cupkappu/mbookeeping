package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/mbookeeping/report_service/internal/client"
	"github.com/mbookeeping/report_service/internal/models"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

var (
	ErrReportNotFound = errors.New("report not found")
	ErrInvalidPeriod  = errors.New("invalid period")
)

// ReportService handles report business logic
type ReportService struct {
	txClient      client.TransactionClient
	journalClient client.JournalClient
	categoryClient client.CategoryClient
	logger        *zap.Logger
}

// NewReportService creates a new report service
func NewReportService(
	txClient client.TransactionClient,
	journalClient client.JournalClient,
	categoryClient client.CategoryClient,
	logger *zap.Logger,
) *ReportService {
	return &ReportService{
		txClient:       txClient,
		journalClient:  journalClient,
		categoryClient: categoryClient,
		logger:         logger,
	}
}

// GetSummaryReport gets the summary report for a period
func (s *ReportService) GetSummaryReport(ctx context.Context, tenantID uuid.UUID, period string) (*models.PeriodReport, error) {
	// Parse period (e.g., "2024-01")
	from, to, err := parsePeriod(period)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidPeriod, err)
	}

	// Get transactions
	transactions, err := s.txClient.GetTransactions(ctx, tenantID, &from, &to)
	if err != nil {
		s.logger.Error("failed to get transactions", zap.Error(err))
		return nil, fmt.Errorf("failed to get transactions: %w", err)
	}

	// Get categories for mapping
	categories, err := s.categoryClient.GetCategories(ctx, tenantID)
	if err != nil {
		s.logger.Error("failed to get categories", zap.Error(err))
		return nil, fmt.Errorf("failed to get categories: %w", err)
	}
	categoryMap := make(map[uuid.UUID]string)
	for _, cat := range categories {
		categoryMap[cat.ID] = cat.Name
	}

	// Calculate summary
	report := &models.PeriodReport{
		Period:     period,
		Currency:   "HKD",
		Income:     decimal.Zero,
		Expense:    decimal.Zero,
		ByCategory: make([]*models.CategorySummary, 0),
	}

	categoryAmounts := make(map[string]*models.CategorySummary)

	for _, tx := range transactions {
		anchor := reportAnchorTime(tx)
		if anchor.Before(from) || anchor.After(to) {
			continue
		}
		if tx.Status != "" && tx.Status != "COMPLETED" {
			continue
		}

		categoryName := ""
		if tx.CategoryID != nil {
			categoryName = categoryMap[*tx.CategoryID]
		}

		if tx.Type == "INCOME" {
			report.Income = report.Income.Add(tx.Amount)
			categoryKey := categoryName + ":INCOME"
			if _, ok := categoryAmounts[categoryKey]; !ok {
				categoryAmounts[categoryKey] = &models.CategorySummary{
					Category: categoryName,
					Amount:   decimal.Zero,
					Type:     "INCOME",
				}
			}
			categoryAmounts[categoryKey].Amount = categoryAmounts[categoryKey].Amount.Add(tx.Amount)
		} else if tx.Type == "EXPENSE" {
			report.Expense = report.Expense.Add(tx.Amount)
			categoryKey := categoryName + ":EXPENSE"
			if _, ok := categoryAmounts[categoryKey]; !ok {
				categoryAmounts[categoryKey] = &models.CategorySummary{
					Category: categoryName,
					Amount:   decimal.Zero,
					Type:     "EXPENSE",
				}
			}
			categoryAmounts[categoryKey].Amount = categoryAmounts[categoryKey].Amount.Add(tx.Amount)
		}
	}

	report.Balance = report.Income.Sub(report.Expense)

	for _, summary := range categoryAmounts {
		report.ByCategory = append(report.ByCategory, summary)
	}

	return report, nil
}

// GetAAReport gets the AA split debt report for a period
func (s *ReportService) GetAAReport(ctx context.Context, tenantID uuid.UUID, period string) (*models.AAReport, error) {
	from, to, err := parsePeriod(period)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidPeriod, err)
	}

	// Get debts
	debts, err := s.txClient.GetDebts(ctx, tenantID, &from, &to)
	if err != nil {
		s.logger.Error("failed to get debts", zap.Error(err))
		return nil, fmt.Errorf("failed to get debts: %w", err)
	}

	report := &models.AAReport{
		Period:          period,
		AASummary:       models.AASummary{},
		PendingDebts:    make([]*models.DebtInfo, 0),
		PendingPayments: make([]*models.DebtInfo, 0),
	}

	for _, debt := range debts {
		report.AASummary.TotalAAIncome = report.AASummary.TotalAAIncome.Add(debt.Amount)

		if debt.Status == "PENDING" {
			info := &models.DebtInfo{
				ID:        debt.ID.String(),
				Type:      "RECEIVABLE",
				FromUser:  debt.Debtor.String(),
				ToUser:    debt.Creditor.String(),
				Amount:    debt.Amount,
				Currency:  debt.Currency,
				CreatedAt: debt.CreatedAt,
			}
			report.PendingDebts = append(report.PendingDebts, info)
		}
	}

	report.AASummary.NetBalance = report.AASummary.TotalAAIncome.Sub(report.AASummary.TotalAAExpense)

	return report, nil
}

// GetTrendReport gets the trend analysis report
func (s *ReportService) GetTrendReport(ctx context.Context, tenantID uuid.UUID, period string, months int) (*models.TrendReport, error) {
	from, _, err := parsePeriod(period)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidPeriod, err)
	}

	report := &models.TrendReport{
		Period:      period,
		Comparisons: make([]*models.PeriodComparison, 0),
	}

	currentFrom := from
	for i := 0; i < months; i++ {
		currentTo := currentFrom.AddDate(0, 1, 0).Add(-time.Second)

		transactions, err := s.txClient.GetTransactions(ctx, tenantID, &currentFrom, &currentTo)
		if err != nil {
			s.logger.Error("failed to get transactions", zap.Error(err))
			return nil, fmt.Errorf("failed to get transactions: %w", err)
		}

		comparison := &models.PeriodComparison{
			Period:  currentFrom.Format("2006-01"),
			Income:  decimal.Zero,
			Expense: decimal.Zero,
		}

		for _, tx := range transactions {
			anchor := reportAnchorTime(tx)
			if anchor.Before(currentFrom) || anchor.After(currentTo) {
				continue
			}
			if tx.Status != "" && tx.Status != "COMPLETED" {
				continue
			}

			if tx.Type == "INCOME" {
				comparison.Income = comparison.Income.Add(tx.Amount)
			} else if tx.Type == "EXPENSE" {
				comparison.Expense = comparison.Expense.Add(tx.Amount)
			}
		}
		comparison.Balance = comparison.Income.Sub(comparison.Expense)

		report.Comparisons = append(report.Comparisons, comparison)
		currentFrom = currentFrom.AddDate(0, 1, 0)
	}

	// Calculate changes
	for i, comparison := range report.Comparisons {
		if i > 0 {
			prev := report.Comparisons[i-1]
			comparison.IncomeChange = comparison.Income.Sub(prev.Income)
			comparison.ExpenseChange = comparison.Expense.Sub(prev.Expense)
			comparison.BalanceChange = comparison.Balance.Sub(prev.Balance)
		}
	}

	return report, nil
}

// GetByCategoryReport gets the category breakdown report
func (s *ReportService) GetByCategoryReport(ctx context.Context, tenantID uuid.UUID, period string, categoryType string) (*models.ByCategoryReport, error) {
	from, to, err := parsePeriod(period)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidPeriod, err)
	}

	transactions, err := s.txClient.GetTransactions(ctx, tenantID, &from, &to)
	if err != nil {
		s.logger.Error("failed to get transactions", zap.Error(err))
		return nil, fmt.Errorf("failed to get transactions: %w", err)
	}

	categories, err := s.categoryClient.GetCategories(ctx, tenantID)
	if err != nil {
		s.logger.Error("failed to get categories", zap.Error(err))
		return nil, fmt.Errorf("failed to get categories: %w", err)
	}
	categoryMap := make(map[uuid.UUID]string)
	for _, cat := range categories {
		categoryMap[cat.ID] = cat.Name
	}

	categoryAmounts := make(map[string]*models.CategorySummary)

	for _, tx := range transactions {
		anchor := reportAnchorTime(tx)
		if anchor.Before(from) || anchor.After(to) {
			continue
		}
		if tx.Status != "" && tx.Status != "COMPLETED" {
			continue
		}

		if categoryType != "" && tx.Type != categoryType {
			continue
		}

		categoryName := ""
		if tx.CategoryID != nil {
			categoryName = categoryMap[*tx.CategoryID]
		}

		key := categoryName
		if _, ok := categoryAmounts[key]; !ok {
			categoryAmounts[key] = &models.CategorySummary{
				Category: categoryName,
				Amount:   decimal.Zero,
				Type:     tx.Type,
			}
		}
		categoryAmounts[key].Amount = categoryAmounts[key].Amount.Add(tx.Amount)
	}

	var result []*models.CategorySummary
	var totalAmount decimal.Decimal
	for _, summary := range categoryAmounts {
		result = append(result, summary)
		totalAmount = totalAmount.Add(summary.Amount)
	}

	report := &models.ByCategoryReport{
		Period:      period,
		Type:        categoryType,
		Categories:  result,
		TotalAmount: totalAmount,
	}

	return report, nil
}

// parsePeriod parses a period string like "2024-01" into from and to times
func parsePeriod(period string) (from, to time.Time, err error) {
	if len(period) != 7 {
		return from, to, fmt.Errorf("invalid period format: %s (expected YYYY-MM)", period)
	}

	year := 0
	month := 0
	_, err = fmt.Sscanf(period, "%d-%d", &year, &month)
	if err != nil {
		return from, to, fmt.Errorf("invalid period format: %s", period)
	}

	if month < 1 || month > 12 {
		return from, to, fmt.Errorf("invalid month: %d", month)
	}

	from = time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	to = from.AddDate(0, 1, 0).Add(-time.Second)

	return from, to, nil
}

func reportAnchorTime(tx *client.TransactionInfo) time.Time {
	if !tx.OccurredAt.IsZero() {
		return tx.OccurredAt
	}
	return tx.CreatedAt
}
