package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/mbookeeping/transaction_service/internal/models"
	"github.com/mbookeeping/transaction_service/internal/repository"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// MockJournalClient is a mock implementation of JournalClient
type MockJournalClient struct {
	mu              sync.RWMutex
	entryIDs        map[string]string
	lastEffect      *models.TransactionEffectInput
	shouldFail      bool
	createCallCount int
}

func NewMockJournalClient() *MockJournalClient {
	return &MockJournalClient{
		entryIDs: make(map[string]string),
	}
}

func (m *MockJournalClient) PostTransactionEffect(ctx context.Context, tenantID string, effect *models.TransactionEffectInput) (*models.TransactionEffectResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.createCallCount++
	m.lastEffect = effect
	if m.shouldFail {
		return nil, errors.New("journal service error")
	}

	if entryID, ok := m.entryIDs[effect.TransactionID]; ok {
		return &models.TransactionEffectResult{EntryID: entryID}, nil
	}

	entryID := fmt.Sprintf("journal-%s", effect.TransactionID)
	m.entryIDs[effect.TransactionID] = entryID
	return &models.TransactionEffectResult{EntryID: entryID}, nil
}

func (m *MockJournalClient) GetCallCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.createCallCount
}

func (m *MockJournalClient) SetShouldFail(shouldFail bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.shouldFail = shouldFail
}

func (m *MockJournalClient) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.entryIDs = make(map[string]string)
	m.lastEffect = nil
	m.createCallCount = 0
}

// MockRateClient is a mock implementation of RateClient
type MockRateClient struct {
	mu         sync.RWMutex
	rates      map[string]decimal.Decimal
	shouldFail bool
}

func NewMockRateClient() *MockRateClient {
	return &MockRateClient{
		rates: map[string]decimal.Decimal{
			"HKD-CNY": decimal.NewFromFloat(1.15),
			"CNY-HKD": decimal.NewFromFloat(0.87),
		},
	}
}

func (m *MockRateClient) GetRate(ctx context.Context, fromCurrency, toCurrency string) (decimal.Decimal, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.shouldFail {
		return decimal.Zero, errors.New("rate service error")
	}
	key := fromCurrency + "-" + toCurrency
	if rate, ok := m.rates[key]; ok {
		return rate, nil
	}
	return decimal.NewFromFloat(1), nil
}

func (m *MockRateClient) Convert(ctx context.Context, amount decimal.Decimal, fromCurrency, toCurrency string) (decimal.Decimal, error) {
	rate, err := m.GetRate(ctx, fromCurrency, toCurrency)
	if err != nil {
		return decimal.Zero, err
	}
	return amount.Mul(rate), nil
}

func (m *MockRateClient) SetShouldFail(shouldFail bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.shouldFail = shouldFail
}

func newTestTransactionService() (*TransactionService, *repository.MockTransactionRepository, *MockJournalClient, *MockRateClient) {
	logger := zap.NewNop()
	repo := repository.NewMockTransactionRepository()
	journalClient := NewMockJournalClient()
	rateClient := NewMockRateClient()
	svc := NewTransactionService(repo, journalClient, rateClient, logger)
	return svc, repo, journalClient, rateClient
}

