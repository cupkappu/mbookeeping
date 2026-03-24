package service

import (
	"context"
	"time"

	"github.com/mbookeeping/journal_service/internal/models"
	"github.com/mbookeeping/journal_service/internal/repository"
	"github.com/shopspring/decimal"
)

type JournalEntryService struct {
	entryRepo   repository.JournalEntryRepositoryInterface
	accountRepo repository.AccountRepositoryInterface
}

func NewJournalEntryService(entryRepo repository.JournalEntryRepositoryInterface, accountRepo repository.AccountRepositoryInterface) *JournalEntryService {
	return &JournalEntryService{
		entryRepo:   entryRepo,
		accountRepo: accountRepo,
	}
}

type CreateJournalEntryInput struct {
	ID          string
	Date        time.Time
	Description *string
	Lines       []CreateJournalLineInput
}

type CreateJournalLineInput struct {
	AccountID string
	Direction models.LineDirection
	Amount    decimal.Decimal
	Currency  string
}

type TrialBalanceItem struct {
	AccountID   string
	AccountCode string
	AccountName string
	AccountType models.AccountType
	DrBalance   decimal.Decimal
	CrBalance   decimal.Decimal
	NetBalance  decimal.Decimal
}

func (s *JournalEntryService) Create(ctx context.Context, tenantID string, input CreateJournalEntryInput) (*models.JournalEntry, error) {
	// Set tenant ID on repositories
	if taRepo, ok := s.entryRepo.(repository.TenantAwareRepository); ok {
		taRepo.SetTenantID(tenantID)
	}
	if taRepo, ok := s.accountRepo.(repository.TenantAwareRepository); ok {
		taRepo.SetTenantID(tenantID)
	}

	// 1. 验证输入
	if err := s.validateCreateInput(input); err != nil {
		return nil, err
	}

	// 2. 验证账户存在且属于当前租户
	if err := s.validateAccounts(ctx, input.Lines); err != nil {
		return nil, err
	}

	// 3. 验证货币一致性
	if err := s.validateCurrencyConsistency(input.Lines); err != nil {
		return nil, err
	}

	// 4. 验证借贷平衡
	if err := s.validateBalanced(input.Lines); err != nil {
		return nil, err
	}

	// 5. 创建凭证，计算 totals
	now := time.Now()
	var drTotal, crTotal decimal.Decimal
	lines := make([]*models.JournalLine, 0, len(input.Lines))

	for _, lineInput := range input.Lines {
		line := &models.JournalLine{
			EntryID:   "", // Will be set after entry is created
			AccountID: lineInput.AccountID,
			Direction: lineInput.Direction,
			Amount:    lineInput.Amount,
			Currency:  lineInput.Currency,
			CreatedAt: now,
		}
		if lineInput.Direction == models.LineDirectionDebit {
			drTotal = drTotal.Add(lineInput.Amount)
		} else {
			crTotal = crTotal.Add(lineInput.Amount)
		}
		lines = append(lines, line)
	}

	entry := &models.JournalEntry{
		ID:          input.ID,
		Date:        input.Date,
		Description: stringPtrToStr(input.Description),
		Status:      models.EntryStatusDraft,
		DrTotal:     drTotal,
		CrTotal:     crTotal,
		Lines:       lines,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.entryRepo.CreateEntry(ctx, entry); err != nil {
		return nil, err
	}

	// 6. 创建分录
	for _, line := range lines {
		line.EntryID = entry.ID
		if err := s.entryRepo.CreateLine(ctx, line); err != nil {
			return nil, err
		}
	}

	return entry, nil
}

func (s *JournalEntryService) GetByID(ctx context.Context, tenantID string, id string) (*models.JournalEntry, error) {
	// Set tenant ID on repository
	if taRepo, ok := s.entryRepo.(repository.TenantAwareRepository); ok {
		taRepo.SetTenantID(tenantID)
	}
	return s.entryRepo.GetByID(ctx, id)
}

func (s *JournalEntryService) List(ctx context.Context, tenantID string, filter repository.JournalEntryFilter) ([]*models.JournalEntry, error) {
	// Set tenant ID on repository
	if taRepo, ok := s.entryRepo.(repository.TenantAwareRepository); ok {
		taRepo.SetTenantID(tenantID)
	}
	entries, err := s.entryRepo.List(ctx, filter)
	if err != nil {
		return nil, err
	}

	filtered := make([]*models.JournalEntry, 0, len(entries))
	for _, entry := range entries {
		if entry == nil {
			continue
		}

		lines, err := s.entryRepo.GetLinesByEntryID(ctx, entry.ID)
		if err != nil {
			return nil, err
		}
		entry.Lines = lines

		if filter.AccountID != "" {
			matched := false
			for _, line := range lines {
				if line != nil && line.AccountID == filter.AccountID {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}

		filtered = append(filtered, entry)
	}

	return filtered, nil
}

func (s *JournalEntryService) Post(ctx context.Context, tenantID string, id string) (*models.JournalEntry, error) {
	// Set tenant ID on repositories
	if taRepo, ok := s.entryRepo.(repository.TenantAwareRepository); ok {
		taRepo.SetTenantID(tenantID)
	}
	if taRepo, ok := s.accountRepo.(repository.TenantAwareRepository); ok {
		taRepo.SetTenantID(tenantID)
	}

	// Use FinalizeEntry to get the latest version after any updates
	entry, err := s.entryRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if entry == nil {
		return nil, ErrEntryNotFound
	}

	if entry.Status != models.EntryStatusDraft {
		return nil, ErrEntryAlreadyPosted
	}

	// Update status
	entry.Status = models.EntryStatusPosted
	entry.UpdatedAt = time.Now()

	// Persist entry status to database
	if err := s.entryRepo.Update(ctx, entry); err != nil {
		return nil, err
	}

	// Update account balances
	if err := s.updateAccountBalances(ctx, entry); err != nil {
		return nil, err
	}

	// Re-fetch from database to get the latest version (handles ClickHouse eventual consistency)
	entry, err = s.entryRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return entry, nil
}

func (s *JournalEntryService) updateAccountBalances(ctx context.Context, entry *models.JournalEntry) error {
	lines, err := s.entryRepo.GetLinesByEntryID(ctx, entry.ID)
	if err != nil {
		return err
	}

	for _, line := range lines {
		acc, err := s.accountRepo.GetByID(ctx, line.AccountID)
		if err != nil {
			return err
		}
		if acc == nil {
			return ErrAccountNotFound
		}

		// Update balance based on direction
		if line.Direction == models.LineDirectionDebit {
			acc.Balance = acc.Balance.Add(line.Amount)
		} else {
			acc.Balance = acc.Balance.Sub(line.Amount)
		}
		acc.UpdatedAt = time.Now()

		if err := s.accountRepo.Update(ctx, acc); err != nil {
			return err
		}
	}

	return nil
}

func (s *JournalEntryService) GetTrialBalance(ctx context.Context, tenantID string, date time.Time) ([]*TrialBalanceItem, error) {
	// Set tenant ID on repositories
	if taRepo, ok := s.entryRepo.(repository.TenantAwareRepository); ok {
		taRepo.SetTenantID(tenantID)
	}
	if taRepo, ok := s.accountRepo.(repository.TenantAwareRepository); ok {
		taRepo.SetTenantID(tenantID)
	}

	// Get all accounts for the tenant
	accounts, err := s.accountRepo.List(ctx, repository.AccountFilter{})
	if err != nil {
		return nil, err
	}

	type trialBalanceAccumulator struct {
		account *models.Account
		drTotal decimal.Decimal
		crTotal decimal.Decimal
	}

	entryCache := make(map[string]*models.JournalEntry)
	accumulators := make(map[string]*trialBalanceAccumulator, len(accounts))
	order := make([]string, 0, len(accounts))

	for _, acc := range accounts {
		if acc == nil {
			continue
		}

		// Get all journal lines for this account
		lines, err := s.entryRepo.GetLinesByAccountID(ctx, acc.ID)
		if err != nil {
			return nil, err
		}

		key := accountMergeKey(acc.Code, acc.Currency, acc.Type)
		accumulator, ok := accumulators[key]
		if !ok {
			accumulator = &trialBalanceAccumulator{account: cloneAccount(acc)}
			accumulators[key] = accumulator
			order = append(order, key)
		} else if preferAccountRecord(accumulator.account, acc) {
			accumulator.account = cloneAccount(acc)
		}

		for _, line := range lines {
			// Filter by date if specified
			if !date.IsZero() {
				entry, ok := entryCache[line.EntryID]
				if !ok {
					entry, err = s.entryRepo.GetByID(ctx, line.EntryID)
					if err != nil {
						return nil, err
					}
					if entry == nil {
						return nil, ErrEntryNotFound
					}
					entryCache[line.EntryID] = entry
				}
				if entry.Date.After(date) {
					continue
				}
			}

			if line.Direction == models.LineDirectionDebit {
				accumulator.drTotal = accumulator.drTotal.Add(line.Amount)
			} else {
				accumulator.crTotal = accumulator.crTotal.Add(line.Amount)
			}
		}
	}

	trialBalance := make([]*TrialBalanceItem, 0, len(order))
	for _, key := range order {
		accumulator := accumulators[key]
		if accumulator == nil || accumulator.account == nil {
			continue
		}
		if accumulator.drTotal.IsZero() && accumulator.crTotal.IsZero() {
			continue
		}

		trialBalance = append(trialBalance, &TrialBalanceItem{
			AccountID:   accumulator.account.ID,
			AccountCode: accumulator.account.Code,
			AccountName: accumulator.account.Name,
			AccountType: accumulator.account.Type,
			DrBalance:   accumulator.drTotal,
			CrBalance:   accumulator.crTotal,
			NetBalance:  accumulator.drTotal.Sub(accumulator.crTotal),
		})
	}

	return trialBalance, nil
}

func (s *JournalEntryService) validateCreateInput(input CreateJournalEntryInput) error {
	if input.Date.IsZero() {
		return ErrEntryDateRequired
	}
	if len(input.Lines) < 2 {
		return ErrEntryRequiresAtLeastTwoLines
	}
	return nil
}

func (s *JournalEntryService) validateAccounts(ctx context.Context, lines []CreateJournalLineInput) error {
	for _, line := range lines {
		acc, err := s.accountRepo.GetByID(ctx, line.AccountID)
		if err != nil {
			return err
		}
		if acc == nil {
			return ErrAccountNotFound
		}
	}
	return nil
}

func (s *JournalEntryService) validateCurrencyConsistency(lines []CreateJournalLineInput) error {
	if len(lines) == 0 {
		return nil
	}
	firstCurrency := lines[0].Currency
	for _, line := range lines[1:] {
		if line.Currency != firstCurrency {
			return ErrCurrencyMismatch
		}
	}
	return nil
}

func (s *JournalEntryService) validateBalanced(lines []CreateJournalLineInput) error {
	var drTotal, crTotal decimal.Decimal
	for _, line := range lines {
		amt := line.Amount
		if line.Direction == models.LineDirectionDebit {
			drTotal = drTotal.Add(amt)
		} else {
			crTotal = crTotal.Add(amt)
		}
	}
	if !drTotal.Equal(crTotal) {
		return ErrEntryNotBalanced
	}
	return nil
}

func stringPtrToStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

var (
	ErrEntryDateRequired            = &ValidationError{Field: "date", Message: "entry date is required"}
	ErrEntryRequiresAtLeastTwoLines = &ValidationError{Field: "lines", Message: "entry requires at least 2 lines"}
	ErrCurrencyMismatch             = &ValidationError{Field: "lines", Message: "all lines must use same currency"}
	ErrEntryNotBalanced             = &ValidationError{Field: "lines", Message: "debit and credit must balance"}
	ErrEntryNotFound                = &ValidationError{Field: "id", Message: "entry not found"}
	ErrEntryAlreadyPosted           = &ValidationError{Field: "status", Message: "entry already posted"}
)
