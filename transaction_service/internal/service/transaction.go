package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/mbookeeping/transaction_service/internal/models"
	"github.com/mbookeeping/transaction_service/internal/repository"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

var (
	ErrTransactionNotFound = errors.New("transaction not found")
	ErrInvalidTransaction  = errors.New("invalid transaction")
	ErrInsufficientBalance = errors.New("insufficient balance")
)

// JournalClient defines the interface for calling journal service
type JournalClient interface {
	CreateJournalEntry(ctx context.Context, tenantID string, entry *models.JournalEntryInput) error
}

// RateClient defines the interface for calling rate service
type RateClient interface {
	GetRate(ctx context.Context, fromCurrency, toCurrency string) (decimal.Decimal, error)
	Convert(ctx context.Context, amount decimal.Decimal, fromCurrency, toCurrency string) (decimal.Decimal, error)
}

// TransactionService handles transaction business logic
type TransactionService struct {
	txRepo      repository.TransactionRepositoryInterface
	journalSvc  JournalClient
	rateSvc     RateClient
	logger      *zap.Logger
}

// NewTransactionService creates a new transaction service
func NewTransactionService(
	txRepo repository.TransactionRepositoryInterface,
	journalSvc JournalClient,
	rateSvc RateClient,
	logger *zap.Logger,
) *TransactionService {
	return &TransactionService{
		txRepo:     txRepo,
		journalSvc: journalSvc,
		rateSvc:    rateSvc,
		logger:     logger,
	}
}

// CreateTransactionInput represents input for creating a transaction
type CreateTransactionInput struct {
	Type        models.TransactionType
	Description string
	Currency    string
	Legs        []CreateLegInput
	Metadata    *string
}

// CreateLegInput represents input for creating a leg
type CreateLegInput struct {
	FromPartyType  models.PartyType
	FromPartyUserID *uuid.UUID
	FromPartyName   string
	ToPartyType    models.PartyType
	ToPartyUserID   *uuid.UUID
	ToPartyName     string
	Amount         decimal.Decimal
	Direction      models.Direction
}