func TestValidateCreateInput(t *testing.T) {
	svc, _, _, _ := newTestTransactionService()

	t.Run("empty transaction type", func(t *testing.T) {
		err := svc.validateCreateInput(CreateTransactionInput{
			Type: "",
			Legs: []CreateLegInput{{Amount: decimal.NewFromInt(100)}},
		})
		assert.ErrorIs(t, err, ErrInvalidTransaction)
		assert.Contains(t, err.Error(), "transaction type is required")
	})

	t.Run("expense without legs", func(t *testing.T) {
		err := svc.validateCreateInput(CreateTransactionInput{
			Type: models.TransactionTypeExpense,
			Legs: []CreateLegInput{},
		})
		assert.ErrorIs(t, err, ErrInvalidTransaction)
		assert.Contains(t, err.Error(), "at least 1 leg required")
	})

	t.Run("aa_split with single leg", func(t *testing.T) {
		err := svc.validateCreateInput(CreateTransactionInput{
			Type: models.TransactionTypeAASplit,
			Legs: []CreateLegInput{{Amount: decimal.NewFromInt(100)}},
		})
		assert.ErrorIs(t, err, ErrInvalidTransaction)
		assert.Contains(t, err.Error(), "at least 2 legs required")
	})

	t.Run("zero amount leg", func(t *testing.T) {
		sourceAccountID := "acc-source"
		err := svc.validateCreateInput(CreateTransactionInput{
			Type:            models.TransactionTypeExpense,
			SourceAccountID: &sourceAccountID,
			Legs:            []CreateLegInput{{Amount: decimal.Zero}},
		})
		assert.ErrorIs(t, err, ErrInvalidTransaction)
		assert.Contains(t, err.Error(), "amount must be positive")
	})

	t.Run("negative amount leg", func(t *testing.T) {
		sourceAccountID := "acc-source"
		err := svc.validateCreateInput(CreateTransactionInput{
			Type:            models.TransactionTypeExpense,
			SourceAccountID: &sourceAccountID,
			Legs:            []CreateLegInput{{Amount: decimal.NewFromInt(-100)}},
		})
		assert.ErrorIs(t, err, ErrInvalidTransaction)
		assert.Contains(t, err.Error(), "amount must be positive")
	})

	t.Run("valid expense input", func(t *testing.T) {
		sourceAccountID := "acc-source"
		err := svc.validateCreateInput(CreateTransactionInput{
			Type:            models.TransactionTypeExpense,
			SourceAccountID: &sourceAccountID,
			Legs:            []CreateLegInput{{Amount: decimal.NewFromInt(100)}},
		})
		assert.NoError(t, err)
	})

	t.Run("income requires destination account", func(t *testing.T) {
		err := svc.validateCreateInput(CreateTransactionInput{
			Type: models.TransactionTypeIncome,
			Legs: []CreateLegInput{{Amount: decimal.NewFromInt(100)}},
		})
		assert.ErrorIs(t, err, ErrInvalidTransaction)
		assert.Contains(t, err.Error(), "destination_account_id is required for income")
	})

	t.Run("valid aa_split input with multiple legs", func(t *testing.T) {
		err := svc.validateCreateInput(CreateTransactionInput{
			Type: models.TransactionTypeAASplit,
			Legs: []CreateLegInput{
				{Amount: decimal.NewFromInt(100)},
				{Amount: decimal.NewFromInt(100)},
			},
		})
		assert.NoError(t, err)
	})

	t.Run("transfer requires source and destination accounts", func(t *testing.T) {
		err := svc.validateCreateInput(CreateTransactionInput{
			Type: models.TransactionTypeTransfer,
			Legs: []CreateLegInput{{Amount: decimal.NewFromInt(100)}},
		})
		assert.ErrorIs(t, err, ErrInvalidTransaction)
		assert.Contains(t, err.Error(), "source_account_id is required for transfer")

		sourceAccountID := "acc-source"
		err = svc.validateCreateInput(CreateTransactionInput{
			Type:            models.TransactionTypeTransfer,
			SourceAccountID: &sourceAccountID,
			Legs:            []CreateLegInput{{Amount: decimal.NewFromInt(100)}},
		})
		assert.ErrorIs(t, err, ErrInvalidTransaction)
		assert.Contains(t, err.Error(), "destination_account_id is required for transfer")
	})

	t.Run("transfer requires different source and destination accounts", func(t *testing.T) {
		accountID := "acc-shared"
		err := svc.validateCreateInput(CreateTransactionInput{
			Type:                 models.TransactionTypeTransfer,
			SourceAccountID:      &accountID,
			DestinationAccountID: &accountID,
			Legs:                 []CreateLegInput{{Amount: decimal.NewFromInt(100)}},
		})
		assert.ErrorIs(t, err, ErrInvalidTransaction)
		assert.Contains(t, err.Error(), "must differ for transfer")
	})
}

