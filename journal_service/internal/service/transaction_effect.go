package service

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/mbookeeping/journal_service/internal/models"
	"github.com/mbookeeping/journal_service/internal/repository"
	"github.com/shopspring/decimal"
)

const (
	transactionTypeTransfer = "TRANSFER"

	partyTypeUser     = "USER"
	partyTypeExternal = "EXTERNAL"

	directionExpense    = "EXPENSE"
	directionIncome     = "INCOME"
	directionReceivable = "RECEIVABLE"
	directionPayable    = "PAYABLE"
	directionWaive      = "WAIVE"

	accountCodeCash       = "1000"
	accountCodeFXClearing = "1090"
	accountCodeReceivable = "1200"
	accountCodePayable    = "2100"
	accountCodeIncome     = "4000"
	accountCodeExpense    = "5000"
)

type PostTransactionEffectInput struct {
	TransactionID        string
	TransactionType      string
	Date                 time.Time
	Description          string
	Currency             string
	SourceAccountID      string
	DestinationAccountID string
	DestinationAmount    *decimal.Decimal
	DestinationCurrency  string
	Legs                 []TransactionEffectLegInput
}

type TransactionEffectLegInput struct {
	FromPartyType string
	ToPartyType   string
	Direction     string
	Amount        decimal.Decimal
}

type systemAccountSpec struct {
	BaseCode string
	Name     string
	Type     models.AccountType
}

type postingSpec struct {
	BaseCode  string
	AccountID string
	Direction models.LineDirection
	Amount    decimal.Decimal
}

type postingAggregationKey struct {
	BaseCode  string
	AccountID string
	Direction models.LineDirection
}

var systemAccounts = map[string]systemAccountSpec{
	accountCodeCash: {
		BaseCode: accountCodeCash,
		Name:     "Cash Clearing",
		Type:     models.AccountTypeAsset,
	},
	accountCodeFXClearing: {
		BaseCode: accountCodeFXClearing,
		Name:     "FX Transfer Clearing",
		Type:     models.AccountTypeAsset,
	},
	accountCodeReceivable: {
		BaseCode: accountCodeReceivable,
		Name:     "User Receivables Control",
		Type:     models.AccountTypeAsset,
	},
	accountCodePayable: {
		BaseCode: accountCodePayable,
		Name:     "User Payables Control",
		Type:     models.AccountTypeLiability,
	},
	accountCodeIncome: {
		BaseCode: accountCodeIncome,
		Name:     "Operating Income Control",
		Type:     models.AccountTypeIncome,
	},
	accountCodeExpense: {
		BaseCode: accountCodeExpense,
		Name:     "Operating Expense Control",
		Type:     models.AccountTypeExpense,
	},
}

func (s *JournalEntryService) PostTransactionEffect(ctx context.Context, tenantID string, input PostTransactionEffectInput) (*models.JournalEntry, bool, error) {
	if taRepo, ok := s.entryRepo.(repository.TenantAwareRepository); ok {
		taRepo.SetTenantID(tenantID)
	}
	if taRepo, ok := s.accountRepo.(repository.TenantAwareRepository); ok {
		taRepo.SetTenantID(tenantID)
	}

	if err := validateTransactionEffectInput(input); err != nil {
		return nil, false, err
	}

	if isCrossCurrencyTransfer(input) {
		return s.postCrossCurrencyTransfer(ctx, tenantID, input)
	}

	entryID := transactionEntryID(input.TransactionID)
	existing, err := s.entryRepo.GetByID(ctx, entryID)
	if err != nil {
		return nil, false, err
	}
	if existing != nil {
		if existing.Status == models.EntryStatusPosted {
			return existing, false, nil
		}
		if existing.Status == models.EntryStatusDraft {
			posted, err := s.Post(ctx, tenantID, existing.ID)
			return posted, false, err
		}
		return nil, false, fmt.Errorf("%w: entry %s already exists with status %s", ErrUnsupportedTransactionEffect, entryID, existing.Status)
	}

	postings, skipped, err := buildTransactionPostings(input)
	if err != nil || skipped {
		return nil, skipped, err
	}

	lines, err := s.resolvePostingLines(ctx, tenantID, input.Currency, postings)
	if err != nil {
		return nil, false, err
	}

	description := defaultTransactionDescription(input)
	return s.upsertPostedTransactionEntry(ctx, tenantID, entryID, input.Date, description, lines)
}

