package graphql

import (
	"context"
	"testing"
	"time"

	"github.com/mbookeeping/journal_service/internal/models"
	"github.com/mbookeeping/journal_service/internal/service"
	"github.com/mbookeeping/journal_service/tests/mocks"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewResolver(t *testing.T) {
	t.Run("creates resolver with services", func(t *testing.T) {
		accountRepo := mocks.NewMockAccountRepository()
		entryRepo := mocks.NewMockJournalEntryRepository()
		tenantRepo := mocks.NewMockTenantRepository()
		accountSvc := service.NewAccountService(accountRepo)
		entrySvc := service.NewJournalEntryService(entryRepo, accountRepo)

		resolver := NewResolver(accountSvc, entrySvc, nil, tenantRepo)

		assert.NotNil(t, resolver)
		assert.Equal(t, accountSvc, resolver.accountSvc)
		assert.Equal(t, entrySvc, resolver.journalSvc)
		assert.Nil(t, resolver.rateClient)
	})
}

func TestResolver_Query(t *testing.T) {
	t.Run("returns QueryResolver", func(t *testing.T) {
		accountRepo := mocks.NewMockAccountRepository()
		entryRepo := mocks.NewMockJournalEntryRepository()
		tenantRepo := mocks.NewMockTenantRepository()
		accountSvc := service.NewAccountService(accountRepo)
		entrySvc := service.NewJournalEntryService(entryRepo, accountRepo)
		resolver := NewResolver(accountSvc, entrySvc, nil, tenantRepo)

		q := resolver.Query()

		assert.NotNil(t, q)
		assert.IsType(t, QueryResolver{}, q)
	})
}

func TestResolver_Mutation(t *testing.T) {
	t.Run("returns MutationResolver", func(t *testing.T) {
		accountRepo := mocks.NewMockAccountRepository()
		entryRepo := mocks.NewMockJournalEntryRepository()
		accountSvc := service.NewAccountService(accountRepo)
		entrySvc := service.NewJournalEntryService(entryRepo, accountRepo)
		resolver := NewResolver(accountSvc, entrySvc, nil, mocks.NewMockTenantRepository())

		m := resolver.Mutation()

		assert.NotNil(t, m)
		assert.IsType(t, MutationResolver{}, m)
	})
}

func TestConvertedBalance(t *testing.T) {
	accountRepo := mocks.NewMockAccountRepository()
	entryRepo := mocks.NewMockJournalEntryRepository()
	accountSvc := service.NewAccountService(accountRepo)
	entrySvc := service.NewJournalEntryService(entryRepo, accountRepo)
	resolver := NewResolver(accountSvc, entrySvc, nil, mocks.NewMockTenantRepository())
	ctx := context.Background()

	t.Run("returns nil when target currency is empty", func(t *testing.T) {
		acc := mocks.CreateTestAccount("acc-1", "1001", "Cash", models.AccountTypeAsset, "USD")

		result, err := resolver.ConvertedBalance(ctx, acc, "")

		require.NoError(t, err)
		assert.Nil(t, result)
	})

	t.Run("returns nil when rateClient is nil", func(t *testing.T) {
		acc := mocks.CreateTestAccount("acc-1", "1001", "Cash", models.AccountTypeAsset, "USD")

		result, err := resolver.ConvertedBalance(ctx, acc, "EUR")

		require.NoError(t, err)
		assert.Nil(t, result)
	})

	t.Run("returns nil when rateClient is nil and currencies differ", func(t *testing.T) {
		acc := mocks.CreateTestAccount("acc-1", "1001", "Cash", models.AccountTypeAsset, "USD")
		acc.Balance = decimal.NewFromInt(1000)

		result, err := resolver.ConvertedBalance(ctx, acc, "EUR")

		require.NoError(t, err)
		assert.Nil(t, result)
	})
}

func TestExchangeRate(t *testing.T) {
	t.Run("returns nil when rateClient is nil", func(t *testing.T) {
		accountRepo := mocks.NewMockAccountRepository()
		entryRepo := mocks.NewMockJournalEntryRepository()
		accountSvc := service.NewAccountService(accountRepo)
		entrySvc := service.NewJournalEntryService(entryRepo, accountRepo)
		resolver := NewResolver(accountSvc, entrySvc, nil, mocks.NewMockTenantRepository())

		acc := mocks.CreateTestAccount("acc-1", "1001", "Cash", models.AccountTypeAsset, "USD")
		result, err := resolver.ExchangeRate(context.Background(), acc, "EUR")

		require.NoError(t, err)
		assert.Nil(t, result)
	})
}

func TestMutationResolver_CreateAccount(t *testing.T) {
	accountRepo := mocks.NewMockAccountRepository()
	entryRepo := mocks.NewMockJournalEntryRepository()
	accountSvc := service.NewAccountService(accountRepo)
	entrySvc := service.NewJournalEntryService(entryRepo, accountRepo)
	resolver := NewResolver(accountSvc, entrySvc, nil, mocks.NewMockTenantRepository())
	ctx := context.Background()
	mutRes := MutationResolver{Resolver: resolver}

	t.Run("creates account with valid input", func(t *testing.T) {
		ctx := GetTenantIDContext(ctx, "tenant-1")
		input := service.CreateAccountInput{
			Code:     "1001",
			Name:     "Cash",
			Type:     models.AccountTypeAsset,
			Currency: "USD",
		}

		acc, err := mutRes.CreateAccount(ctx, input)

		require.NoError(t, err)
		assert.NotNil(t, acc)
		assert.Equal(t, "1001", acc.Code)
		assert.Equal(t, "Cash", acc.Name)
	})
}

func TestMutationResolver_UpdateAccount(t *testing.T) {
	accountRepo := mocks.NewMockAccountRepository()
	entryRepo := mocks.NewMockJournalEntryRepository()
	accountSvc := service.NewAccountService(accountRepo)
	entrySvc := service.NewJournalEntryService(entryRepo, accountRepo)
	resolver := NewResolver(accountSvc, entrySvc, nil, mocks.NewMockTenantRepository())
	ctx := GetTenantIDContext(context.Background(), "tenant-1")
	mutRes := MutationResolver{Resolver: resolver}

	t.Run("updates account name", func(t *testing.T) {
		input := service.CreateAccountInput{
			Code:     "1001",
			Name:     "Cash",
			Type:     models.AccountTypeAsset,
			Currency: "USD",
		}
		acc, _ := mutRes.CreateAccount(ctx, input)

		newName := "Bank Account"
		updateInput := service.UpdateAccountInput{Name: &newName}

		updated, err := mutRes.UpdateAccount(ctx, acc.ID, updateInput)

		require.NoError(t, err)
		assert.Equal(t, "Bank Account", updated.Name)
	})
}

func TestMutationResolver_CreateJournalEntry(t *testing.T) {
	accountRepo := mocks.NewMockAccountRepository()
	entryRepo := mocks.NewMockJournalEntryRepository()
	accountSvc := service.NewAccountService(accountRepo)
	entrySvc := service.NewJournalEntryService(entryRepo, accountRepo)
	resolver := NewResolver(accountSvc, entrySvc, nil, mocks.NewMockTenantRepository())
	ctx := GetTenantIDContext(context.Background(), "tenant-1")
	mutRes := MutationResolver{Resolver: resolver}

	t.Run("creates journal entry with valid input", func(t *testing.T) {
		// Create accounts first
		accInput1 := service.CreateAccountInput{
			Code: "1001", Name: "Cash", Type: models.AccountTypeAsset, Currency: "USD",
		}
		accInput2 := service.CreateAccountInput{
			Code: "2001", Name: "Payable", Type: models.AccountTypeLiability, Currency: "USD",
		}
		acc1, _ := mutRes.CreateAccount(ctx, accInput1)
		acc2, _ := mutRes.CreateAccount(ctx, accInput2)

		desc := "Test Entry"
		input := service.CreateJournalEntryInput{
			Date:        time.Now(),
			Description: &desc,
			Lines: []service.CreateJournalLineInput{
				{AccountID: acc1.ID, Direction: models.LineDirectionDebit, Amount: decimal.NewFromInt(100), Currency: "USD"},
				{AccountID: acc2.ID, Direction: models.LineDirectionCredit, Amount: decimal.NewFromInt(100), Currency: "USD"},
			},
		}

		entry, err := mutRes.CreateJournalEntry(ctx, input)

		require.NoError(t, err)
		assert.NotNil(t, entry)
		assert.Equal(t, models.EntryStatusDraft, entry.Status)
	})
}

func TestMutationResolver_PostJournalEntry(t *testing.T) {
	accountRepo := mocks.NewMockAccountRepository()
	entryRepo := mocks.NewMockJournalEntryRepository()
	accountSvc := service.NewAccountService(accountRepo)
	entrySvc := service.NewJournalEntryService(entryRepo, accountRepo)
	resolver := NewResolver(accountSvc, entrySvc, nil, mocks.NewMockTenantRepository())
	ctx := GetTenantIDContext(context.Background(), "tenant-1")
	mutRes := MutationResolver{Resolver: resolver}

	t.Run("posts draft entry", func(t *testing.T) {
		// Create accounts and entry
		accInput1 := service.CreateAccountInput{
			Code: "1001", Name: "Cash", Type: models.AccountTypeAsset, Currency: "USD",
		}
		accInput2 := service.CreateAccountInput{
			Code: "2001", Name: "Payable", Type: models.AccountTypeLiability, Currency: "USD",
		}
		acc1, _ := mutRes.CreateAccount(ctx, accInput1)
		acc2, _ := mutRes.CreateAccount(ctx, accInput2)

		desc := "Test Entry"
		input := service.CreateJournalEntryInput{
			Date:        time.Now(),
			Description: &desc,
			Lines: []service.CreateJournalLineInput{
				{AccountID: acc1.ID, Direction: models.LineDirectionDebit, Amount: decimal.NewFromInt(100), Currency: "USD"},
				{AccountID: acc2.ID, Direction: models.LineDirectionCredit, Amount: decimal.NewFromInt(100), Currency: "USD"},
			},
		}
		entry, _ := mutRes.CreateJournalEntry(ctx, input)

		posted, err := mutRes.PostJournalEntry(ctx, entry.ID)

		require.NoError(t, err)
		assert.Equal(t, models.EntryStatusPosted, posted.Status)
	})
}

func TestQueryResolver_JournalEntries(t *testing.T) {
	accountRepo := mocks.NewMockAccountRepository()
	entryRepo := mocks.NewMockJournalEntryRepository()
	accountSvc := service.NewAccountService(accountRepo)
	entrySvc := service.NewJournalEntryService(entryRepo, accountRepo)
	resolver := NewResolver(accountSvc, entrySvc, nil, mocks.NewMockTenantRepository())
	ctx := GetTenantIDContext(context.Background(), "tenant-1")
	queryRes := QueryResolver{Resolver: resolver}
	mutRes := MutationResolver{Resolver: resolver}

	t.Run("returns all journal entries", func(t *testing.T) {
		// Create accounts and entries
		accInput1 := service.CreateAccountInput{
			Code: "1001", Name: "Cash", Type: models.AccountTypeAsset, Currency: "USD",
		}
		accInput2 := service.CreateAccountInput{
			Code: "2001", Name: "Payable", Type: models.AccountTypeLiability, Currency: "USD",
		}
		acc1, _ := mutRes.CreateAccount(ctx, accInput1)
		acc2, _ := mutRes.CreateAccount(ctx, accInput2)

		input := service.CreateJournalEntryInput{
			Date:        time.Now(),
			Lines: []service.CreateJournalLineInput{
				{AccountID: acc1.ID, Direction: models.LineDirectionDebit, Amount: decimal.NewFromInt(100), Currency: "USD"},
				{AccountID: acc2.ID, Direction: models.LineDirectionCredit, Amount: decimal.NewFromInt(100), Currency: "USD"},
			},
		}
		_, _ = mutRes.CreateJournalEntry(ctx, input)
		_, _ = mutRes.CreateJournalEntry(ctx, input)

		entries, err := queryRes.JournalEntries(ctx, nil, nil, nil)

		require.NoError(t, err)
		assert.Len(t, entries, 2)
	})

	t.Run("returns empty list when no entries", func(t *testing.T) {
		// Create fresh repositories to avoid state leakage
		accountRepo := mocks.NewMockAccountRepository()
		entryRepo := mocks.NewMockJournalEntryRepository()
		accountSvc := service.NewAccountService(accountRepo)
		entrySvc := service.NewJournalEntryService(entryRepo, accountRepo)
		resolver := NewResolver(accountSvc, entrySvc, nil, mocks.NewMockTenantRepository())
		queryRes := QueryResolver{Resolver: resolver}
		ctx := GetTenantIDContext(context.Background(), "tenant-1")

		entries, err := queryRes.JournalEntries(ctx, nil, nil, nil)

		require.NoError(t, err)
		assert.Empty(t, entries)
	})
}

func TestQueryResolver_JournalEntry(t *testing.T) {
	accountRepo := mocks.NewMockAccountRepository()
	entryRepo := mocks.NewMockJournalEntryRepository()
	accountSvc := service.NewAccountService(accountRepo)
	entrySvc := service.NewJournalEntryService(entryRepo, accountRepo)
	resolver := NewResolver(accountSvc, entrySvc, nil, mocks.NewMockTenantRepository())
	ctx := GetTenantIDContext(context.Background(), "tenant-1")
	queryRes := QueryResolver{Resolver: resolver}
	mutRes := MutationResolver{Resolver: resolver}

	t.Run("returns journal entry by ID", func(t *testing.T) {
		// Create account and entry
		accInput1 := service.CreateAccountInput{
			Code: "1001", Name: "Cash", Type: models.AccountTypeAsset, Currency: "USD",
		}
		accInput2 := service.CreateAccountInput{
			Code: "2001", Name: "Payable", Type: models.AccountTypeLiability, Currency: "USD",
		}
		acc1, _ := mutRes.CreateAccount(ctx, accInput1)
		acc2, _ := mutRes.CreateAccount(ctx, accInput2)

		input := service.CreateJournalEntryInput{
			Date:        time.Now(),
			Lines: []service.CreateJournalLineInput{
				{AccountID: acc1.ID, Direction: models.LineDirectionDebit, Amount: decimal.NewFromInt(100), Currency: "USD"},
				{AccountID: acc2.ID, Direction: models.LineDirectionCredit, Amount: decimal.NewFromInt(100), Currency: "USD"},
			},
		}
		entry, _ := mutRes.CreateJournalEntry(ctx, input)

		result, err := queryRes.JournalEntry(ctx, entry.ID)

		require.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, entry.ID, result.ID)
	})

	t.Run("returns nil for non-existent ID", func(t *testing.T) {
		result, err := queryRes.JournalEntry(ctx, "non-existent")

		require.NoError(t, err)
		assert.Nil(t, result)
	})
}