func TestCreateTransaction(t *testing.T) {
	svc, _, journalClient, _ := newTestTransactionService()
	ctx := context.Background()
	tenantID := uuid.New()
	userID := uuid.New()

	t.Run("create expense transaction", func(t *testing.T) {
		sourceAccountID := "acc-expense"
		input := CreateTransactionInput{
			Type:            models.TransactionTypeExpense,
			Description:     "Lunch",
			Currency:        "HKD",
			SourceAccountID: &sourceAccountID,
			Legs: []CreateLegInput{
				{
					FromPartyType:   models.PartyTypeUser,
					FromPartyUserID: &userID,
					ToPartyType:     models.PartyTypeExternal,
					ToPartyName:     "Restaurant",
					Amount:          decimal.NewFromInt(100),
					Direction:       models.DirectionExpense,
				},
			},
		}

		tx, err := svc.Create(ctx, tenantID, userID, input)
		require.NoError(t, err)
		assert.NotNil(t, tx)
		assert.NotEmpty(t, tx.ID)
		assert.Equal(t, tenantID, tx.TenantID)
		assert.Equal(t, userID, tx.UserID)
		assert.Equal(t, models.TransactionTypeExpense, tx.Type)
		assert.Equal(t, "Lunch", tx.Description)
		assert.Equal(t, models.TransactionStatusPending, tx.Status)
		assert.Len(t, tx.Legs, 1)
		assert.Equal(t, decimal.NewFromInt(100), tx.Legs[0].Amount)
		assert.Equal(t, "HKD", tx.Legs[0].Currency)
	})

	t.Run("create transfer transaction", func(t *testing.T) {
		toUserID := uuid.New()
		sourceAccountID := "acc-source"
		destinationAccountID := "acc-destination"
		journalClient.Clear()
		input := CreateTransactionInput{
			Type:                 models.TransactionTypeTransfer,
			Description:          "Money transfer",
			Currency:             "HKD",
			SourceAccountID:      &sourceAccountID,
			DestinationAccountID: &destinationAccountID,
			Legs: []CreateLegInput{
				{
					FromPartyType:   models.PartyTypeUser,
					FromPartyUserID: &userID,
					ToPartyType:     models.PartyTypeUser,
					ToPartyUserID:   &toUserID,
					Amount:          decimal.NewFromInt(500),
					Direction:       models.DirectionExpense,
				},
			},
		}

		tx, err := svc.Create(ctx, tenantID, userID, input)
		require.NoError(t, err)
		assert.NotNil(t, tx)
		assert.Equal(t, models.TransactionTypeTransfer, tx.Type)
		assert.Equal(t, models.TransactionStatusCompleted, tx.Status)
		assert.Len(t, tx.Legs, 1)
		assert.Equal(t, 1, journalClient.GetCallCount())
	})

	t.Run("transaction stored in repository", func(t *testing.T) {
		destinationAccountID := "acc-income"
		input := CreateTransactionInput{
			Type:                 models.TransactionTypeIncome,
			Description:          "Salary",
			Currency:             "HKD",
			DestinationAccountID: &destinationAccountID,
			Legs: []CreateLegInput{
				{
					FromPartyType: models.PartyTypeExternal,
					FromPartyName: "Employer",
					ToPartyType:   models.PartyTypeUser,
					ToPartyUserID: &userID,
					Amount:        decimal.NewFromInt(10000),
					Direction:     models.DirectionIncome,
				},
			},
		}

		tx, err := svc.Create(ctx, tenantID, userID, input)
		require.NoError(t, err)

		retrieved, err := svc.GetByID(ctx, tenantID, tx.ID)
		require.NoError(t, err)
		assert.NotNil(t, retrieved)
		assert.Equal(t, tx.ID, retrieved.ID)
		assert.Equal(t, "Salary", retrieved.Description)
	})

	t.Run("create transaction honors provided occurrence time", func(t *testing.T) {
		occurredAt := time.Date(2026, time.March, 20, 8, 30, 0, 0, time.UTC)
		sourceAccountID := "acc-dated-expense"
		tx, err := svc.Create(ctx, tenantID, userID, CreateTransactionInput{
			Type:            models.TransactionTypeExpense,
			Description:     "Dated Expense",
			Currency:        "HKD",
			OccurredAt:      &occurredAt,
			SourceAccountID: &sourceAccountID,
			Legs: []CreateLegInput{
				{
					FromPartyType:   models.PartyTypeUser,
					FromPartyUserID: &userID,
					ToPartyType:     models.PartyTypeExternal,
					ToPartyName:     "Merchant",
					Amount:          decimal.NewFromInt(88),
					Direction:       models.DirectionExpense,
				},
			},
		})
		require.NoError(t, err)
		assert.True(t, tx.OccurredAt.Equal(occurredAt))
		assert.True(t, tx.CreatedAt.Equal(occurredAt))
		assert.True(t, tx.UpdatedAt.Equal(occurredAt))
	})

	t.Run("create transaction persists explicit category and occurred fields", func(t *testing.T) {
		occurredAt := time.Date(2026, time.March, 5, 9, 15, 0, 0, time.UTC)
		categoryID := uuid.New()
		sourceAccountID := "acc-category-expense"
		tx, err := svc.Create(ctx, tenantID, userID, CreateTransactionInput{
			Type:            models.TransactionTypeExpense,
			Description:     "Categorized Expense",
			Currency:        "HKD",
			CategoryID:      &categoryID,
			OccurredAt:      &occurredAt,
			SourceAccountID: &sourceAccountID,
			Legs: []CreateLegInput{
				{
					FromPartyType:   models.PartyTypeUser,
					FromPartyUserID: &userID,
					ToPartyType:     models.PartyTypeExternal,
					ToPartyName:     "Vendor",
					Amount:          decimal.NewFromInt(120),
					Direction:       models.DirectionExpense,
				},
			},
		})
		require.NoError(t, err)
		require.NotNil(t, tx.CategoryID)
		assert.Equal(t, categoryID, *tx.CategoryID)
		assert.True(t, tx.OccurredAt.Equal(occurredAt))

		stored, err := svc.GetByID(ctx, tenantID, tx.ID)
		require.NoError(t, err)
		require.NotNil(t, stored.CategoryID)
		assert.Equal(t, categoryID, *stored.CategoryID)
		assert.True(t, stored.OccurredAt.Equal(occurredAt))
	})

	t.Run("expense does not auto-create journal entry", func(t *testing.T) {
		journalClient.Clear()
		sourceAccountID := "acc-no-autopost"

		input := CreateTransactionInput{
			Type:            models.TransactionTypeExpense,
			Description:     "Dinner",
			Currency:        "HKD",
			SourceAccountID: &sourceAccountID,
			Legs: []CreateLegInput{
				{
					FromPartyType:   models.PartyTypeUser,
					FromPartyUserID: &userID,
					ToPartyType:     models.PartyTypeExternal,
					ToPartyName:     "Restaurant",
					Amount:          decimal.NewFromInt(200),
					Direction:       models.DirectionExpense,
				},
			},
		}

		_, err := svc.Create(ctx, tenantID, userID, input)
		require.NoError(t, err)

		assert.Equal(t, 0, journalClient.GetCallCount())
	})
}

