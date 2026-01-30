package mocks

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/mbookeeping/journal_service/internal/models"
	"github.com/mbookeeping/journal_service/internal/repository"
	"github.com/shopspring/decimal"
)

type MockAccountRepository struct {
	mu       sync.RWMutex
	accounts map[string]*models.Account
	tenantID string
}

func NewMockAccountRepository() *MockAccountRepository {
	return &MockAccountRepository{
		accounts: make(map[string]*models.Account),
		tenantID: "test-tenant",
	}
}

func (m *MockAccountRepository) SetTenantID(tenantID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tenantID = tenantID
}

func (m *MockAccountRepository) Create(ctx context.Context, acc *models.Account) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if acc.ID == "" {
		acc.ID = uuid.New().String()
	}
	m.accounts[acc.ID] = acc
	return nil
}

func (m *MockAccountRepository) GetByID(ctx context.Context, id string) (*models.Account, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.accounts[id], nil
}

func (m *MockAccountRepository) List(ctx context.Context, filter repository.AccountFilter) ([]*models.Account, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var result []*models.Account
	for _, acc := range m.accounts {
		result = append(result, acc)
	}
	return result, nil
}

func (m *MockAccountRepository) Update(ctx context.Context, acc *models.Account) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.accounts[acc.ID] = acc
	return nil
}

func (m *MockAccountRepository) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.accounts = make(map[string]*models.Account)
}

type MockJournalEntryRepository struct {
	mu      sync.RWMutex
	entries map[string]*models.JournalEntry
	lines   map[string][]*models.JournalLine
	tenantID string
}

func NewMockJournalEntryRepository() *MockJournalEntryRepository {
	return &MockJournalEntryRepository{
		entries: make(map[string]*models.JournalEntry),
		lines:   make(map[string][]*models.JournalLine),
		tenantID: "test-tenant",
	}
}

func (m *MockJournalEntryRepository) SetTenantID(tenantID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tenantID = tenantID
}

func (m *MockJournalEntryRepository) CreateEntry(ctx context.Context, entry *models.JournalEntry) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if entry.ID == "" {
		entry.ID = uuid.New().String()
	}
	m.entries[entry.ID] = entry
	return nil
}

func (m *MockJournalEntryRepository) CreateLine(ctx context.Context, line *models.JournalLine) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if line.ID == "" {
		line.ID = uuid.New().String()
	}
	m.lines[line.EntryID] = append(m.lines[line.EntryID], line)
	return nil
}

func (m *MockJournalEntryRepository) GetByID(ctx context.Context, id string) (*models.JournalEntry, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.entries[id], nil
}

func (m *MockJournalEntryRepository) GetLinesByEntryID(ctx context.Context, entryID string) ([]*models.JournalLine, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.lines[entryID], nil
}

func (m *MockJournalEntryRepository) GetLinesByAccountID(ctx context.Context, accountID string) ([]*models.JournalLine, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var result []*models.JournalLine
	for _, lines := range m.lines {
		for _, line := range lines {
			if line.AccountID == accountID {
				result = append(result, line)
			}
		}
	}
	return result, nil
}

func (m *MockJournalEntryRepository) Update(ctx context.Context, entry *models.JournalEntry) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.entries[entry.ID] = entry
	return nil
}

func (m *MockJournalEntryRepository) List(ctx context.Context, filter repository.JournalEntryFilter) ([]*models.JournalEntry, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var result []*models.JournalEntry
	for _, entry := range m.entries {
		result = append(result, entry)
	}
	return result, nil
}

func (m *MockJournalEntryRepository) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.entries = make(map[string]*models.JournalEntry)
	m.lines = make(map[string][]*models.JournalLine)
}

// Helper to create test data
func CreateTestAccount(id, code, name string, accountType models.AccountType, currency string) *models.Account {
	return &models.Account{
		ID:        id,
		TenantID:  "test-tenant",
		Code:      code,
		Name:      name,
		Type:      accountType,
		Currency:  currency,
		Balance:   decimal.Zero,
		Status:    models.AccountStatusActive,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

func CreateTestEntry(id string, description string, status models.EntryStatus) *models.JournalEntry {
	return &models.JournalEntry{
		ID:          id,
		TenantID:    "test-tenant",
		Date:        time.Now(),
		Description: description,
		Status:      status,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
}

func CreateTestJournalLine(id, entryID, accountID string, direction models.LineDirection, amount decimal.Decimal, currency string) *models.JournalLine {
	return &models.JournalLine{
		ID:        id,
		EntryID:   entryID,
		AccountID: accountID,
		Direction: direction,
		Amount:    amount,
		Currency:  currency,
		CreatedAt: time.Now(),
	}
}

type MockTenantRepository struct {
	mu       sync.RWMutex
	tenants  map[string]*models.Tenant
}

func NewMockTenantRepository() *MockTenantRepository {
	return &MockTenantRepository{
		tenants: make(map[string]*models.Tenant),
	}
}

func (m *MockTenantRepository) Create(ctx context.Context, tenant *models.Tenant) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if tenant.ID == "" {
		tenant.ID = uuid.New().String()
	}
	if tenant.CreatedAt.IsZero() {
		tenant.CreatedAt = time.Now()
	}
	m.tenants[tenant.ID] = tenant
	return nil
}

func (m *MockTenantRepository) GetByID(ctx context.Context, id string) (*models.Tenant, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.tenants[id], nil
}

func (m *MockTenantRepository) List(ctx context.Context) ([]*models.Tenant, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var result []*models.Tenant
	for _, tenant := range m.tenants {
		result = append(result, tenant)
	}
	return result, nil
}
