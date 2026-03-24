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
	accountSvc  *service.AccountService
	journalSvc  *service.JournalEntryService
	rateClient  *service.RateClient
	tenantRepo  repository.TenantRepositoryInterface
}

func NewResolver(accountSvc *service.AccountService, journalSvc *service.JournalEntryService, rateClient *service.RateClient, tenantRepo repository.TenantRepositoryInterface) *Resolver {
	return &Resolver{
		accountSvc: accountSvc,
		journalSvc: journalSvc,
		rateClient: rateClient,
		tenantRepo: tenantRepo,
	}
}

type QueryResolver struct {
	*Resolver
}

func (r *QueryResolver) Tenants(ctx context.Context) ([]*models.Tenant, error) {
	return r.tenantRepo.List(ctx)
}

type MutationResolver struct {
	*Resolver
}

func (r *MutationResolver) CreateTenant(ctx context.Context, name string) (*models.Tenant, error) {
	tenant := &models.Tenant{
		ID:   GetTenantID(ctx),
		Name: name,
	}
	if err := r.tenantRepo.Create(ctx, tenant); err != nil {
		return nil, err
	}
	return tenant, nil
}

func (r *Resolver) Query() QueryResolver {
	return QueryResolver{r}
}

func (r *Resolver) Mutation() MutationResolver {
	return MutationResolver{r}
}

func (r *QueryResolver) Accounts(ctx context.Context, typ *models.AccountType, currency *string, status *models.AccountStatus, targetCurrency *string) ([]*models.Account, error) {
	tenantID := GetTenantID(ctx)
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
	return r.accountSvc.List(ctx, tenantID, filter)
}

func (r *QueryResolver) Account(ctx context.Context, id string, targetCurrency *string) (*models.Account, error) {
	tenantID := GetTenantID(ctx)
	return r.accountSvc.GetByID(ctx, tenantID, id)
}

func (r *QueryResolver) AccountSummary(ctx context.Context, targetCurrency *string) (*service.AccountSummary, error) {
	tenantID := GetTenantID(ctx)
	return r.accountSvc.GetSummary(ctx, tenantID, targetCurrency)
}

// ConvertedBalance calculates the converted balance for an account
func (r *Resolver) ConvertedBalance(ctx context.Context, acc *models.Account, targetCurrency string) (*decimal.Decimal, error) {
	if targetCurrency == "" || r.rateClient == nil {
		return nil, nil
	}

	// Same currency, return original balance
	if acc.Currency == targetCurrency {
		return &acc.Balance, nil
	}

	rate, err := r.rateClient.GetRate(ctx, acc.Currency, targetCurrency)
	if err != nil {
		return nil, nil // Return nil on rate lookup failure
	}

	converted := acc.Balance.Mul(decimal.NewFromFloat(rate.Value))
	return &converted, nil
}

// ExchangeRate gets the exchange rate from account currency to target currency
func (r *Resolver) ExchangeRate(ctx context.Context, acc *models.Account, targetCurrency string) (*decimal.Decimal, error) {
	if targetCurrency == "" || r.rateClient == nil {
		return nil, nil
	}

	// Same currency, rate is 1.0
	if acc.Currency == targetCurrency {
		one := decimal.NewFromInt(1)
		return &one, nil
	}

	rate, err := r.rateClient.GetRate(ctx, acc.Currency, targetCurrency)
	if err != nil {
		return nil, nil // Return nil on rate lookup failure
	}

	rateValue := decimal.NewFromFloat(rate.Value)
	return &rateValue, nil
}

// ConvertedSummary calculates the converted account summary
func (r *Resolver) ConvertedSummary(ctx context.Context, summary *service.AccountSummary, targetCurrency string) (*service.ConvertedSummary, error) {
	if targetCurrency == "" || r.rateClient == nil {
		return nil, nil
	}

	// Same currency as summary, return identity
	if summary.Currency == targetCurrency {
		return &service.ConvertedSummary{
			TotalAssets:      summary.TotalAssets,
			TotalLiabilities: summary.TotalLiabilities,
			TotalEquity:      summary.TotalEquity,
			Currency:         summary.Currency,
		}, nil
	}

	rate, err := r.rateClient.GetRate(ctx, summary.Currency, targetCurrency)
	if err != nil {
		return nil, nil
	}

	rateValue := decimal.NewFromFloat(rate.Value)
	return &service.ConvertedSummary{
		TotalAssets:      summary.TotalAssets.Mul(rateValue),
		TotalLiabilities: summary.TotalLiabilities.Mul(rateValue),
		TotalEquity:      summary.TotalEquity.Mul(rateValue),
		Currency:         targetCurrency,
	}, nil
}

func (r *QueryResolver) JournalEntries(ctx context.Context, from *time.Time, to *time.Time, accountID *string) ([]*models.JournalEntry, error) {
	tenantID := GetTenantID(ctx)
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
	return r.journalSvc.List(ctx, tenantID, filter)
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
	tenantID := GetTenantID(ctx)
	return r.journalSvc.GetByID(ctx, tenantID, id)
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
