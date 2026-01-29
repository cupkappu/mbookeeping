package graphql

import (
	"context"
	"time"

	"github.com/mbookeeping/journal_service/internal/models"
	"github.com/mbookeeping/journal_service/internal/repository"
	"github.com/mbookeeping/journal_service/internal/service"
	"github.com/shopspring/decimal"
)

type Resolver struct {
	accountSvc *service.AccountService
	journalSvc *service.JournalEntryService
}

func NewResolver(accountSvc *service.AccountService, journalSvc *service.JournalEntryService) *Resolver {
	return &Resolver{
		accountSvc: accountSvc,
		journalSvc: journalSvc,
	}
}

type QueryResolver struct {
	*Resolver
}

type MutationResolver struct {
	*Resolver
}

func (r *Resolver) Query() QueryResolver {
	return QueryResolver{r}
}

func (r *Resolver) Mutation() MutationResolver {
	return MutationResolver{r}
}

func (r *QueryResolver) Accounts(ctx context.Context, typ *models.AccountType, currency *string, status *models.AccountStatus) ([]*models.Account, error) {
	filter := repository.AccountFilter{}
	if typ != nil {
		filter.Type = string(*typ)
	}
	if currency != nil {
		filter.Currency = *currency
	}
	if status != nil {
		filter.Status = string(*status)
	}
	return r.accountSvc.List(ctx, filter)
}

func (r *QueryResolver) JournalEntries(ctx context.Context, from *time.Time, to *time.Time, accountID *string) ([]*models.JournalEntry, error) {
	filter := repository.JournalEntryFilter{}
	if from != nil {
		filter.From = *from
	}
	if to != nil {
		filter.To = *to
	}
	if accountID != nil {
		filter.AccountID = *accountID
	}
	return r.journalSvc.List(ctx, filter)
}

func (r *MutationResolver) CreateAccount(ctx context.Context, input service.CreateAccountInput) (*models.Account, error) {
	tenantID := GetTenantID(ctx)
	return r.accountSvc.Create(ctx, tenantID, input)
}

func (r *MutationResolver) CreateJournalEntry(ctx context.Context, input service.CreateJournalEntryInput) (*models.JournalEntry, error) {
	tenantID := GetTenantID(ctx)
	return r.journalSvc.Create(ctx, tenantID, input)
}

func (r *QueryResolver) JournalEntry(ctx context.Context, id string) (*models.JournalEntry, error) {
	return r.journalSvc.GetByID(ctx, id)
}

func (r *QueryResolver) Account(ctx context.Context, id string) (*models.Account, error) {
	return r.accountSvc.GetByID(ctx, id)
}

func (r *QueryResolver) TrialBalance(ctx context.Context, date time.Time) ([]*service.TrialBalanceItem, error) {
	tenantID := GetTenantID(ctx)
	return r.journalSvc.GetTrialBalance(ctx, tenantID, date)
}

func (r *MutationResolver) PostJournalEntry(ctx context.Context, id string) (*models.JournalEntry, error) {
	tenantID := GetTenantID(ctx)
	return r.journalSvc.Post(ctx, tenantID, id)
}

func (r *MutationResolver) UpdateAccount(ctx context.Context, id string, input service.UpdateAccountInput) (*models.Account, error) {
	tenantID := GetTenantID(ctx)
	return r.accountSvc.Update(ctx, tenantID, id, input)
}

// CreateJournalEntryInput implements gqlgen input binding
type CreateJournalEntryInput struct {
	Date        time.Time
	Description *string
	Lines       []JournalLineInput
}

type JournalLineInput struct {
	AccountID string
	Direction models.LineDirection
	Amount    decimal.Decimal
	Currency  string
}

// CreateAccountInput implements gqlgen input binding
type CreateAccountInput struct {
	Code     string
	Name     string
	Type     models.AccountType
	Currency string
}

// UpdateAccountInput implements gqlgen input binding
type UpdateAccountInput struct {
	Name   *string
	Status *models.AccountStatus
}