func TestGetByID(t *testing.T) {
	svc, _, _, _ := newTestTransactionService()
	ctx := context.Background()
	tenantID := uuid.New()
	userID := uuid.New()

	t.Run("transaction not found", func(t *testing.T) {
		randomID := uuid.New()
		tx, err := svc.GetByID(ctx, tenantID, randomID)
		assert.ErrorIs(t, err, ErrTransactionNotFound)
		assert.Nil(t, tx)
	})

	t.Run("get existing transaction", func(t *testing.T) {
		// Create a transaction first
		sourceAccountID := "acc-get-expense"
		input := CreateTransactionInput{
			Type:            models.TransactionTypeExpense,
			Description:     "Test Expense",
			Currency:        "HKD",
			SourceAccountID: &sourceAccountID,
			Legs: []CreateLegInput{
				{
					FromPartyType:   models.PartyTypeUser,
					FromPartyUserID: &userID,
					ToPartyType:     models.PartyTypeExternal,
					ToPartyName:     "Merchant",
					Amount:          decimal.NewFromInt(150),
					Direction:       models.DirectionExpense,
				},
			},
		}

		created, err := svc.Create(ctx, tenantID, userID, input)
		require.NoError(t, err)

		retrieved, err := svc.GetByID(ctx, tenantID, created.ID)
		require.NoError(t, err)
		assert.NotNil(t, retrieved)
		assert.Equal(t, created.ID, retrieved.ID)
		assert.Equal(t, "Test Expense", retrieved.Description)
	})
}

func TestListTransactions(t *testing.T) {
	svc, _, _, _ := newTestTransactionService()
	ctx := context.Background()
	tenantID := uuid.New()
	userID := uuid.New()

	t.Run("list all transactions", func(t *testing.T) {
		// Create multiple transactions
		for i := 1; i <= 3; i++ {
			sourceAccountID := fmt.Sprintf("acc-expense-%d", i)
			input := CreateTransactionInput{
				Type:            models.TransactionTypeExpense,
				Description:     "Expense " + string(rune('A'+i-1)),
				Currency:        "HKD",
				SourceAccountID: &sourceAccountID,
				Legs: []CreateLegInput{
					{
						FromPartyType:   models.PartyTypeUser,
						FromPartyUserID: &userID,
						ToPartyType:     models.PartyTypeExternal,
						ToPartyName:     "Merchant",
						Amount:          decimal.NewFromInt(int64(i * 100)),
						Direction:       models.DirectionExpense,
					},
				},
			}
			_, err := svc.Create(ctx, tenantID, userID, input)
			require.NoError(t, err)
		}

		transactions, err := svc.List(ctx, tenantID, nil, nil)
		require.NoError(t, err)
		assert.Len(t, transactions, 3)
	})

	t.Run("list transactions with date filter", func(t *testing.T) {
		tenantID2 := uuid.New()
		userID2 := uuid.New()
		destinationAccountID := "acc-income-list"

		now := time.Now()
		// Create a transaction
		input := CreateTransactionInput{
			Type:                 models.TransactionTypeIncome,
			Description:          "Recent Income",
			Currency:             "HKD",
			DestinationAccountID: &destinationAccountID,
			Legs: []CreateLegInput{
				{
					FromPartyType: models.PartyTypeExternal,
					FromPartyName: "Client",
					ToPartyType:   models.PartyTypeUser,
					ToPartyUserID: &userID2,
					Amount:        decimal.NewFromInt(5000),
					Direction:     models.DirectionIncome,
				},
			},
		}
		_, err := svc.Create(ctx, tenantID2, userID2, input)
		require.NoError(t, err)

		// List from now (should include the transaction)
		transactions, err := svc.List(ctx, tenantID2, &now, nil)
		require.NoError(t, err)
		assert.Len(t, transactions, 1)

		// List from future (should not include)
		future := now.Add(time.Hour)
		transactions, err = svc.List(ctx, tenantID2, &future, nil)
		require.NoError(t, err)
		assert.Len(t, transactions, 0)
	})

	t.Run("empty list for tenant with no transactions", func(t *testing.T) {
		newTenantID := uuid.New()
		transactions, err := svc.List(ctx, newTenantID, nil, nil)
		require.NoError(t, err)
		assert.Len(t, transactions, 0)
	})
}

