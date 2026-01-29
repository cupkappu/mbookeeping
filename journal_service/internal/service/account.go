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

func (s *AccountService) GetByID(ctx context.Context, id string) (*models.Account, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *AccountService) Update(ctx context.Context, tenantID string, id string, input UpdateAccountInput) (*models.Account, error) {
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

func (s *AccountService) List(ctx context.Context, filter repository.AccountFilter) ([]*models.Account, error) {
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
