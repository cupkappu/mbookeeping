package repository

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/mbookeeping/transaction_service/internal/models"
	"github.com/shopspring/decimal"
)

// TransactionRepositoryInterface defines the interface for transaction data access
type TransactionRepositoryInterface interface {
	Create(ctx context.Context, tx *models.Transaction) error
	GetByID(ctx context.Context, tenantID, id uuid.UUID) (*models.Transaction, error)
	List(ctx context.Context, tenantID uuid.UUID, from, to *time.Time) ([]*models.Transaction, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status models.TransactionStatus) error
	UpdateMetadata(ctx context.Context, id uuid.UUID, metadata *string) error
	UpdateCompletion(ctx context.Context, id uuid.UUID, completedAt time.Time, journalEntryID *string, metadata *string) error
	GetBalanceByUser(ctx context.Context, tenantID, userID uuid.UUID) (decimal.Decimal, error)
}

// MockTransactionRepository is a mock implementation for testing
type MockTransactionRepository struct {
	mu           sync.RWMutex
	transactions map[string]*models.Transaction
	legs         map[string][]*models.Leg
	tenantID     string
}

// NewMockTransactionRepository creates a new mock transaction repository
func NewMockTransactionRepository() *MockTransactionRepository {
	return &MockTransactionRepository{
		transactions: make(map[string]*models.Transaction),
		legs:         make(map[string][]*models.Leg),
		tenantID:     "11111111-1111-1111-1111-111111111111",
	}
}

func (m *MockTransactionRepository) SetTenantID(tenantID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tenantID = tenantID
}

func (m *MockTransactionRepository) Create(ctx context.Context, tx *models.Transaction) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if tx.ID == uuid.Nil {
		tx.ID = uuid.New()
	}
	m.transactions[tx.ID.String()] = tx

	for _, leg := range tx.Legs {
		if leg.ID == uuid.Nil {
			leg.ID = uuid.New()
		}
		leg.TransactionID = tx.ID
		m.legs[tx.ID.String()] = append(m.legs[tx.ID.String()], leg)
	}

	return nil
}

func (m *MockTransactionRepository) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*models.Transaction, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	tx, exists := m.transactions[id.String()]
	if !exists {
		return nil, nil
	}
	tx.Legs = m.legs[id.String()]
	return tx, nil
}

func (m *MockTransactionRepository) List(ctx context.Context, tenantID uuid.UUID, from, to *time.Time) ([]*models.Transaction, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var result []*models.Transaction
	for _, tx := range m.transactions {
		if tx.TenantID == tenantID {
			anchor := tx.OccurredAt
			if anchor.IsZero() {
				anchor = tx.CreatedAt
			}
			if from == nil || anchor.After(*from) || anchor.Equal(*from) {
				if to == nil || anchor.Before(*to) || anchor.Equal(*to) {
					tx.Legs = m.legs[tx.ID.String()]
					result = append(result, tx)
				}
			}
		}
	}
	return result, nil
}

func (m *MockTransactionRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status models.TransactionStatus) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if tx, exists := m.transactions[id.String()]; exists {
		tx.Status = status
	}
	return nil
}

func (m *MockTransactionRepository) UpdateMetadata(ctx context.Context, id uuid.UUID, metadata *string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if tx, exists := m.transactions[id.String()]; exists {
		tx.Metadata = metadata
		tx.UpdatedAt = time.Now()
	}
	return nil
}

func (m *MockTransactionRepository) UpdateCompletion(ctx context.Context, id uuid.UUID, completedAt time.Time, journalEntryID *string, metadata *string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if tx, exists := m.transactions[id.String()]; exists {
		tx.Status = models.TransactionStatusCompleted
		tx.CompletedAt = &completedAt
		tx.JournalEntryID = journalEntryID
		tx.Metadata = metadata
		tx.UpdatedAt = completedAt
	}
	return nil
}

func (m *MockTransactionRepository) GetBalanceByUser(ctx context.Context, tenantID, userID uuid.UUID) (decimal.Decimal, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var balance decimal.Decimal
	for _, legs := range m.legs {
		for _, leg := range legs {
			if leg.FromParty.UserID != nil && *leg.FromParty.UserID == userID {
				switch leg.Direction {
				case models.DirectionReceivable:
					balance = balance.Add(leg.Amount)
				case models.DirectionPayable:
					balance = balance.Sub(leg.Amount)
				case models.DirectionWaive:
					balance = balance.Sub(leg.Amount)
				case models.DirectionExpense:
					balance = balance.Sub(leg.Amount)
				case models.DirectionIncome:
					balance = balance.Add(leg.Amount)
				}
			}
			if leg.ToParty.UserID != nil && *leg.ToParty.UserID == userID {
				switch leg.Direction {
				case models.DirectionReceivable:
					balance = balance.Add(leg.Amount)
				case models.DirectionPayable:
					balance = balance.Sub(leg.Amount)
				case models.DirectionWaive:
					balance = balance.Add(leg.Amount)
				case models.DirectionExpense:
					balance = balance.Add(leg.Amount)
				case models.DirectionIncome:
					balance = balance.Sub(leg.Amount)
				}
			}
		}
	}
	return balance, nil
}

func (m *MockTransactionRepository) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.transactions = make(map[string]*models.Transaction)
	m.legs = make(map[string][]*models.Leg)
}

func (m *MockTransactionRepository) AddLeg(txID uuid.UUID, leg *models.Leg) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if leg.ID == uuid.Nil {
		leg.ID = uuid.New()
	}
	leg.TransactionID = txID
	m.legs[txID.String()] = append(m.legs[txID.String()], leg)
}

// Helper functions for creating test data
func CreateTestTransaction(id, description string, txType models.TransactionType, status models.TransactionStatus) *models.Transaction {
	return &models.Transaction{
		ID:          uuid.MustParse(id),
		TenantID:    uuid.MustParse("test-tenant"),
		UserID:      uuid.MustParse("test-user"),
		Type:        txType,
		Description: description,
		Status:      status,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		Legs:        []*models.Leg{},
	}
}

func CreateTestLeg(id, txID string, direction models.Direction, amount decimal.Decimal) *models.Leg {
	userID := uuid.MustParse("test-user")
	return &models.Leg{
		ID:            uuid.MustParse(id),
		TransactionID: uuid.MustParse(txID),
		FromParty: models.Party{
			Type:   models.PartyTypeUser,
			UserID: &userID,
		},
		ToParty: models.Party{
			Type:   models.PartyTypeUser,
			UserID: &userID,
		},
		Amount:    amount,
		Currency:  "HKD",
		Direction: direction,
		Status:    models.TransactionStatusPending,
		CreatedAt: time.Now(),
	}
}