func TestCompleteTransaction(t *testing.T) {
	svc, _, journalClient, _ := newTestTransactionService()
	ctx := context.WithValue(context.Background(), "auth_token", "test-token")
	tenantID := uuid.New()
	userID := uuid.New()

	t.Run("complete pending transaction", func(t *testing.T) {
		sourceAccountID := "acc-expense-source"
		input := CreateTransactionInput{
			Type:            models.TransactionTypeExpense,
			Description:     "Taxi",
			Currency:        "HKD",
			SourceAccountID: &sourceAccountID,
			Legs: []CreateLegInput{
				{
					FromPartyType:   models.PartyTypeUser,
					FromPartyUserID: &userID,
					ToPartyType:     models.PartyTypeExternal,
					ToPartyName:     "Taxi Driver",
					Amount:          decimal.NewFromInt(80),
					Direction:       models.DirectionExpense,
				},
			},
		}

		tx, err := svc.Create(ctx, tenantID, userID, input)
		require.NoError(t, err)
		assert.Equal(t, models.TransactionStatusPending, tx.Status)

		completed, err := svc.Complete(ctx, tenantID, tx.ID)
		require.NoError(t, err)
		assert.Equal(t, models.TransactionStatusCompleted, completed.Status)
		assert.Equal(t, 1, journalClient.GetCallCount())
		require.NotNil(t, completed.CompletedAt)
		require.NotNil(t, journalClient.lastEffect)
		assert.Equal(t, tx.ID.String(), journalClient.lastEffect.TransactionID)
		assert.Equal(t, "HKD", journalClient.lastEffect.Currency)
		assert.Equal(t, sourceAccountID, journalClient.lastEffect.SourceAccountID)
		require.NotNil(t, completed.Metadata)
		require.NotNil(t, completed.JournalEntryID)
		assert.Equal(t, fmt.Sprintf("journal-%s", tx.ID.String()), *completed.JournalEntryID)

		var metadata map[string]string
		require.NoError(t, json.Unmarshal([]byte(*completed.Metadata), &metadata))
		assert.Equal(t, fmt.Sprintf("journal-%s", tx.ID.String()), metadata["journal_entry_id"])
	})

	t.Run("complete non-pending transaction", func(t *testing.T) {
		sourceAccountID := "acc-complete-nonpending"
		input := CreateTransactionInput{
			Type:            models.TransactionTypeExpense,
			Description:     "Already Completed",
			Currency:        "HKD",
			SourceAccountID: &sourceAccountID,
			Legs: []CreateLegInput{
				{
					FromPartyType:   models.PartyTypeUser,
					FromPartyUserID: &userID,
					ToPartyType:     models.PartyTypeExternal,
					ToPartyName:     "Store",
					Amount:          decimal.NewFromInt(50),
					Direction:       models.DirectionExpense,
				},
			},
		}

		tx, err := svc.Create(ctx, tenantID, userID, input)
		require.NoError(t, err)

		// Complete first time
		_, err = svc.Complete(ctx, tenantID, tx.ID)
		require.NoError(t, err)

		// Try to complete again
		_, err = svc.Complete(ctx, tenantID, tx.ID)
		assert.ErrorIs(t, err, ErrInvalidTransaction)
		assert.Contains(t, err.Error(), "not pending")
	})

	t.Run("journal failure keeps transaction pending", func(t *testing.T) {
		journalClient.SetShouldFail(true)
		defer journalClient.SetShouldFail(false)

		metadata := `{"category_id":"cat-1","date":"2026-03-24"}`
		sourceAccountID := "acc-posting-failure"
		tx, err := svc.Create(ctx, tenantID, userID, CreateTransactionInput{
			Type:            models.TransactionTypeExpense,
			Description:     "Posting Failure",
			Currency:        "HKD",
			Metadata:        &metadata,
			SourceAccountID: &sourceAccountID,
			Legs: []CreateLegInput{
				{
					FromPartyType:   models.PartyTypeUser,
					FromPartyUserID: &userID,
					ToPartyType:     models.PartyTypeExternal,
					ToPartyName:     "Vendor",
					Amount:          decimal.NewFromInt(42),
					Direction:       models.DirectionExpense,
				},
			},
		})
		require.NoError(t, err)

		_, err = svc.Complete(ctx, tenantID, tx.ID)
		require.Error(t, err)

		stored, err := svc.GetByID(ctx, tenantID, tx.ID)
		require.NoError(t, err)
		assert.Equal(t, models.TransactionStatusPending, stored.Status)
		require.NotNil(t, stored.Metadata)
		var metadataPayload map[string]string
		require.NoError(t, json.Unmarshal([]byte(*stored.Metadata), &metadataPayload))
		assert.Equal(t, "cat-1", metadataPayload["category_id"])
		assert.Equal(t, "2026-03-24", metadataPayload["date"])
		assert.Equal(t, sourceAccountID, metadataPayload["source_account_id"])
		assert.Empty(t, metadataPayload["journal_entry_id"])
	})

	t.Run("expense completion fails when journal client is unavailable", func(t *testing.T) {
		svcWithoutJournal := NewTransactionService(repository.NewMockTransactionRepository(), nil, NewMockRateClient(), zap.NewNop())

		sourceAccountID := "acc-journal-unavailable"
		tx, err := svcWithoutJournal.Create(ctx, tenantID, userID, CreateTransactionInput{
			Type:            models.TransactionTypeExpense,
			Description:     "Needs journal",
			Currency:        "HKD",
			SourceAccountID: &sourceAccountID,
			Legs: []CreateLegInput{
				{
					FromPartyType:   models.PartyTypeUser,
					FromPartyUserID: &userID,
					ToPartyType:     models.PartyTypeExternal,
					ToPartyName:     "Merchant",
					Amount:          decimal.NewFromInt(18),
					Direction:       models.DirectionExpense,
				},
			},
		})
		require.NoError(t, err)

		_, err = svcWithoutJournal.Complete(ctx, tenantID, tx.ID)
		require.ErrorIs(t, err, ErrJournalUnavailable)
	})
}

