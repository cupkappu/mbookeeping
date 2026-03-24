package service

import (
	"context"
	"strings"
	"time"

	"github.com/mbookeeping/journal_service/internal/models"
	"github.com/mbookeeping/journal_service/internal/repository"
	"github.com/shopspring/decimal"
)

type AccountService struct {
	repo repository.AccountRepositoryInterface
}

func NewAccountService(repo repository.AccountRepositoryInterface) *AccountService {
	return &AccountService{repo: repo}
}

// GetRepo returns the underlying repository for tenant-aware operations
func (s *AccountService) GetRepo() repository.AccountRepositoryInterface {
	return s.repo
}

type CreateAccountInput struct {
	Code     string
	Name     string
	Type     models.AccountType
	Currency string
}

type UpdateAccountInput struct {
	Name   *string
	Status *models.AccountStatus
}

func (s *AccountService) Create(ctx context.Context, tenantID string, input CreateAccountInput) (*models.Account, error) {
	input = normalizeCreateAccountInput(input)
	if err := input.Validate(); err != nil {
		return nil, err
	}

	// Set tenant ID on repository
	if taRepo, ok := s.repo.(repository.TenantAwareRepository); ok {
		taRepo.SetTenantID(tenantID)
	}

	existingAccounts, err := s.repo.List(ctx, repository.AccountFilter{Currency: input.Currency})
	if err != nil {
		return nil, err
	}
	if existing := findMatchingAccount(existingAccounts, input.Code, input.Currency, input.Type); existing != nil {
		if existing.Type != input.Type {
			return nil, &ValidationError{Field: "code", Message: "account code already exists with a different type"}
		}
		if existing.Status != models.AccountStatusActive {
			existing.Status = models.AccountStatusActive
			existing.UpdatedAt = time.Now()
			if err := s.repo.Update(ctx, existing); err != nil {
				return nil, err
			}
		}
		return existing, nil
	}

	now := time.Now()
	account := &models.Account{
		Code:      input.Code,
		Name:      input.Name,
		Type:      input.Type,
		Currency:  input.Currency,
		Balance:   decimal.Zero,
		Status:    models.AccountStatusActive,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.repo.Create(ctx, account); err != nil {
		return nil, err
	}

	return account, nil
}

func (s *AccountService) GetByID(ctx context.Context, tenantID string, id string) (*models.Account, error) {
	// Set tenant ID on repository
	if taRepo, ok := s.repo.(repository.TenantAwareRepository); ok {
		taRepo.SetTenantID(tenantID)
	}
	return s.repo.GetByID(ctx, id)
}

func (s *AccountService) Update(ctx context.Context, tenantID string, id string, input UpdateAccountInput) (*models.Account, error) {
	// Set tenant ID on repository
	if taRepo, ok := s.repo.(repository.TenantAwareRepository); ok {
		taRepo.SetTenantID(tenantID)
	}

	account, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if account == nil {
		return nil, ErrAccountNotFound
	}

	if input.Name != nil {
		account.Name = *input.Name
	}
	if input.Status != nil {
		account.Status = *input.Status
	}
	account.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, account); err != nil {
		return nil, err
	}

	return account, nil
}

func (s *AccountService) List(ctx context.Context, tenantID string, filter repository.AccountFilter) ([]*models.Account, error) {
	// Set tenant ID on repository
	if taRepo, ok := s.repo.(repository.TenantAwareRepository); ok {
		taRepo.SetTenantID(tenantID)
	}
	accounts, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, err
	}
	return mergeAccounts(accounts), nil
}

func (i CreateAccountInput) Validate() error {
	if strings.TrimSpace(i.Code) == "" {
		return ErrAccountCodeRequired
	}
	if strings.TrimSpace(i.Name) == "" {
		return ErrAccountNameRequired
	}
	currency := strings.ToUpper(strings.TrimSpace(i.Currency))
	if currency == "" {
		return ErrAccountCurrencyRequired
	}
	if !isValidCurrencyCode(currency) {
		return ErrInvalidAccountCurrency
	}
	if !i.Type.IsValid() {
		return ErrInvalidAccountType
	}
	return nil
}

var (
	ErrAccountCodeRequired     = &ValidationError{Field: "code", Message: "account code is required"}
	ErrAccountNameRequired     = &ValidationError{Field: "name", Message: "account name is required"}
	ErrAccountCurrencyRequired = &ValidationError{Field: "currency", Message: "account currency is required"}
	ErrInvalidAccountCurrency  = &ValidationError{Field: "currency", Message: "account currency must be a 3-letter uppercase code"}
	ErrInvalidAccountType      = &ValidationError{Field: "type", Message: "invalid account type"}
	ErrAccountNotFound         = &ValidationError{Field: "id", Message: "account not found"}
)

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Message
}

func normalizeCreateAccountInput(input CreateAccountInput) CreateAccountInput {
	input.Code = strings.TrimSpace(input.Code)
	input.Name = strings.TrimSpace(input.Name)
	input.Currency = strings.ToUpper(strings.TrimSpace(input.Currency))
	return input
}

func isValidCurrencyCode(value string) bool {
	if len(value) != 3 {
		return false
	}

	for _, char := range value {
		if char < 'A' || char > 'Z' {
			return false
		}
	}

	return true
}