// Create creates a new transaction
func (s *TransactionService) Create(ctx context.Context, tenantID, userID uuid.UUID, input CreateTransactionInput) (*models.Transaction, error) {
	// Validate input
	if err := s.validateCreateInput(input); err != nil {
		return nil, err
	}

	// Calculate total amount
	totalAmount := decimal.Zero
	for _, leg := range input.Legs {
		totalAmount = totalAmount.Add(leg.Amount)
	}

	now := time.Now()
	tx := &models.Transaction{
		ID:          uuid.New(),
		TenantID:    tenantID,
		UserID:      userID,
		Type:        input.Type,
		Description: input.Description,
		Status:      models.TransactionStatusPending,
		Metadata:    input.Metadata,
		CreatedAt:   now,
		UpdatedAt:   now,
		Legs:        make([]*models.Leg, len(input.Legs)),
	}

	for i, legInput := range input.Legs {
		tx.Legs[i] = &models.Leg{
			ID:            uuid.New(),
			TransactionID: tx.ID,
			FromParty: models.Party{
				Type:    legInput.FromPartyType,
				UserID:  legInput.FromPartyUserID,
				Name:    legInput.FromPartyName,
			},
			ToParty: models.Party{
				Type:   legInput.ToPartyType,
				UserID: legInput.ToPartyUserID,
				Name:   legInput.ToPartyName,
			},
			Amount:    legInput.Amount,
			Currency:  input.Currency,
			Direction: legInput.Direction,
			Status:    models.TransactionStatusPending,
			CreatedAt: now,
		}
	}

	// Create in database
	if err := s.txRepo.Create(ctx, tx); err != nil {
		s.logger.Error("failed to create transaction", zap.Error(err))
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	// For EXPENSE, INCOME, and AA_SPLIT, create journal entry
	if input.Type == models.TransactionTypeExpense || input.Type == models.TransactionTypeIncome || input.Type == models.TransactionTypeAASplit {
		journalEntry, err := s.buildJournalEntry(tx, input.Currency)
		if err != nil {
			s.logger.Error("failed to build journal entry", zap.Error(err))
			// Don't fail the transaction, just log
		} else if s.journalSvc != nil {
			if err := s.journalSvc.CreateJournalEntry(ctx, tenantID.String(), journalEntry); err != nil {
				s.logger.Error("failed to create journal entry", zap.Error(err))
				// Don't fail the transaction, just log
			}
		}
	}

	return tx, nil
}

// validateCreateInput validates the create transaction input
func (s *TransactionService) validateCreateInput(input CreateTransactionInput) error {
	if input.Type == "" {
		return fmt.Errorf("%w: transaction type is required", ErrInvalidTransaction)
	}

	// EXPENSE, INCOME, TRANSFER, and REPAYMENT can have 1 leg, AA_SPLIT needs at least 2
	if input.Type == models.TransactionTypeExpense || input.Type == models.TransactionTypeIncome ||
		input.Type == models.TransactionTypeTransfer || input.Type == models.TransactionTypeRepayment {
		if len(input.Legs) < 1 {
			return fmt.Errorf("%w: at least 1 leg required for expense/income/transfer/repayment", ErrInvalidTransaction)
		}
	} else {
		if len(input.Legs) < 2 {
			return fmt.Errorf("%w: at least 2 legs required", ErrInvalidTransaction)
		}
	}

	for i, leg := range input.Legs {
		if leg.Amount.LessThanOrEqual(decimal.Zero) {
			return fmt.Errorf("%w: leg %d amount must be positive", ErrInvalidTransaction, i)
		}
	}

	return nil
}

// GetByID retrieves a transaction by ID
func (s *TransactionService) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*models.Transaction, error) {
	tx, err := s.txRepo.GetByID(ctx, tenantID, id)
	if err != nil {
		s.logger.Error("failed to get transaction", zap.Error(err))
		return nil, fmt.Errorf("failed to get transaction: %w", err)
	}
	if tx == nil {
		return nil, ErrTransactionNotFound
	}
	return tx, nil
}

// List lists transactions for a tenant
func (s *TransactionService) List(ctx context.Context, tenantID uuid.UUID, from, to *time.Time) ([]*models.Transaction, error) {
	transactions, err := s.txRepo.List(ctx, tenantID, from, to)
	if err != nil {
		s.logger.Error("failed to list transactions", zap.Error(err))
		return nil, fmt.Errorf("failed to list transactions: %w", err)
	}
	return transactions, nil
}

// Complete marks a transaction as completed
func (s *TransactionService) Complete(ctx context.Context, tenantID, id uuid.UUID) (*models.Transaction, error) {
	tx, err := s.GetByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}

	if tx.Status != models.TransactionStatusPending {
		return nil, fmt.Errorf("%w: transaction is not pending", ErrInvalidTransaction)
	}

	// Update status
	if err := s.txRepo.UpdateStatus(ctx, id, models.TransactionStatusCompleted); err != nil {
		return nil, err
	}

	tx.Status = models.TransactionStatusCompleted
	return tx, nil
}

// Cancel cancels a transaction
func (s *TransactionService) Cancel(ctx context.Context, tenantID, id uuid.UUID) (*models.Transaction, error) {
	tx, err := s.GetByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}

	if tx.Status != models.TransactionStatusPending {
		return nil, fmt.Errorf("%w: only pending transactions can be cancelled", ErrInvalidTransaction)
	}

	// Update status
	if err := s.txRepo.UpdateStatus(ctx, id, models.TransactionStatusCancelled); err != nil {
		return nil, err
	}

	tx.Status = models.TransactionStatusCancelled
	return tx, nil
}

// GetBalance gets the balance for a user
func (s *TransactionService) GetBalance(ctx context.Context, tenantID, userID uuid.UUID) (decimal.Decimal, error) {
	return s.txRepo.GetBalanceByUser(ctx, tenantID, userID)
}