func validateTransactionEffectInput(input PostTransactionEffectInput) error {
	if strings.TrimSpace(input.TransactionID) == "" {
		return ErrTransactionIDRequired
	}
	if input.Date.IsZero() {
		return ErrEntryDateRequired
	}
	if strings.TrimSpace(input.Currency) == "" {
		return ErrTransactionCurrencyRequired
	}
	if len(input.Legs) == 0 {
		return ErrTransactionLegsRequired
	}

	switch strings.ToUpper(strings.TrimSpace(input.TransactionType)) {
	case "EXPENSE":
		if strings.TrimSpace(input.SourceAccountID) == "" {
			return ErrTransactionSourceAccountRequired
		}
	case "INCOME":
		if strings.TrimSpace(input.DestinationAccountID) == "" {
			return ErrTransactionDestinationAccountRequired
		}
	case transactionTypeTransfer:
		if strings.TrimSpace(input.SourceAccountID) == "" || strings.TrimSpace(input.DestinationAccountID) == "" {
			return ErrTransactionAccountSelectionRequired
		}
		if strings.TrimSpace(input.SourceAccountID) == strings.TrimSpace(input.DestinationAccountID) {
			return ErrTransferAccountConflict
		}
		_, _, _, _, err := resolveTransferAmounts(input)
		if err != nil {
			return err
		}
	}

	return nil
}

func isCrossCurrencyTransfer(input PostTransactionEffectInput) bool {
	if !strings.EqualFold(strings.TrimSpace(input.TransactionType), transactionTypeTransfer) {
		return false
	}

	sourceAmount, sourceCurrency, destinationAmount, destinationCurrency, err := resolveTransferAmounts(input)
	if err != nil {
		return false
	}

	return sourceCurrency != destinationCurrency || !sourceAmount.Equal(destinationAmount)
}

func resolveTransferAmounts(input PostTransactionEffectInput) (decimal.Decimal, string, decimal.Decimal, string, error) {
	if len(input.Legs) == 0 {
		return decimal.Zero, "", decimal.Zero, "", ErrTransactionLegsRequired
	}

	sourceAmount := input.Legs[0].Amount
	if sourceAmount.LessThanOrEqual(decimal.Zero) {
		return decimal.Zero, "", decimal.Zero, "", ErrTransactionAmountRequired
	}

	sourceCurrency := strings.ToUpper(strings.TrimSpace(input.Currency))
	if sourceCurrency == "" {
		return decimal.Zero, "", decimal.Zero, "", ErrTransactionCurrencyRequired
	}

	destinationAmount := sourceAmount
	destinationCurrency := sourceCurrency

	hasDestinationAmount := input.DestinationAmount != nil
	hasDestinationCurrency := strings.TrimSpace(input.DestinationCurrency) != ""
	if hasDestinationAmount != hasDestinationCurrency {
		return decimal.Zero, "", decimal.Zero, "", ErrTransferDestinationOverrideIncomplete
	}

	if hasDestinationAmount {
		destinationAmount = *input.DestinationAmount
		destinationCurrency = strings.ToUpper(strings.TrimSpace(input.DestinationCurrency))
		if destinationAmount.LessThanOrEqual(decimal.Zero) {
			return decimal.Zero, "", decimal.Zero, "", ErrTransactionAmountRequired
		}
	}

	if sourceCurrency == destinationCurrency && !sourceAmount.Equal(destinationAmount) {
		return decimal.Zero, "", decimal.Zero, "", ErrTransferAmountMismatch
	}

	return sourceAmount, sourceCurrency, destinationAmount, destinationCurrency, nil
}