func TestCancelTransaction(t *testing.T) {
	svc, _, _, _ := newTestTransactionService()
	ctx := context.WithValue(context.Background(), "auth_token", "test-token")
	tenantID := uuid.New()
	userID := uuid.New()

	t.Run("cancel pending transaction", func(t *testing.T) {
		sourceAccountID := "acc-cancel-pending"
		input := CreateTransactionInput{
			Type:            models.TransactionTypeExpense,
			Description:     "Cancellable",
			Currency:        "HKD",
			SourceAccountID: &sourceAccountID,
			Legs: []CreateLegInput{
				{
					FromPartyType:   models.PartyTypeUser,
					FromPartyUserID: &userID,
					ToPartyType:     models.PartyTypeExternal,
					ToPartyName:     "Store",
					Amount:          decimal.NewFromInt(30),
					Direction:       models.DirectionExpense,
				},
			},
		}

		tx, err := svc.Create(ctx, tenantID, userID, input)
		require.NoError(t, err)

		cancelled, err := svc.Cancel(ctx, tenantID, tx.ID)
		require.NoError(t, err)
		assert.Equal(t, models.TransactionStatusCancelled, cancelled.Status)
	})

	t.Run("cancel completed transaction fails", func(t *testing.T) {
		sourceAccountID := "acc-cancel-completed"
		input := CreateTransactionInput{
			Type:            models.TransactionTypeExpense,
			Description:     "Already Done",
			Currency:        "HKD",
			SourceAccountID: &sourceAccountID,
			Legs: []CreateLegInput{
				{
					FromPartyType:   models.PartyTypeUser,
					FromPartyUserID: &userID,
					ToPartyType:     models.PartyTypeExternal,
					ToPartyName:     "Shop",
					Amount:          decimal.NewFromInt(25),
					Direction:       models.DirectionExpense,
				},
			},
		}

		tx, err := svc.Create(ctx, tenantID, userID, input)
		require.NoError(t, err)

		_, err = svc.Complete(ctx, tenantID, tx.ID)
		require.NoError(t, err)

		_, err = svc.Cancel(ctx, tenantID, tx.ID)
		assert.ErrorIs(t, err, ErrInvalidTransaction)
		assert.Contains(t, err.Error(), "only pending transactions can be cancelled")
	})
}

func TestCreateExpense(t *testing.T) {
	svc, _, _, _ := newTestTransactionService()
	ctx := context.Background()
	tenantID := uuid.New()
	userID := uuid.New()

	t.Run("create expense successfully", func(t *testing.T) {
		tx, err := svc.CreateExpense(ctx, tenantID, userID, CreateExpenseInput{
			Description:     "Coffee",
			Amount:          decimal.NewFromInt(35),
			Currency:        "HKD",
			FromUserID:      userID,
			ToExternal:      "Coffee Shop",
			SourceAccountID: "acc-expense-create",
		})
		require.NoError(t, err)
		assert.NotNil(t, tx)
		assert.Equal(t, models.TransactionTypeExpense, tx.Type)
		assert.Len(t, tx.Legs, 1)
		assert.Equal(t, decimal.NewFromInt(35), tx.Legs[0].Amount)
	})
}