// buildJournalEntry converts a transaction to a journal entry
func (s *TransactionService) buildJournalEntry(tx *models.Transaction, currency string) (*models.JournalEntryInput, error) {
	lines := make([]models.JournalLineInput, 0, len(tx.Legs))

	for _, leg := range tx.Legs {
		// Determine account type and direction
		accountType, direction := s.mapLegToAccount(leg)

		lines = append(lines, models.JournalLineInput{
			AccountID: string(accountType), // This should be replaced with actual account ID
			Direction: direction,
			Amount:    leg.Amount,
			Currency:  currency,
		})
	}

	return &models.JournalEntryInput{
		Date:        tx.CreatedAt,
		Description: tx.Description,
		Lines:       lines,
	}, nil
}

// mapLegToAccount maps a leg to journal account and direction
func (s *TransactionService) mapLegToAccount(leg *models.Leg) (models.AccountType, string) {
	switch leg.Direction {
	case models.DirectionExpense:
		return models.AccountTypeExpense, "DEBIT"
	case models.DirectionIncome:
		return models.AccountTypeIncome, "CREDIT"
	case models.DirectionReceivable:
		return models.AccountTypeAsset, "DEBIT"
	case models.DirectionPayable:
		return models.AccountTypeLiability, "CREDIT"
	case models.DirectionWaive:
		return models.AccountTypeExpense, "DEBIT"
	default:
		return models.AccountTypeAsset, "DEBIT"
	}
}

// CreateExpenseInput represents input for creating an expense transaction
type CreateExpenseInput struct {
	Description  string
	Amount       decimal.Decimal
	Currency     string
	FromUserID   uuid.UUID
	ToExternal   string // External entity name
}

// CreateExpense creates an expense transaction
func (s *TransactionService) CreateExpense(ctx context.Context, tenantID, userID uuid.UUID, input CreateExpenseInput) (*models.Transaction, error) {
	legs := []CreateLegInput{
		{
			FromPartyType:  models.PartyTypeUser,
			FromPartyUserID: &userID,
			ToPartyType:    models.PartyTypeExternal,
			ToPartyName:    input.ToExternal,
			Amount:         input.Amount,
			Direction:      models.DirectionExpense,
		},
	}

	return s.Create(ctx, tenantID, userID, CreateTransactionInput{
		Type:        models.TransactionTypeExpense,
		Description: input.Description,
		Currency:    input.Currency,
		Legs:        legs,
	})
}

// CreateIncomeInput represents input for creating an income transaction
type CreateIncomeInput struct {
	Description string
	Amount      decimal.Decimal
	Currency    string
	ToUserID    uuid.UUID
	FromExternal string // External entity name
}

// CreateIncome creates an income transaction
func (s *TransactionService) CreateIncome(ctx context.Context, tenantID, userID uuid.UUID, input CreateIncomeInput) (*models.Transaction, error) {
	legs := []CreateLegInput{
		{
			FromPartyType:   models.PartyTypeExternal,
			FromPartyName:   input.FromExternal,
			ToPartyType:     models.PartyTypeUser,
			ToPartyUserID:   &userID,
			Amount:          input.Amount,
			Direction:       models.DirectionIncome,
		},
	}

	return s.Create(ctx, tenantID, userID, CreateTransactionInput{
		Type:        models.TransactionTypeIncome,
		Description: input.Description,
		Currency:    input.Currency,
		Legs:        legs,
	})
}

// CreateTransferInput represents input for creating a transfer transaction
type CreateTransferInput struct {
	Description string
	Amount      decimal.Decimal
	Currency    string
	FromUserID  uuid.UUID
	ToUserID    uuid.UUID
}