func buildTransactionPostings(input PostTransactionEffectInput) ([]postingSpec, bool, error) {
	normalizedType := strings.ToUpper(strings.TrimSpace(input.TransactionType))
	sourceAccountID := strings.TrimSpace(input.SourceAccountID)
	destinationAccountID := strings.TrimSpace(input.DestinationAccountID)

	if normalizedType == transactionTypeTransfer {
		if sourceAccountID == "" || destinationAccountID == "" {
			return nil, false, ErrTransactionAccountSelectionRequired
		}
		if sourceAccountID == destinationAccountID {
			return nil, false, ErrTransferAccountConflict
		}
		if len(input.Legs) == 0 {
			return nil, false, ErrTransactionLegsRequired
		}

		totals := map[postingAggregationKey]decimal.Decimal{}
		for _, leg := range input.Legs {
			if leg.Amount.LessThanOrEqual(decimal.Zero) {
				return nil, false, ErrTransactionAmountRequired
			}

			addPosting(totals, postingAggregationKey{
				AccountID: destinationAccountID,
				Direction: models.LineDirectionDebit,
			}, leg.Amount)
			addPosting(totals, postingAggregationKey{
				AccountID: sourceAccountID,
				Direction: models.LineDirectionCredit,
			}, leg.Amount)
		}

		return toSortedPostings(totals)
	}

	totals := map[postingAggregationKey]decimal.Decimal{}
	for _, leg := range input.Legs {
		if leg.Amount.LessThanOrEqual(decimal.Zero) {
			return nil, false, ErrTransactionAmountRequired
		}

		switch strings.ToUpper(strings.TrimSpace(leg.Direction)) {
		case directionExpense:
			if strings.EqualFold(strings.TrimSpace(leg.ToPartyType), partyTypeExternal) {
				addPosting(totals, postingAggregationKey{
					BaseCode:  accountCodeExpense,
					Direction: models.LineDirectionDebit,
				}, leg.Amount)
				addPosting(totals, postingAggregationKey{
					BaseCode:  accountCodeCash,
					AccountID: sourceAccountID,
					Direction: models.LineDirectionCredit,
				}, leg.Amount)
				continue
			}
		case directionIncome:
			if strings.EqualFold(strings.TrimSpace(leg.FromPartyType), partyTypeExternal) {
				addPosting(totals, postingAggregationKey{
					BaseCode:  accountCodeCash,
					AccountID: destinationAccountID,
					Direction: models.LineDirectionDebit,
				}, leg.Amount)
				addPosting(totals, postingAggregationKey{
					BaseCode:  accountCodeIncome,
					Direction: models.LineDirectionCredit,
				}, leg.Amount)
				continue
			}
			if strings.EqualFold(strings.TrimSpace(leg.FromPartyType), partyTypeUser) && strings.EqualFold(strings.TrimSpace(leg.ToPartyType), partyTypeUser) {
				addPosting(totals, postingAggregationKey{
					BaseCode:  accountCodeCash,
					Direction: models.LineDirectionDebit,
				}, leg.Amount)
				addPosting(totals, postingAggregationKey{
					BaseCode:  accountCodeReceivable,
					Direction: models.LineDirectionCredit,
				}, leg.Amount)
				continue
			}
		case directionReceivable:
			if strings.EqualFold(strings.TrimSpace(leg.FromPartyType), partyTypeUser) && strings.EqualFold(strings.TrimSpace(leg.ToPartyType), partyTypeUser) {
				addPosting(totals, postingAggregationKey{
					BaseCode:  accountCodeReceivable,
					Direction: models.LineDirectionDebit,
				}, leg.Amount)
				addPosting(totals, postingAggregationKey{
					BaseCode:  accountCodeExpense,
					Direction: models.LineDirectionCredit,
				}, leg.Amount)
				continue
			}
		case directionPayable:
			if strings.EqualFold(strings.TrimSpace(leg.FromPartyType), partyTypeUser) && strings.EqualFold(strings.TrimSpace(leg.ToPartyType), partyTypeUser) {
				addPosting(totals, postingAggregationKey{
					BaseCode:  accountCodeExpense,
					Direction: models.LineDirectionDebit,
				}, leg.Amount)
				addPosting(totals, postingAggregationKey{
					BaseCode:  accountCodePayable,
					Direction: models.LineDirectionCredit,
				}, leg.Amount)
				continue
			}
		case directionWaive:
			if strings.EqualFold(strings.TrimSpace(leg.FromPartyType), partyTypeUser) && strings.EqualFold(strings.TrimSpace(leg.ToPartyType), partyTypeUser) {
				addPosting(totals, postingAggregationKey{
					BaseCode:  accountCodeExpense,
					Direction: models.LineDirectionDebit,
				}, leg.Amount)
				addPosting(totals, postingAggregationKey{
					BaseCode:  accountCodeReceivable,
					Direction: models.LineDirectionCredit,
				}, leg.Amount)
				continue
			}
		}

		return nil, false, fmt.Errorf(
			"%w: type=%s direction=%s from=%s to=%s",
			ErrUnsupportedTransactionEffect,
			strings.ToUpper(strings.TrimSpace(input.TransactionType)),
			strings.ToUpper(strings.TrimSpace(leg.Direction)),
			strings.ToUpper(strings.TrimSpace(leg.FromPartyType)),
			strings.ToUpper(strings.TrimSpace(leg.ToPartyType)),
		)
	}

	return toSortedPostings(totals)
}