func TestCreateIncome(t *testing.T) {
	svc, _, _, _ := newTestTransactionService()
	ctx := context.Background()
	tenantID := uuid.New()
	userID := uuid.New()

	t.Run("create income successfully", func(t *testing.T) {
		tx, err := svc.CreateIncome(ctx, tenantID, userID, CreateIncomeInput{
			Description:          "Freelance work",
			Amount:               decimal.NewFromInt(5000),
			Currency:             "HKD",
			ToUserID:             userID,
			FromExternal:         "Client Corp",
			DestinationAccountID: "acc-income-create",
		})
		require.NoError(t, err)
		assert.NotNil(t, tx)
		assert.Equal(t, models.TransactionTypeIncome, tx.Type)
		assert.Len(t, tx.Legs, 1)
		assert.Equal(t, models.DirectionIncome, tx.Legs[0].Direction)
	})
}

func TestCreateTransfer(t *testing.T) {
	svc, _, journalClient, _ := newTestTransactionService()
	ctx := context.Background()
	tenantID := uuid.New()
	fromUserID := uuid.New()
	toUserID := uuid.New()

	t.Run("create transfer successfully", func(t *testing.T) {
		tx, err := svc.CreateTransfer(ctx, tenantID, fromUserID, CreateTransferInput{
			Description:          "Rent payment",
			Amount:               decimal.NewFromInt(10000),
			Currency:             "HKD",
			FromUserID:           fromUserID,
			ToUserID:             toUserID,
			SourceAccountID:      "acc-source",
			DestinationAccountID: "acc-destination",
		})
		require.NoError(t, err)
		assert.NotNil(t, tx)
		assert.Equal(t, models.TransactionTypeTransfer, tx.Type)
		assert.Equal(t, models.TransactionStatusCompleted, tx.Status)
		assert.Len(t, tx.Legs, 1)
		assert.Equal(t, decimal.NewFromInt(10000), tx.Legs[0].Amount)
		assert.Equal(t, 1, journalClient.GetCallCount())
	})
}

func TestBuildTransactionEffectAppliesSettlementOverrides(t *testing.T) {
	sourceAccountID := "acc-source"
	destinationAccountID := "acc-destination"

	t.Run("expense posts settlement override into journal effect", func(t *testing.T) {
		userID := uuid.New()
		tenantID := uuid.New()
		metadata := `{"source_amount":"624.50","source_currency":"HKD"}`

		effect := buildTransactionEffect(&models.Transaction{
			ID:              uuid.New(),
			TenantID:        tenantID,
			UserID:          userID,
			Type:            models.TransactionTypeExpense,
			Description:     "Foreign card expense",
			SourceAccountID: &sourceAccountID,
			Metadata:        &metadata,
			OccurredAt:      time.Date(2026, time.March, 24, 8, 0, 0, 0, time.UTC),
			Legs: []*models.Leg{
				{
					FromParty: models.Party{Type: models.PartyTypeUser, UserID: &userID},
					ToParty:   models.Party{Type: models.PartyTypeExternal, Name: "Merchant"},
					Amount:    decimal.RequireFromString("80"),
					Currency:  "USD",
					Direction: models.DirectionExpense,
				},
			},
		})

		require.NotNil(t, effect)
		assert.Equal(t, "HKD", effect.Currency)
		require.Len(t, effect.Legs, 1)
		assert.True(t, effect.Legs[0].Amount.Equal(decimal.RequireFromString("624.5")))
		assert.Nil(t, effect.DestinationAmount)
		assert.Empty(t, effect.DestinationCurrency)
	})

	t.Run("transfer carries explicit destination override for fx posting", func(t *testing.T) {
		userID := uuid.New()
		tenantID := uuid.New()
		metadata := `{"destination_amount":"780.00","destination_currency":"HKD"}`

		effect := buildTransactionEffect(&models.Transaction{
			ID:                   uuid.New(),
			TenantID:             tenantID,
			UserID:               userID,
			Type:                 models.TransactionTypeTransfer,
			Description:          "FX transfer",
			SourceAccountID:      &sourceAccountID,
			DestinationAccountID: &destinationAccountID,
			Metadata:             &metadata,
			OccurredAt:           time.Date(2026, time.March, 24, 8, 0, 0, 0, time.UTC),
			Legs: []*models.Leg{
				{
					FromParty: models.Party{Type: models.PartyTypeUser, UserID: &userID},
					ToParty:   models.Party{Type: models.PartyTypeUser, UserID: &userID},
					Amount:    decimal.RequireFromString("100"),
					Currency:  "USD",
					Direction: models.DirectionExpense,
				},
			},
		})

		require.NotNil(t, effect)
		assert.Equal(t, "USD", effect.Currency)
		require.NotNil(t, effect.DestinationAmount)
		assert.True(t, effect.DestinationAmount.Equal(decimal.RequireFromString("780")))
		assert.Equal(t, "HKD", effect.DestinationCurrency)
	})
}

