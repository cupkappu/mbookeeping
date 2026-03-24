package client

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// TransactionClient defines the interface for calling transaction service
type TransactionClient interface {
	GetTransactions(ctx context.Context, tenantID uuid.UUID, from, to *time.Time) ([]*TransactionInfo, error)
	GetDebts(ctx context.Context, tenantID uuid.UUID, from, to *time.Time) ([]*DebtInfo, error)
	GetBalance(ctx context.Context, tenantID, userID uuid.UUID) (decimal.Decimal, error)
}

// JournalClient defines the interface for calling journal service
type JournalClient interface {
	GetAccounts(ctx context.Context, tenantID uuid.UUID) ([]*AccountInfo, error)
	GetBalance(ctx context.Context, tenantID, accountID string) (decimal.Decimal, error)
}

// CategoryClient defines the interface for calling category service
type CategoryClient interface {
	GetCategories(ctx context.Context, tenantID uuid.UUID) ([]*CategoryInfo, error)
	GetCategory(ctx context.Context, tenantID, categoryID uuid.UUID) (*CategoryInfo, error)
}

// TransactionInfo represents transaction info from transaction service
type TransactionInfo struct {
	ID          uuid.UUID
	Description string
	Type        string
	Status      string
	Amount      decimal.Decimal
	Currency    string
	CategoryID  *uuid.UUID
	JournalEntryID *string
	UserID      uuid.UUID
	OccurredAt  time.Time
	CompletedAt *time.Time
	CreatedAt   time.Time
}

// DebtInfo represents debt info from transaction service
type DebtInfo struct {
	ID          uuid.UUID
	TransactionID uuid.UUID
	Debtor      uuid.UUID
	Creditor    uuid.UUID
	Amount      decimal.Decimal
	Currency    string
	Status      string
	CategoryID  *uuid.UUID
	CreatedAt   time.Time
}

// AccountInfo represents account info from journal service
type AccountInfo struct {
	ID        string
	Name      string
	Type      string
	Currency  string
	Balance   decimal.Decimal
}

// CategoryInfo represents category info from category service
type CategoryInfo struct {
	ID       uuid.UUID
	Name     string
	Type     string
	ParentID *uuid.UUID
}

// MockTransactionClient is a mock implementation of TransactionClient
type MockTransactionClient struct {
	transactions []*TransactionInfo
	debts        []*DebtInfo
	balances     map[string]decimal.Decimal
}

func NewMockTransactionClient() *MockTransactionClient {
	return &MockTransactionClient{
		transactions: make([]*TransactionInfo, 0),
		debts:        make([]*DebtInfo, 0),
		balances:     make(map[string]decimal.Decimal),
	}
}

func (m *MockTransactionClient) GetTransactions(ctx context.Context, tenantID uuid.UUID, from, to *time.Time) ([]*TransactionInfo, error) {
	result := make([]*TransactionInfo, 0, len(m.transactions))
	for _, tx := range m.transactions {
		anchor := tx.OccurredAt
		if anchor.IsZero() {
			anchor = tx.CreatedAt
		}
		if from != nil && anchor.Before(*from) {
			continue
		}
		if to != nil && anchor.After(*to) {
			continue
		}
		result = append(result, tx)
	}
	return result, nil
}

func (m *MockTransactionClient) GetDebts(ctx context.Context, tenantID uuid.UUID, from, to *time.Time) ([]*DebtInfo, error) {
	return m.debts, nil
}

func (m *MockTransactionClient) GetBalance(ctx context.Context, tenantID, userID uuid.UUID) (decimal.Decimal, error) {
	key := tenantID.String() + ":" + userID.String()
	if balance, ok := m.balances[key]; ok {
		return balance, nil
	}
	return decimal.Zero, nil
}

func (m *MockTransactionClient) AddTransaction(tx *TransactionInfo) {
	m.transactions = append(m.transactions, tx)
}

func (m *MockTransactionClient) AddDebt(debt *DebtInfo) {
	m.debts = append(m.debts, debt)
}

func (m *MockTransactionClient) SetBalance(tenantID, userID uuid.UUID, balance decimal.Decimal) {
	key := tenantID.String() + ":" + userID.String()
	m.balances[key] = balance
}

// MockJournalClient is a mock implementation of JournalClient
type MockJournalClient struct {
	accounts map[string]*AccountInfo
}

func NewMockJournalClient() *MockJournalClient {
	return &MockJournalClient{
		accounts: make(map[string]*AccountInfo),
	}
}

func (m *MockJournalClient) GetAccounts(ctx context.Context, tenantID uuid.UUID) ([]*AccountInfo, error) {
	var result []*AccountInfo
	for _, acc := range m.accounts {
		result = append(result, acc)
	}
	return result, nil
}

func (m *MockJournalClient) GetBalance(ctx context.Context, tenantID, accountID string) (decimal.Decimal, error) {
	if acc, ok := m.accounts[accountID]; ok {
		return acc.Balance, nil
	}
	return decimal.Zero, nil
}

func (m *MockJournalClient) AddAccount(acc *AccountInfo) {
	m.accounts[acc.ID] = acc
}

// MockCategoryClient is a mock implementation of CategoryClient
type MockCategoryClient struct {
	categories map[uuid.UUID]*CategoryInfo
}

func NewMockCategoryClient() *MockCategoryClient {
	return &MockCategoryClient{
		categories: make(map[uuid.UUID]*CategoryInfo),
	}
}

func (m *MockCategoryClient) GetCategories(ctx context.Context, tenantID uuid.UUID) ([]*CategoryInfo, error) {
	var result []*CategoryInfo
	for _, cat := range m.categories {
		result = append(result, cat)
	}
	return result, nil
}

func (m *MockCategoryClient) GetCategory(ctx context.Context, tenantID, categoryID uuid.UUID) (*CategoryInfo, error) {
	return m.categories[categoryID], nil
}

func (m *MockCategoryClient) AddCategory(cat *CategoryInfo) {
	m.categories[cat.ID] = cat
}