func (s *JournalEntryService) resolvePostingLines(ctx context.Context, tenantID, currency string, postings []postingSpec) ([]CreateJournalLineInput, error) {
	lines := make([]CreateJournalLineInput, 0, len(postings))
	normalizedCurrency := strings.ToUpper(strings.TrimSpace(currency))

	for _, posting := range postings {
		var (
			account *models.Account
			err     error
		)
		if posting.AccountID != "" {
			account, err = s.resolveExplicitAccount(ctx, posting.AccountID, normalizedCurrency)
			if err != nil {
				return nil, err
			}
		} else {
			spec, ok := systemAccounts[posting.BaseCode]
			if !ok {
				return nil, fmt.Errorf("unknown system account code: %s", posting.BaseCode)
			}

			account, err = s.ensureSystemAccount(ctx, tenantID, normalizedCurrency, spec)
			if err != nil {
				return nil, err
			}
		}

		lines = append(lines, CreateJournalLineInput{
			AccountID: account.ID,
			Direction: posting.Direction,
			Amount:    posting.Amount,
			Currency:  normalizedCurrency,
		})
	}

	return lines, nil
}

func (s *JournalEntryService) postCrossCurrencyTransfer(ctx context.Context, tenantID string, input PostTransactionEffectInput) (*models.JournalEntry, bool, error) {
	sourceAmount, sourceCurrency, destinationAmount, destinationCurrency, err := resolveTransferAmounts(input)
	if err != nil {
		return nil, false, err
	}

	sourceAccount, err := s.resolveExplicitAccount(ctx, strings.TrimSpace(input.SourceAccountID), sourceCurrency)
	if err != nil {
		return nil, false, err
	}
	destinationAccount, err := s.resolveExplicitAccount(ctx, strings.TrimSpace(input.DestinationAccountID), destinationCurrency)
	if err != nil {
		return nil, false, err
	}

	sourceClearing, err := s.ensureSystemAccount(ctx, tenantID, sourceCurrency, systemAccounts[accountCodeFXClearing])
	if err != nil {
		return nil, false, err
	}
	destinationClearing, err := s.ensureSystemAccount(ctx, tenantID, destinationCurrency, systemAccounts[accountCodeFXClearing])
	if err != nil {
		return nil, false, err
	}

	description := defaultTransactionDescription(input)

	primaryEntry, _, err := s.upsertPostedTransactionEntry(
		ctx,
		tenantID,
		transactionEntryID(input.TransactionID),
		input.Date,
		description+" | FX source leg",
		[]CreateJournalLineInput{
			{
				AccountID: sourceClearing.ID,
				Direction: models.LineDirectionDebit,
				Amount:    sourceAmount,
				Currency:  sourceCurrency,
			},
			{
				AccountID: sourceAccount.ID,
				Direction: models.LineDirectionCredit,
				Amount:    sourceAmount,
				Currency:  sourceCurrency,
			},
		},
	)
	if err != nil {
		return nil, false, err
	}

	if _, _, err := s.upsertPostedTransactionEntry(
		ctx,
		tenantID,
		transactionCounterEntryID(input.TransactionID),
		input.Date,
		description+" | FX destination leg",
		[]CreateJournalLineInput{
			{
				AccountID: destinationAccount.ID,
				Direction: models.LineDirectionDebit,
				Amount:    destinationAmount,
				Currency:  destinationCurrency,
			},
			{
				AccountID: destinationClearing.ID,
				Direction: models.LineDirectionCredit,
				Amount:    destinationAmount,
				Currency:  destinationCurrency,
			},
		},
	); err != nil {
		return nil, false, err
	}

	return primaryEntry, false, nil
}

