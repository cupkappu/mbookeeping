package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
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
	ErrJournalUnavailable  = errors.New("journal integration unavailable")
)

const (
	metadataSourceAccountIDKey      = "source_account_id"
	metadataDestinationAccountIDKey = "destination_account_id"
	metadataFromAccountIDKey        = "from_account_id"
	metadataToAccountIDKey          = "to_account_id"
	metadataSourceAmountKey         = "source_amount"
	metadataSourceCurrencyKey       = "source_currency"
	metadataDestinationAmountKey    = "destination_amount"
	metadataDestinationCurrencyKey  = "destination_currency"
)

// JournalClient defines the interface for calling journal service
type JournalClient interface {
	PostTransactionEffect(ctx context.Context, tenantID string, effect *models.TransactionEffectInput) (*models.TransactionEffectResult, error)
}

// RateClient defines the interface for calling rate service
type RateClient interface {
	GetRate(ctx context.Context, fromCurrency, toCurrency string) (decimal.Decimal, error)
	Convert(ctx context.Context, amount decimal.Decimal, fromCurrency, toCurrency string) (decimal.Decimal, error)
}

// TransactionService handles transaction business logic
type TransactionService struct {
	txRepo     repository.TransactionRepositoryInterface
	journalSvc JournalClient
	rateSvc    RateClient
	logger     *zap.Logger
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
	Type                 models.TransactionType
	Description          string
	Currency             string
	Legs                 []CreateLegInput
	CategoryID           *uuid.UUID
	Metadata             *string
	OccurredAt           *time.Time
	SourceAccountID      *string
	DestinationAccountID *string
}

// CreateLegInput represents input for creating a leg
type CreateLegInput struct {
	FromPartyType   models.PartyType
	FromPartyUserID *uuid.UUID
	FromPartyName   string
	ToPartyType     models.PartyType
	ToPartyUserID   *uuid.UUID
	ToPartyName     string
	Amount          decimal.Decimal
	Direction       models.Direction
}