func TestCreateAASplit(t *testing.T) {
	svc, _, journalClient, _ := newTestTransactionService()
	ctx := context.Background()
	tenantID := uuid.New()
	payerID := uuid.New()
	splitUser1ID := uuid.New()
	splitUser2ID := uuid.New()

	t.Run("create aa split with 2 other users", func(t *testing.T) {
		journalClient.Clear()

		totalAmount := decimal.NewFromInt(300) // 300 / 3 = 100 each
		splitAmount := decimal.NewFromInt(100)

		tx, err := svc.CreateAASplit(ctx, tenantID, payerID, CreateAASplitInput{
			Description: "Dinner split",
			TotalAmount: totalAmount,
			Currency:    "HKD",
			PayerUserID: payerID,
			SplitUsers:  []uuid.UUID{splitUser1ID, splitUser2ID},
			SplitAmount: splitAmount,
		})
		require.NoError(t, err)
		assert.NotNil(t, tx)
		assert.Equal(t, models.TransactionTypeAASplit, tx.Type)
		// 1 leg for payer to external + 2 legs for split users to payer = 3 legs
		assert.Len(t, tx.Legs, 3)

		assert.Equal(t, 0, journalClient.GetCallCount())
	})

	t.Run("aa split creates receivable legs", func(t *testing.T) {
		totalAmount := decimal.NewFromInt(600)
		splitAmount := decimal.NewFromInt(200)

		tx, err := svc.CreateAASplit(ctx, tenantID, payerID, CreateAASplitInput{
			Description: "Lunch split",
			TotalAmount: totalAmount,
			Currency:    "HKD",
			PayerUserID: payerID,
			SplitUsers:  []uuid.UUID{splitUser1ID, splitUser2ID},
			SplitAmount: splitAmount,
		})
		require.NoError(t, err)

		// Check that receivable legs exist for split users
		receivableCount := 0
		for _, leg := range tx.Legs {
			if leg.Direction == models.DirectionReceivable {
				receivableCount++
				assert.Equal(t, payerID, *leg.ToParty.UserID)
			}
		}
		assert.Equal(t, 2, receivableCount)
	})
}

func TestCreateRepayment(t *testing.T) {
	svc, _, _, _ := newTestTransactionService()
	ctx := context.Background()
	tenantID := uuid.New()
	fromUserID := uuid.New()
	toUserID := uuid.New()

	t.Run("create repayment without waiver", func(t *testing.T) {
		tx, err := svc.CreateRepayment(ctx, tenantID, fromUserID, CreateRepaymentInput{
			Description: "Pay back loan",
			Amount:      decimal.NewFromInt(500),
			Currency:    "HKD",
			FromUserID:  fromUserID,
			ToUserID:    toUserID,
			WaiveAmount: decimal.Zero,
		})
		require.NoError(t, err)
		assert.NotNil(t, tx)
		assert.Equal(t, models.TransactionTypeRepayment, tx.Type)
		assert.Len(t, tx.Legs, 1)
		assert.Equal(t, models.DirectionIncome, tx.Legs[0].Direction)
	})

	t.Run("create repayment with partial waiver", func(t *testing.T) {
		tx, err := svc.CreateRepayment(ctx, tenantID, fromUserID, CreateRepaymentInput{
			Description: "Partial repayment with waiver",
			Amount:      decimal.NewFromInt(400),
			Currency:    "HKD",
			FromUserID:  fromUserID,
			ToUserID:    toUserID,
			WaiveAmount: decimal.NewFromInt(100),
		})
		require.NoError(t, err)
		assert.Len(t, tx.Legs, 2) // repayment + waiver
	})
}

func TestGetBalance(t *testing.T) {
	svc, repo, _, _ := newTestTransactionService()
	ctx := context.Background()
	tenantID := uuid.New()
	userID := uuid.New()

	t.Run("get initial balance", func(t *testing.T) {
		balance, err := svc.GetBalance(ctx, tenantID, userID)
		require.NoError(t, err)
		assert.True(t, balance.IsZero())
	})

	t.Run("get balance with transactions", func(t *testing.T) {
		// Add receivable transaction (user is owed money by another user)
		otherUserID := uuid.New()
		txID := uuid.New()
		repo.Create(ctx, &models.Transaction{
			ID:        txID,
			TenantID:  tenantID,
			UserID:    userID,
			Type:      models.TransactionTypeAASplit,
			Status:    models.TransactionStatusPending,
			CreatedAt: time.Now(),
		})
		repo.AddLeg(txID, &models.Leg{
			TransactionID: txID,
			FromParty:     models.Party{Type: models.PartyTypeUser, UserID: &otherUserID}, // other user pays
			ToParty:       models.Party{Type: models.PartyTypeUser, UserID: &userID},      // current user receives
			Amount:        decimal.NewFromInt(200),
			Direction:     models.DirectionReceivable,
			CreatedAt:     time.Now(),
		})

		balance, err := svc.GetBalance(ctx, tenantID, userID)
		require.NoError(t, err)
		assert.Equal(t, decimal.NewFromInt(200), balance)
	})
}
