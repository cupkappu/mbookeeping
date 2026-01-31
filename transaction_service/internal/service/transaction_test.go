package service

import (
	"context"
	"errors"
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
	mu             sync.RWMutex
	entries        []*models.JournalEntryInput
	shouldFail     bool
	createCallCount int
}

func NewMockJournalClient() *MockJournalClient {
	return &MockJournalClient{
		entries: make([]*models.JournalEntryInput, 0),
	}
}

func (m *MockJournalClient) CreateJournalEntry(ctx context.Context, tenantID string, entry *models.JournalEntryInput) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.createCallCount++
	if m.shouldFail {
		return errors.New("journal service error")
	}
	m.entries = append(m.entries, entry)
	return nil
}

func (m *MockJournalClient) GetEntries() []*models.JournalEntryInput {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.entries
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
	m.entries = make([]*models.JournalEntryInput, 0)
	m.createCallCount = 0
}

// MockRateClient is a mock implementation of RateClient
type MockRateClient struct {
	mu             sync.RWMutex
	rates          map[string]decimal.Decimal
	shouldFail     bool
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
		err := svc.validateCreateInput(CreateTransactionInput{
			Type: models.TransactionTypeExpense,
			Legs: []CreateLegInput{{Amount: decimal.Zero}},
		})
		assert.ErrorIs(t, err, ErrInvalidTransaction)
		assert.Contains(t, err.Error(), "amount must be positive")
	})

	t.Run("negative amount leg", func(t *testing.T) {
		err := svc.validateCreateInput(CreateTransactionInput{
			Type: models.TransactionTypeExpense,
			Legs: []CreateLegInput{{Amount: decimal.NewFromInt(-100)}},
		})
		assert.ErrorIs(t, err, ErrInvalidTransaction)
		assert.Contains(t, err.Error(), "amount must be positive")
	})

	t.Run("valid expense input", func(t *testing.T) {
		err := svc.validateCreateInput(CreateTransactionInput{
			Type: models.TransactionTypeExpense,
			Legs: []CreateLegInput{{Amount: decimal.NewFromInt(100)}},
		})
		assert.NoError(t, err)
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
}

func TestCreateTransaction(t *testing.T) {
	svc, _, journalClient, _ := newTestTransactionService()
	ctx := context.Background()
	tenantID := uuid.New()
	userID := uuid.New()

	t.Run("create expense transaction", func(t *testing.T) {
		input := CreateTransactionInput{
			Type:        models.TransactionTypeExpense,
			Description: "Lunch",
			Currency:    "HKD",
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
		input := CreateTransactionInput{
			Type:        models.TransactionTypeTransfer,
			Description: "Money transfer",
			Currency:    "HKD",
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
		assert.Len(t, tx.Legs, 1)
	})

	t.Run("transaction stored in repository", func(t *testing.T) {
		input := CreateTransactionInput{
			Type:        models.TransactionTypeIncome,
			Description: "Salary",
			Currency:    "HKD",
			Legs: []CreateLegInput{
				{
					FromPartyType:   models.PartyTypeExternal,
					FromPartyName:   "Employer",
					ToPartyType:     models.PartyTypeUser,
					ToPartyUserID:   &userID,
					Amount:          decimal.NewFromInt(10000),
					Direction:       models.DirectionIncome,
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

	t.Run("journal entry created for expense", func(t *testing.T) {
		journalClient.Clear()

		input := CreateTransactionInput{
			Type:        models.TransactionTypeExpense,
			Description: "Dinner",
			Currency:    "HKD",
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

		assert.Equal(t, 1, journalClient.GetCallCount())
		entries := journalClient.GetEntries()
		require.Len(t, entries, 1)
		assert.Equal(t, "Dinner", entries[0].Description)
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
		input := CreateTransactionInput{
			Type:        models.TransactionTypeExpense,
			Description: "Test Expense",
			Currency:    "HKD",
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
			input := CreateTransactionInput{
				Type:        models.TransactionTypeExpense,
				Description: "Expense " + string(rune('A'+i-1)),
				Currency:    "HKD",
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

		now := time.Now()
		// Create a transaction
		input := CreateTransactionInput{
			Type:        models.TransactionTypeIncome,
			Description: "Recent Income",
			Currency:    "HKD",
			Legs: []CreateLegInput{
				{
					FromPartyType:   models.PartyTypeExternal,
					FromPartyName:   "Client",
					ToPartyType:     models.PartyTypeUser,
					ToPartyUserID:   &userID2,
					Amount:          decimal.NewFromInt(5000),
					Direction:       models.DirectionIncome,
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
	svc, _, _, _ := newTestTransactionService()
	ctx := context.Background()
	tenantID := uuid.New()
	userID := uuid.New()

	t.Run("complete pending transaction", func(t *testing.T) {
		input := CreateTransactionInput{
			Type:        models.TransactionTypeExpense,
			Description: "Taxi",
			Currency:    "HKD",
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
	})

	t.Run("complete non-pending transaction", func(t *testing.T) {
		input := CreateTransactionInput{
			Type:        models.TransactionTypeExpense,
			Description: "Already Completed",
			Currency:    "HKD",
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
}

func TestCancelTransaction(t *testing.T) {
	svc, _, _, _ := newTestTransactionService()
	ctx := context.Background()
	tenantID := uuid.New()
	userID := uuid.New()

	t.Run("cancel pending transaction", func(t *testing.T) {
		input := CreateTransactionInput{
			Type:        models.TransactionTypeExpense,
			Description: "Cancellable",
			Currency:    "HKD",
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
		input := CreateTransactionInput{
			Type:        models.TransactionTypeExpense,
			Description: "Already Done",
			Currency:    "HKD",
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
			Description: "Coffee",
			Amount:      decimal.NewFromInt(35),
			Currency:    "HKD",
			FromUserID:  userID,
			ToExternal:  "Coffee Shop",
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
			Description:  "Freelance work",
			Amount:       decimal.NewFromInt(5000),
			Currency:     "HKD",
			ToUserID:     userID,
			FromExternal: "Client Corp",
		})
		require.NoError(t, err)
		assert.NotNil(t, tx)
		assert.Equal(t, models.TransactionTypeIncome, tx.Type)
		assert.Len(t, tx.Legs, 1)
		assert.Equal(t, models.DirectionIncome, tx.Legs[0].Direction)
	})
}

func TestCreateTransfer(t *testing.T) {
	svc, _, _, _ := newTestTransactionService()
	ctx := context.Background()
	tenantID := uuid.New()
	fromUserID := uuid.New()
	toUserID := uuid.New()

	t.Run("create transfer successfully", func(t *testing.T) {
		tx, err := svc.CreateTransfer(ctx, tenantID, fromUserID, CreateTransferInput{
			Description: "Rent payment",
			Amount:      decimal.NewFromInt(10000),
			Currency:    "HKD",
			FromUserID:  fromUserID,
			ToUserID:    toUserID,
		})
		require.NoError(t, err)
		assert.NotNil(t, tx)
		assert.Equal(t, models.TransactionTypeTransfer, tx.Type)
		assert.Len(t, tx.Legs, 1)
		assert.Equal(t, decimal.NewFromInt(10000), tx.Legs[0].Amount)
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
			Description:  "Dinner split",
			TotalAmount:  totalAmount,
			Currency:     "HKD",
			PayerUserID:  payerID,
			SplitUsers:   []uuid.UUID{splitUser1ID, splitUser2ID},
			SplitAmount:  splitAmount,
		})
		require.NoError(t, err)
		assert.NotNil(t, tx)
		assert.Equal(t, models.TransactionTypeAASplit, tx.Type)
		// 1 leg for payer to external + 2 legs for split users to payer = 3 legs
		assert.Len(t, tx.Legs, 3)

		// Verify journal entry was created
		assert.Equal(t, 1, journalClient.GetCallCount())
	})

	t.Run("aa split creates receivable legs", func(t *testing.T) {
		totalAmount := decimal.NewFromInt(600)
		splitAmount := decimal.NewFromInt(200)

		tx, err := svc.CreateAASplit(ctx, tenantID, payerID, CreateAASplitInput{
			Description:  "Lunch split",
			TotalAmount:  totalAmount,
			Currency:     "HKD",
			PayerUserID:  payerID,
			SplitUsers:   []uuid.UUID{splitUser1ID, splitUser2ID},
			SplitAmount:  splitAmount,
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
			ID:       txID,
			TenantID: tenantID,
			UserID:   userID,
			Type:     models.TransactionTypeAASplit,
			Status:   models.TransactionStatusPending,
			CreatedAt: time.Now(),
		})
		repo.AddLeg(txID, &models.Leg{
			TransactionID: txID,
			FromParty:     models.Party{Type: models.PartyTypeUser, UserID: &otherUserID}, // other user pays
			ToParty:       models.Party{Type: models.PartyTypeUser, UserID: &userID},     // current user receives
			Amount:        decimal.NewFromInt(200),
			Direction:     models.DirectionReceivable,
			CreatedAt:     time.Now(),
		})

		balance, err := svc.GetBalance(ctx, tenantID, userID)
		require.NoError(t, err)
		assert.Equal(t, decimal.NewFromInt(200), balance)
	})
}

func TestMapLegToAccount(t *testing.T) {
	svc, _, _, _ := newTestTransactionService()

	tests := []struct {
		name     string
		leg      *models.Leg
		wantType models.AccountType
		wantDir  string
	}{
		{
			name: "expense maps to expense account with debit",
			leg: &models.Leg{
				Direction: models.DirectionExpense,
			},
			wantType: models.AccountTypeExpense,
			wantDir:  "DEBIT",
		},
		{
			name: "income maps to income account with credit",
			leg: &models.Leg{
				Direction: models.DirectionIncome,
			},
			wantType: models.AccountTypeIncome,
			wantDir:  "CREDIT",
		},
		{
			name: "receivable maps to asset account with debit",
			leg: &models.Leg{
				Direction: models.DirectionReceivable,
			},
			wantType: models.AccountTypeAsset,
			wantDir:  "DEBIT",
		},
		{
			name: "payable maps to liability account with credit",
			leg: &models.Leg{
				Direction: models.DirectionPayable,
			},
			wantType: models.AccountTypeLiability,
			wantDir:  "CREDIT",
		},
		{
			name: "waive maps to expense account with debit",
			leg: &models.Leg{
				Direction: models.DirectionWaive,
			},
			wantType: models.AccountTypeExpense,
			wantDir:  "DEBIT",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			accountType, direction := svc.mapLegToAccount(tt.leg)
			assert.Equal(t, tt.wantType, accountType)
			assert.Equal(t, tt.wantDir, direction)
		})
	}
}

func TestBuildJournalEntry(t *testing.T) {
	svc, _, _, _ := newTestTransactionService()
	tenantID := uuid.New()
	userID := uuid.New()

	t.Run("build journal entry for expense", func(t *testing.T) {
		tx := &models.Transaction{
			ID:          uuid.New(),
			TenantID:    tenantID,
			UserID:      userID,
			Type:        models.TransactionTypeExpense,
			Description: "Test Expense",
			CreatedAt:   time.Now(),
			Legs: []*models.Leg{
				{
					ID:            uuid.New(),
					TransactionID: uuid.New(),
					Amount:        decimal.NewFromInt(100),
					Direction:     models.DirectionExpense,
					CreatedAt:     time.Now(),
				},
			},
		}

		entry, err := svc.buildJournalEntry(tx, "HKD")
		require.NoError(t, err)
		assert.NotNil(t, entry)
		assert.Equal(t, "Test Expense", entry.Description)
		assert.Len(t, entry.Lines, 1)
		assert.Equal(t, decimal.NewFromInt(100), entry.Lines[0].Amount)
		assert.Equal(t, "HKD", entry.Lines[0].Currency)
	})
}