// Create creates a new transaction
func (s *TransactionService) Create(ctx context.Context, tenantID, userID uuid.UUID, input CreateTransactionInput) (*models.Transaction, error) {
	if input.SourceAccountID == nil {
		if sourceFromMetadata := extractFirstMetadataValue(input.Metadata, metadataSourceAccountIDKey, metadataFromAccountIDKey); sourceFromMetadata != "" {
			input.SourceAccountID = &sourceFromMetadata
		}
	}
	if input.DestinationAccountID == nil {
		if destinationFromMetadata := extractFirstMetadataValue(input.Metadata, metadataDestinationAccountIDKey, metadataToAccountIDKey); destinationFromMetadata != "" {
			input.DestinationAccountID = &destinationFromMetadata
		}
	}
	input.SourceAccountID = normalizeOptionalStringPtr(input.SourceAccountID)
	input.DestinationAccountID = normalizeOptionalStringPtr(input.DestinationAccountID)

	// Validate input
	if err := s.validateCreateInput(input); err != nil {
		return nil, err
	}

	metadata := input.Metadata
	metadataUpdates := map[string]string{}
	if input.SourceAccountID != nil {
		metadataUpdates[metadataSourceAccountIDKey] = *input.SourceAccountID
		metadataUpdates[metadataFromAccountIDKey] = *input.SourceAccountID
	}
	if input.DestinationAccountID != nil {
		metadataUpdates[metadataDestinationAccountIDKey] = *input.DestinationAccountID
		metadataUpdates[metadataToAccountIDKey] = *input.DestinationAccountID
	}
	if len(metadataUpdates) > 0 {
		mergedMetadata, err := mergeMetadata(metadata, metadataUpdates)
		if err != nil {
			return nil, err
		}
		metadata = mergedMetadata
	}

	now := time.Now().UTC()
	if input.OccurredAt != nil && !input.OccurredAt.IsZero() {
		now = input.OccurredAt.UTC()
	}
	tx := &models.Transaction{
		ID:                   uuid.New(),
		TenantID:             tenantID,
		UserID:               userID,
		Type:                 input.Type,
		Description:          input.Description,
		Status:               models.TransactionStatusPending,
		CategoryID:           input.CategoryID,
		SourceAccountID:      input.SourceAccountID,
		DestinationAccountID: input.DestinationAccountID,
		Metadata:             metadata,
		OccurredAt:           now,
		CreatedAt:            now,
		UpdatedAt:            now,
		Legs:                 make([]*models.Leg, len(input.Legs)),
	}

	for i, legInput := range input.Legs {
		tx.Legs[i] = &models.Leg{
			ID:            uuid.New(),
			TransactionID: tx.ID,
			FromParty: models.Party{
				Type:   legInput.FromPartyType,
				UserID: legInput.FromPartyUserID,
				Name:   legInput.FromPartyName,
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

	if input.Type == models.TransactionTypeTransfer {
		return s.Complete(ctx, tenantID, tx.ID)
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

	switch input.Type {
	case models.TransactionTypeExpense:
		if input.SourceAccountID == nil {
			return fmt.Errorf("%w: source_account_id is required for expense", ErrInvalidTransaction)
		}
	case models.TransactionTypeIncome:
		if input.DestinationAccountID == nil {
			return fmt.Errorf("%w: destination_account_id is required for income", ErrInvalidTransaction)
		}
	case models.TransactionTypeTransfer:
		if input.SourceAccountID == nil {
			return fmt.Errorf("%w: source_account_id is required for transfer", ErrInvalidTransaction)
		}
		if input.DestinationAccountID == nil {
			return fmt.Errorf("%w: destination_account_id is required for transfer", ErrInvalidTransaction)
		}
		if *input.SourceAccountID == *input.DestinationAccountID {
			return fmt.Errorf("%w: source_account_id and destination_account_id must differ for transfer", ErrInvalidTransaction)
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
		if tx.Type == models.TransactionTypeTransfer && tx.Status == models.TransactionStatusCompleted {
			return tx, nil
		}
		return nil, fmt.Errorf("%w: transaction is not pending", ErrInvalidTransaction)
	}

	if requiresJournalSync(tx.Type) {
		if s.journalSvc == nil {
			return nil, ErrJournalUnavailable
		}

		effect := buildTransactionEffect(tx)
		result, err := s.journalSvc.PostTransactionEffect(ctx, tenantID.String(), effect)
		if err != nil {
			return nil, err
		}
		if result != nil && result.EntryID != "" {
			metadata, err := mergeMetadata(tx.Metadata, map[string]string{"journal_entry_id": result.EntryID})
			if err != nil {
				return nil, err
			}
			tx.Metadata = metadata
			entryID := result.EntryID
			tx.JournalEntryID = &entryID
		}
	}

	completedAt := time.Now().UTC()
	if err := s.txRepo.UpdateCompletion(ctx, id, completedAt, tx.JournalEntryID, tx.Metadata); err != nil {
		return nil, err
	}

	tx.Status = models.TransactionStatusCompleted
	tx.CompletedAt = &completedAt
	tx.UpdatedAt = completedAt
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
	tx.UpdatedAt = time.Now().UTC()
	return tx, nil
}

// GetBalance gets the balance for a user
func (s *TransactionService) GetBalance(ctx context.Context, tenantID, userID uuid.UUID) (decimal.Decimal, error) {
	return s.txRepo.GetBalanceByUser(ctx, tenantID, userID)
}

func requiresJournalSync(txType models.TransactionType) bool {
	switch txType {
	case models.TransactionTypeExpense,
		models.TransactionTypeIncome,
		models.TransactionTypeTransfer,
		models.TransactionTypeAASplit,
		models.TransactionTypeRepayment:
		return true
	default:
		return false
	}
}

func mergeMetadata(existing *string, updates map[string]string) (*string, error) {
	payload := map[string]string{}
	if existing != nil && *existing != "" {
		if err := json.Unmarshal([]byte(*existing), &payload); err != nil {
			payload["raw_metadata"] = *existing
		}
	}

	for key, value := range updates {
		if value == "" {
			delete(payload, key)
			continue
		}
		payload[key] = value
	}

	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to encode transaction metadata: %w", err)
	}

	value := string(raw)
	return &value, nil
}

func buildTransactionEffect(tx *models.Transaction) *models.TransactionEffectInput {
	legs := make([]models.TransactionEffectLegInput, len(tx.Legs))
	for i, leg := range tx.Legs {
		legs[i] = models.TransactionEffectLegInput{
			FromPartyType: string(leg.FromParty.Type),
			ToPartyType:   string(leg.ToParty.Type),
			Direction:     string(leg.Direction),
			Amount:        leg.Amount,
		}
	}

	effectCurrency := transactionCurrency(tx)
	if override := settlementCurrencyOverride(tx); override != "" {
		effectCurrency = override
	}

	if amountOverride := settlementAmountOverride(tx); amountOverride != nil && len(legs) > 0 {
		legs[0].Amount = *amountOverride
	}

	destinationAmount, destinationCurrency := transferDestinationOverride(tx)

	return &models.TransactionEffectInput{
		TransactionID:        tx.ID.String(),
		TransactionType:      string(tx.Type),
		Description:          tx.Description,
		Currency:             effectCurrency,
		OccurredAt:           transactionOccurredAt(tx),
		SourceAccountID:      transactionAccountValue(tx.SourceAccountID, tx.Metadata, metadataSourceAccountIDKey, metadataFromAccountIDKey),
		DestinationAccountID: transactionAccountValue(tx.DestinationAccountID, tx.Metadata, metadataDestinationAccountIDKey, metadataToAccountIDKey),
		DestinationAmount:    destinationAmount,
		DestinationCurrency:  destinationCurrency,
		Legs:                 legs,
	}
}

func transactionCurrency(tx *models.Transaction) string {
	if len(tx.Legs) == 0 {
		return ""
	}
	return tx.Legs[0].Currency
}

func settlementAmountOverride(tx *models.Transaction) *decimal.Decimal {
	switch tx.Type {
	case models.TransactionTypeExpense:
		return extractMetadataDecimal(tx.Metadata, metadataSourceAmountKey)
	case models.TransactionTypeIncome:
		return extractMetadataDecimal(tx.Metadata, metadataDestinationAmountKey)
	default:
		return nil
	}
}

func settlementCurrencyOverride(tx *models.Transaction) string {
	switch tx.Type {
	case models.TransactionTypeExpense:
		return extractMetadataValue(tx.Metadata, metadataSourceCurrencyKey)
	case models.TransactionTypeIncome:
		return extractMetadataValue(tx.Metadata, metadataDestinationCurrencyKey)
	default:
		return ""
	}
}

func transferDestinationOverride(tx *models.Transaction) (*decimal.Decimal, string) {
	if tx.Type != models.TransactionTypeTransfer {
		return nil, ""
	}

	amount := extractMetadataDecimal(tx.Metadata, metadataDestinationAmountKey)
	currency := extractMetadataValue(tx.Metadata, metadataDestinationCurrencyKey)
	if amount == nil && currency == "" {
		return nil, ""
	}
	return amount, currency
}

func transactionOccurredAt(tx *models.Transaction) time.Time {
	if tx.OccurredAt.IsZero() {
		return tx.CreatedAt
	}
	return tx.OccurredAt
}

// CreateExpenseInput represents input for creating an expense transaction
type CreateExpenseInput struct {
	Description     string
	Amount          decimal.Decimal
	Currency        string
	FromUserID      uuid.UUID
	ToExternal      string // External entity name
	SourceAccountID string
}

// CreateExpense creates an expense transaction
func (s *TransactionService) CreateExpense(ctx context.Context, tenantID, userID uuid.UUID, input CreateExpenseInput) (*models.Transaction, error) {
	legs := []CreateLegInput{
		{
			FromPartyType:   models.PartyTypeUser,
			FromPartyUserID: &userID,
			ToPartyType:     models.PartyTypeExternal,
			ToPartyName:     input.ToExternal,
			Amount:          input.Amount,
			Direction:       models.DirectionExpense,
		},
	}

	return s.Create(ctx, tenantID, userID, CreateTransactionInput{
		Type:            models.TransactionTypeExpense,
		Description:     input.Description,
		Currency:        input.Currency,
		Legs:            legs,
		SourceAccountID: normalizeOptionalStringPtr(stringPtr(input.SourceAccountID)),
	})
}

// CreateIncomeInput represents input for creating an income transaction
type CreateIncomeInput struct {
	Description          string
	Amount               decimal.Decimal
	Currency             string
	ToUserID             uuid.UUID
	FromExternal         string // External entity name
	DestinationAccountID string
}

// CreateIncome creates an income transaction
func (s *TransactionService) CreateIncome(ctx context.Context, tenantID, userID uuid.UUID, input CreateIncomeInput) (*models.Transaction, error) {
	legs := []CreateLegInput{
		{
			FromPartyType: models.PartyTypeExternal,
			FromPartyName: input.FromExternal,
			ToPartyType:   models.PartyTypeUser,
			ToPartyUserID: &userID,
			Amount:        input.Amount,
			Direction:     models.DirectionIncome,
		},
	}

	return s.Create(ctx, tenantID, userID, CreateTransactionInput{
		Type:                 models.TransactionTypeIncome,
		Description:          input.Description,
		Currency:             input.Currency,
		Legs:                 legs,
		DestinationAccountID: normalizeOptionalStringPtr(stringPtr(input.DestinationAccountID)),
	})
}

// CreateTransferInput represents input for creating a transfer transaction
type CreateTransferInput struct {
	Description          string
	Amount               decimal.Decimal
	Currency             string
	FromUserID           uuid.UUID
	ToUserID             uuid.UUID
	SourceAccountID      string
	DestinationAccountID string
}

// CreateTransfer creates a transfer transaction between users
func (s *TransactionService) CreateTransfer(ctx context.Context, tenantID, userID uuid.UUID, input CreateTransferInput) (*models.Transaction, error) {
	legs := []CreateLegInput{
		{
			FromPartyType:   models.PartyTypeUser,
			FromPartyUserID: &input.FromUserID,
			ToPartyType:     models.PartyTypeUser,
			ToPartyUserID:   &input.ToUserID,
			Amount:          input.Amount,
			Direction:       models.DirectionExpense,
		},
	}

	return s.Create(ctx, tenantID, userID, CreateTransactionInput{
		Type:                 models.TransactionTypeTransfer,
		Description:          input.Description,
		Currency:             input.Currency,
		Legs:                 legs,
		SourceAccountID:      normalizeOptionalStringPtr(stringPtr(input.SourceAccountID)),
		DestinationAccountID: normalizeOptionalStringPtr(stringPtr(input.DestinationAccountID)),
	})
}

// CreateAASplitInput represents input for creating an AA split transaction
type CreateAASplitInput struct {
	Description string
	TotalAmount decimal.Decimal
	Currency    string
	PayerUserID uuid.UUID
	SplitUsers  []uuid.UUID     // Users to split with (excluding payer)
	SplitAmount decimal.Decimal // Amount each user owes
}

// CreateAASplit creates an AA split transaction
func (s *TransactionService) CreateAASplit(ctx context.Context, tenantID, userID uuid.UUID, input CreateAASplitInput) (*models.Transaction, error) {
	legs := make([]CreateLegInput, 0, len(input.SplitUsers)+1)

	// Payer pays the total amount to external
	legs = append(legs, CreateLegInput{
		FromPartyType:   models.PartyTypeUser,
		FromPartyUserID: &input.PayerUserID,
		ToPartyType:     models.PartyTypeExternal,
		ToPartyName:     "External",
		Amount:          input.TotalAmount,
		Direction:       models.DirectionExpense,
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
	Description string
	Amount      decimal.Decimal
	Currency    string
	FromUserID  uuid.UUID
	ToUserID    uuid.UUID
	WaiveAmount decimal.Decimal // Amount to waive (optional, for partial repayment)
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

func extractMetadataValue(metadata *string, key string) string {
	if metadata == nil || strings.TrimSpace(*metadata) == "" {
		return ""
	}

	payload := map[string]string{}
	if err := json.Unmarshal([]byte(*metadata), &payload); err != nil {
		return ""
	}

	return strings.TrimSpace(payload[key])
}

func extractMetadataDecimal(metadata *string, key string) *decimal.Decimal {
	raw := extractMetadataValue(metadata, key)
	if raw == "" {
		return nil
	}

	value, err := decimal.NewFromString(raw)
	if err != nil {
		return nil
	}

	return &value
}

func extractFirstMetadataValue(metadata *string, keys ...string) string {
	for _, key := range keys {
		if value := extractMetadataValue(metadata, key); value != "" {
			return value
		}
	}
	return ""
}

func transactionAccountValue(primary *string, metadata *string, keys ...string) string {
	if primary != nil && strings.TrimSpace(*primary) != "" {
		return strings.TrimSpace(*primary)
	}
	return extractFirstMetadataValue(metadata, keys...)
}

func normalizeOptionalStringPtr(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func stringPtr(value string) *string {
	return &value
}