// CreateTransfer creates a transfer transaction between users
func (s *TransactionService) CreateTransfer(ctx context.Context, tenantID, userID uuid.UUID, input CreateTransferInput) (*models.Transaction, error) {
	legs := []CreateLegInput{
		{
			FromPartyType:  models.PartyTypeUser,
			FromPartyUserID: &input.FromUserID,
			ToPartyType:    models.PartyTypeUser,
			ToPartyUserID:   &input.ToUserID,
			Amount:         input.Amount,
			Direction:      models.DirectionExpense,
		},
	}

	return s.Create(ctx, tenantID, userID, CreateTransactionInput{
		Type:        models.TransactionTypeTransfer,
		Description: input.Description,
		Currency:    input.Currency,
		Legs:        legs,
	})
}

// CreateAASplitInput represents input for creating an AA split transaction
type CreateAASplitInput struct {
	Description string
	TotalAmount decimal.Decimal
	Currency    string
	PayerUserID uuid.UUID
	SplitUsers  []uuid.UUID // Users to split with (excluding payer)
	SplitAmount decimal.Decimal // Amount each user owes
}

// CreateAASplit creates an AA split transaction
func (s *TransactionService) CreateAASplit(ctx context.Context, tenantID, userID uuid.UUID, input CreateAASplitInput) (*models.Transaction, error) {
	legs := make([]CreateLegInput, 0, len(input.SplitUsers)+1)

	// Payer pays the total amount to external
	legs = append(legs, CreateLegInput{
		FromPartyType:  models.PartyTypeUser,
		FromPartyUserID: &input.PayerUserID,
		ToPartyType:    models.PartyTypeExternal,
		ToPartyName:    "External",
		Amount:         input.TotalAmount,
		Direction:      models.DirectionExpense,
	})

	// Each split user owes the payer
	for _, splitUserID := range input.SplitUsers {
		legs = append(legs, CreateLegInput{
			FromPartyType:   models.PartyTypeUser,
			FromPartyUserID: &splitUserID,
			ToPartyType:     models.PartyTypeUser,
			ToPartyUserID:   &input.PayerUserID,
			Amount:          input.SplitAmount,
			Direction:       models.DirectionReceivable,
		})
	}

	return s.Create(ctx, tenantID, userID, CreateTransactionInput{
		Type:        models.TransactionTypeAASplit,
		Description: input.Description,
		Currency:    input.Currency,
		Legs:        legs,
	})
}

// CreateRepaymentInput represents input for creating a repayment transaction
type CreateRepaymentInput struct {
	Description   string
	Amount        decimal.Decimal
	Currency      string
	FromUserID    uuid.UUID
	ToUserID      uuid.UUID
	WaiveAmount   decimal.Decimal // Amount to waive (optional, for partial repayment)
}

// CreateRepayment creates a repayment transaction
func (s *TransactionService) CreateRepayment(ctx context.Context, tenantID, userID uuid.UUID, input CreateRepaymentInput) (*models.Transaction, error) {
	legs := make([]CreateLegInput, 0, 2)

	// Repayment leg
	legs = append(legs, CreateLegInput{
		FromPartyType:   models.PartyTypeUser,
		FromPartyUserID: &input.FromUserID,
		ToPartyType:     models.PartyTypeUser,
		ToPartyUserID:   &input.ToUserID,
		Amount:          input.Amount,
		Direction:       models.DirectionIncome,
	})

	// Waiver leg if partial repayment
	if input.WaiveAmount.GreaterThan(decimal.Zero) {
		legs = append(legs, CreateLegInput{
			FromPartyType:   models.PartyTypeUser,
			FromPartyUserID: &input.FromUserID,
			ToPartyType:     models.PartyTypeUser,
			ToPartyUserID:   &input.ToUserID,
			Amount:          input.WaiveAmount,
			Direction:       models.DirectionWaive,
		})
	}

	return s.Create(ctx, tenantID, userID, CreateTransactionInput{
		Type:        models.TransactionTypeRepayment,
		Description: input.Description,
		Currency:    input.Currency,
		Legs:        legs,
	})
}
