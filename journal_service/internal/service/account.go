package service

import (
	"context"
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
	if err := input.Validate(); err != nil {
		return nil, err
	}

	// Set tenant ID on repository
	if taRepo, ok := s.repo.(repository.TenantAwareRepository); ok {
		taRepo.SetTenantID(tenantID)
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
	return s.repo.List(ctx, filter)
}

func (i CreateAccountInput) Validate() error {
	if i.Code == "" {
		return ErrAccountCodeRequired
	}
	if i.Name == "" {
		return ErrAccountNameRequired
	}
	if !i.Type.IsValid() {
		return ErrInvalidAccountType
	}
	return nil
}

var (
	ErrAccountCodeRequired = &ValidationError{Field: "code", Message: "account code is required"}
	ErrAccountNameRequired = &ValidationError{Field: "name", Message: "account name is required"}
	ErrInvalidAccountType  = &ValidationError{Field: "type", Message: "invalid account type"}
	ErrAccountNotFound     = &ValidationError{Field: "id", Message: "account not found"}
)

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Message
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

	accounts, err := s.repo.List(ctx, repository.AccountFilter{})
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