func TestQueryResolver_TrialBalance(t *testing.T) {
	accountRepo := mocks.NewMockAccountRepository()
	entryRepo := mocks.NewMockJournalEntryRepository()
	accountSvc := service.NewAccountService(accountRepo)
	entrySvc := service.NewJournalEntryService(entryRepo, accountRepo)
	resolver := NewResolver(accountSvc, entrySvc, nil, mocks.NewMockTenantRepository())
	ctx := GetTenantIDContext(context.Background(), "tenant-1")
	queryRes := QueryResolver{Resolver: resolver}
	mutRes := MutationResolver{Resolver: resolver}

	t.Run("returns trial balance", func(t *testing.T) {
		// Create accounts and entry
		accInput1 := service.CreateAccountInput{
			Code: "1001", Name: "Cash", Type: models.AccountTypeAsset, Currency: "USD",
		}
		accInput2 := service.CreateAccountInput{
			Code: "2001", Name: "Payable", Type: models.AccountTypeLiability, Currency: "USD",
		}
		acc1, _ := mutRes.CreateAccount(ctx, accInput1)
		acc2, _ := mutRes.CreateAccount(ctx, accInput2)

		input := service.CreateJournalEntryInput{
			Date:        time.Now(),
			Lines: []service.CreateJournalLineInput{
				{AccountID: acc1.ID, Direction: models.LineDirectionDebit, Amount: decimal.NewFromInt(500), Currency: "USD"},
				{AccountID: acc2.ID, Direction: models.LineDirectionCredit, Amount: decimal.NewFromInt(500), Currency: "USD"},
			},
		}
		entry, _ := mutRes.CreateJournalEntry(ctx, input)
		mutRes.PostJournalEntry(ctx, entry.ID)

		trialBalance, err := queryRes.TrialBalance(ctx, time.Now())

		require.NoError(t, err)
		assert.NotNil(t, trialBalance)
	})
}