// AccountSummary represents a summary of account balances grouped by type
type AccountSummary struct {
	TotalAssets      decimal.Decimal
	TotalLiabilities decimal.Decimal
	TotalEquity      decimal.Decimal
	Currency         string
}

// ConvertedSummary represents an account summary converted to a target currency
type ConvertedSummary struct {
	TotalAssets      decimal.Decimal
	TotalLiabilities decimal.Decimal
	TotalEquity      decimal.Decimal
	Currency         string
}

// GetSummary calculates the account summary for a tenant
func (s *AccountService) GetSummary(ctx context.Context, tenantID string, targetCurrency *string) (*AccountSummary, error) {
	// Set tenant ID on repository
	if taRepo, ok := s.repo.(repository.TenantAwareRepository); ok {
		taRepo.SetTenantID(tenantID)
	}

	accounts, err := s.List(ctx, tenantID, repository.AccountFilter{})
	if err != nil {
		return nil, err
	}

	summary := &AccountSummary{
		TotalAssets:      decimal.Zero,
		TotalLiabilities: decimal.Zero,
		TotalEquity:      decimal.Zero,
	}

	for _, acc := range accounts {
		// Use the first account's currency as the summary currency
		if summary.Currency == "" {
			summary.Currency = acc.Currency
		}

		switch acc.Type {
		case models.AccountTypeAsset:
			summary.TotalAssets = summary.TotalAssets.Add(acc.Balance)
		case models.AccountTypeLiability:
			summary.TotalLiabilities = summary.TotalLiabilities.Add(acc.Balance)
		case models.AccountTypeEquity:
			summary.TotalEquity = summary.TotalEquity.Add(acc.Balance)
		}
	}

	// Calculate equity as assets - liabilities if no equity accounts exist
	if summary.TotalEquity.IsZero() {
		summary.TotalEquity = summary.TotalAssets.Sub(summary.TotalLiabilities)
	}

	return summary, nil
}

func mergeAccounts(accounts []*models.Account) []*models.Account {
	if len(accounts) < 2 {
		return accounts
	}

	merged := make(map[string]*models.Account, len(accounts))
	order := make([]string, 0, len(accounts))

	for _, account := range accounts {
		if account == nil {
			continue
		}

		key := accountMergeKey(account.Code, account.Currency, account.Type)
		existing, ok := merged[key]
		if !ok {
			cloned := cloneAccount(account)
			merged[key] = cloned
			order = append(order, key)
			continue
		}

		totalBalance := existing.Balance.Add(account.Balance)
		createdAt := existing.CreatedAt
		if createdAt.IsZero() || (!account.CreatedAt.IsZero() && account.CreatedAt.Before(createdAt)) {
			createdAt = account.CreatedAt
		}
		updatedAt := existing.UpdatedAt
		if account.UpdatedAt.After(updatedAt) {
			updatedAt = account.UpdatedAt
		}

		if preferAccountRecord(existing, account) {
			replacement := cloneAccount(account)
			replacement.Balance = totalBalance
			replacement.CreatedAt = createdAt
			replacement.UpdatedAt = updatedAt
			if existing.Status == models.AccountStatusActive || account.Status == models.AccountStatusActive {
				replacement.Status = models.AccountStatusActive
			}
			merged[key] = replacement
			continue
		}

		existing.Balance = totalBalance
		existing.CreatedAt = createdAt
		existing.UpdatedAt = updatedAt
		if account.Status == models.AccountStatusActive {
			existing.Status = models.AccountStatusActive
		}
	}

	result := make([]*models.Account, 0, len(order))
	for _, key := range order {
		result = append(result, merged[key])
	}
	return result
}

func findMatchingAccount(accounts []*models.Account, code, currency string, accountType models.AccountType) *models.Account {
	var matched *models.Account
	for _, account := range accounts {
		if account == nil || account.Code != code || account.Currency != currency {
			continue
		}
		if matched == nil {
			matched = account
			continue
		}
		if matched.Type != accountType && account.Type == accountType {
			matched = account
			continue
		}
		if preferAccountRecord(matched, account) {
			matched = account
		}
	}
	return matched
}

func preferAccountRecord(current, candidate *models.Account) bool {
	if candidate == nil {
		return false
	}
	if current == nil {
		return true
	}
	if current.Status != models.AccountStatusActive && candidate.Status == models.AccountStatusActive {
		return true
	}
	if current.Status == models.AccountStatusActive && candidate.Status != models.AccountStatusActive {
		return false
	}
	if candidate.UpdatedAt.After(current.UpdatedAt) {
		return true
	}
	if current.UpdatedAt.After(candidate.UpdatedAt) {
		return false
	}
	if candidate.CreatedAt.After(current.CreatedAt) {
		return true
	}
	if current.CreatedAt.After(candidate.CreatedAt) {
		return false
	}
	return candidate.ID > current.ID
}

func cloneAccount(account *models.Account) *models.Account {
	if account == nil {
		return nil
	}
	cloned := *account
	return &cloned
}

func accountMergeKey(code, currency string, accountType models.AccountType) string {
	return code + "\x00" + currency + "\x00" + string(accountType)
}
