package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// PeriodReport represents a summary report for a period
type PeriodReport struct {
	Period     string                   `json:"period"`
	Currency   string                   `json:"currency"`
	Income     decimal.Decimal          `json:"income"`
	Expense    decimal.Decimal          `json:"expense"`
	Balance    decimal.Decimal          `json:"balance"`
	ByCategory []*CategorySummary       `json:"by_category"`
}

// CategorySummary represents summary grouped by category
type CategorySummary struct {
	Category string          `json:"category"`
	Amount   decimal.Decimal `json:"amount"`
	Type     string          `json:"type"` // EXPENSE or INCOME
}

// AAReport represents AA split debt report
type AAReport struct {
	Period            string              `json:"period"`
	AASummary         AASummary           `json:"aa_summary"`
	PendingDebts      []*DebtInfo         `json:"pending_debts"`
	PendingPayments   []*DebtInfo         `json:"pending_payments"`
}

// AASummary represents summary of AA transactions
type AASummary struct {
	TotalAAExpense decimal.Decimal `json:"total_aa_expense"`
	TotalAAIncome  decimal.Decimal `json:"total_aa_income"`
	NetBalance     decimal.Decimal `json:"net_balance"`
}

// DebtInfo represents a debt in the report
type DebtInfo struct {
	ID        string          `json:"id"`
	Type      string          `json:"type"` // RECEIVABLE or PAYABLE
	FromUser  string          `json:"from_user"`
	ToUser    string          `json:"to_user"`
	Amount    decimal.Decimal `json:"amount"`
	Currency  string          `json:"currency"`
	Category  string          `json:"category"`
	CreatedAt time.Time       `json:"created_at"`
}

// TrendReport represents trend analysis report
type TrendReport struct {
	Period      string            `json:"period"`
	Comparisons []*PeriodComparison `json:"comparisons"`
}

// PeriodComparison represents comparison between periods
type PeriodComparison struct {
	Period         string          `json:"period"`
	Income         decimal.Decimal `json:"income"`
	Expense        decimal.Decimal `json:"expense"`
	Balance        decimal.Decimal `json:"balance"`
	IncomeChange   decimal.Decimal `json:"income_change"`
	ExpenseChange  decimal.Decimal `json:"expense_change"`
	BalanceChange  decimal.Decimal `json:"balance_change"`
}

// TransactionSummary represents summary of a transaction
type TransactionSummary struct {
	ID          uuid.UUID        `json:"id"`
	Description string           `json:"description"`
	Type        string           `json:"type"`
	Amount      decimal.Decimal  `json:"amount"`
	Currency    string           `json:"currency"`
	Category    string           `json:"category"`
	CreatedAt   time.Time        `json:"created_at"`
}

// ByCategoryReport represents report grouped by category
type ByCategoryReport struct {
	Period        string              `json:"period"`
	Type          string              `json:"type,omitempty"`
	Categories    []*CategorySummary  `json:"categories"`
	TotalAmount   decimal.Decimal     `json:"total_amount"`
}