func TestQueryResolver_Tenants(t *testing.T) {
	accountRepo := mocks.NewMockAccountRepository()
	entryRepo := mocks.NewMockJournalEntryRepository()
	tenantRepo := mocks.NewMockTenantRepository()
	accountSvc := service.NewAccountService(accountRepo)
	entrySvc := service.NewJournalEntryService(entryRepo, accountRepo)
	resolver := NewResolver(accountSvc, entrySvc, nil, tenantRepo)
	queryRes := QueryResolver{Resolver: resolver}
	ctx := context.Background()

	t.Run("returns empty list when no tenants", func(t *testing.T) {
		tenants, err := queryRes.Tenants(ctx)

		require.NoError(t, err)
		assert.Empty(t, tenants)
	})

	t.Run("returns all tenants", func(t *testing.T) {
		tenantRepo.Create(ctx, &models.Tenant{Name: "Tenant A"})
		tenantRepo.Create(ctx, &models.Tenant{Name: "Tenant B"})

		tenants, err := queryRes.Tenants(ctx)

		require.NoError(t, err)
		assert.Len(t, tenants, 2)
	})
}

func TestMutationResolver_CreateTenant(t *testing.T) {
	accountRepo := mocks.NewMockAccountRepository()
	entryRepo := mocks.NewMockJournalEntryRepository()
	tenantRepo := mocks.NewMockTenantRepository()
	accountSvc := service.NewAccountService(accountRepo)
	entrySvc := service.NewJournalEntryService(entryRepo, accountRepo)
	resolver := NewResolver(accountSvc, entrySvc, nil, tenantRepo)
	mutRes := MutationResolver{Resolver: resolver}
	ctx := context.Background()

	t.Run("creates tenant with valid name", func(t *testing.T) {
		tenant, err := mutRes.CreateTenant(ctx, "New Company")

		require.NoError(t, err)
		assert.NotNil(t, tenant)
		assert.NotEmpty(t, tenant.ID)
		assert.Equal(t, "New Company", tenant.Name)
		assert.False(t, tenant.CreatedAt.IsZero())
	})

	t.Run("generates unique IDs for each tenant", func(t *testing.T) {
		tenant1, _ := mutRes.CreateTenant(ctx, "Company A")
		tenant2, _ := mutRes.CreateTenant(ctx, "Company B")

		assert.NotEqual(t, tenant1.ID, tenant2.ID)
	})
}