func (s *JournalEntryService) upsertPostedTransactionEntry(
	ctx context.Context,
	tenantID string,
	entryID string,
	date time.Time,
	description string,
	lines []CreateJournalLineInput,
) (*models.JournalEntry, bool, error) {
	existing, err := s.entryRepo.GetByID(ctx, entryID)
	if err != nil {
		return nil, false, err
	}
	if existing != nil {
		if existing.Status == models.EntryStatusPosted {
			return existing, false, nil
		}
		if existing.Status == models.EntryStatusDraft {
			posted, err := s.Post(ctx, tenantID, existing.ID)
			return posted, false, err
		}
		return nil, false, fmt.Errorf("%w: entry %s already exists with status %s", ErrUnsupportedTransactionEffect, entryID, existing.Status)
	}

	entry, err := s.Create(ctx, tenantID, CreateJournalEntryInput{
		ID:          entryID,
		Date:        date,
		Description: &description,
		Lines:       lines,
	})
	if err != nil {
		return nil, false, err
	}

	posted, err := s.Post(ctx, tenantID, entry.ID)
	if err != nil {
		return nil, false, err
	}

	return posted, false, nil
}

func (s *JournalEntryService) resolveExplicitAccount(ctx context.Context, accountID, currency string) (*models.Account, error) {
	account, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		return nil, err
	}
	if account == nil {
		return nil, fmt.Errorf("%w: account %s not found", ErrAccountNotFound, accountID)
	}
	if strings.ToUpper(strings.TrimSpace(account.Currency)) != currency {
		return nil, fmt.Errorf("%w: account %s currency %s does not match %s", ErrTransactionAccountCurrencyMismatch, account.ID, account.Currency, currency)
	}
	if account.Status != models.AccountStatusActive {
		return nil, fmt.Errorf("%w: account %s is %s", ErrTransactionAccountInactive, account.ID, account.Status)
	}

	return account, nil
}

func (s *JournalEntryService) ensureSystemAccount(ctx context.Context, tenantID, currency string, spec systemAccountSpec) (*models.Account, error) {
	accounts, err := s.accountRepo.List(ctx, repository.AccountFilter{Currency: currency})
	if err != nil {
		return nil, err
	}

	code := systemAccountCode(spec.BaseCode, currency)
	var matches []*models.Account
	for _, acc := range accounts {
		if acc.Code == code {
			matches = append(matches, acc)
		}
	}

	if len(matches) > 0 {
		account := matches[0]
		for _, acc := range matches[1:] {
			if acc.Type != account.Type || acc.Currency != account.Currency {
				return nil, fmt.Errorf("%w: duplicate system account code %s has inconsistent configuration", ErrSystemAccountConflict, code)
			}
			if acc.Status == models.AccountStatusActive {
				account = acc
			}
		}

		if account.Type != spec.Type {
			return nil, fmt.Errorf("%w: code %s expected type %s, got %s", ErrSystemAccountConflict, code, spec.Type, account.Type)
		}
		if account.Currency != currency {
			return nil, fmt.Errorf("%w: code %s expected currency %s, got %s", ErrSystemAccountConflict, code, currency, account.Currency)
		}
		if account.Status != models.AccountStatusActive {
			account.Status = models.AccountStatusActive
			account.UpdatedAt = time.Now().UTC()
			if err := s.accountRepo.Update(ctx, account); err != nil {
				return nil, err
			}
		}
		return account, nil
	}

	account := &models.Account{
		Code:      code,
		Name:      fmt.Sprintf("%s (%s)", spec.Name, currency),
		Type:      spec.Type,
		Currency:  currency,
		Balance:   decimal.Zero,
		Status:    models.AccountStatusActive,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	if err := s.accountRepo.Create(ctx, account); err != nil {
		return nil, err
	}
	return account, nil
}

func addPosting(totals map[postingAggregationKey]decimal.Decimal, key postingAggregationKey, amount decimal.Decimal) {
	totals[key] = totals[key].Add(amount)
}

func toSortedPostings(totals map[postingAggregationKey]decimal.Decimal) ([]postingSpec, bool, error) {
	postings := make([]postingSpec, 0, len(totals))
	for key, amount := range totals {
		if amount.IsZero() {
			continue
		}
		postings = append(postings, postingSpec{
			BaseCode:  key.BaseCode,
			AccountID: key.AccountID,
			Direction: key.Direction,
			Amount:    amount,
		})
	}

	sort.Slice(postings, func(i, j int) bool {
		left := postings[i]
		right := postings[j]
		if left.BaseCode != right.BaseCode {
			return left.BaseCode < right.BaseCode
		}
		if left.AccountID != right.AccountID {
			return left.AccountID < right.AccountID
		}
		return left.Direction < right.Direction
	})

	return postings, false, nil
}

func transactionEntryID(transactionID string) string {
	return "txn-" + strings.TrimSpace(transactionID)
}

func transactionCounterEntryID(transactionID string) string {
	return transactionEntryID(transactionID) + "-fx"
}

func defaultTransactionDescription(input PostTransactionEffectInput) string {
	description := strings.TrimSpace(input.Description)
	if description == "" {
		return fmt.Sprintf("%s %s", strings.ToUpper(strings.TrimSpace(input.TransactionType)), input.TransactionID)
	}
	return description
}

func systemAccountCode(baseCode, currency string) string {
	return fmt.Sprintf("%s-%s", baseCode, strings.ToUpper(strings.TrimSpace(currency)))
}

var (
	ErrTransactionIDRequired                 = &ValidationError{Field: "transaction_id", Message: "transaction id is required"}
	ErrTransactionCurrencyRequired           = &ValidationError{Field: "currency", Message: "transaction currency is required"}
	ErrTransactionLegsRequired               = &ValidationError{Field: "legs", Message: "transaction legs are required"}
	ErrTransactionAmountRequired             = &ValidationError{Field: "amount", Message: "transaction leg amount must be positive"}
	ErrTransactionSourceAccountRequired      = &ValidationError{Field: "source_account_id", Message: "source account is required"}
	ErrTransactionDestinationAccountRequired = &ValidationError{Field: "destination_account_id", Message: "destination account is required"}
	ErrTransactionAccountSelectionRequired   = &ValidationError{Field: "account", Message: "both source_account_id and destination_account_id are required for transfer"}
	ErrTransferAccountConflict               = &ValidationError{Field: "account", Message: "source_account_id and destination_account_id must be different"}
	ErrTransferDestinationOverrideIncomplete = &ValidationError{Field: "destination", Message: "destination_amount and destination_currency must be provided together"}
	ErrTransferAmountMismatch                = &ValidationError{Field: "destination", Message: "same-currency transfers must use identical source and destination amounts"}
	ErrTransactionAccountCurrencyMismatch    = &ValidationError{Field: "account", Message: "transaction account currency mismatch"}
	ErrTransactionAccountInactive            = &ValidationError{Field: "account", Message: "transaction account must be active"}
	ErrUnsupportedTransactionEffect          = &ValidationError{Field: "transaction_type", Message: "transaction effect is not supported"}
	ErrSystemAccountConflict                 = &ValidationError{Field: "account", Message: "system account configuration conflict"}
)
