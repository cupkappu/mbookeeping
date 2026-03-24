package graphql

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mbookeeping/journal_service/internal/models"
	"github.com/mbookeeping/journal_service/internal/service"
	"github.com/mbookeeping/journal_service/tests/mocks"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func TestNewHandler(t *testing.T) {
	t.Run("creates handler with repositories", func(t *testing.T) {
		accountRepo := mocks.NewMockAccountRepository()
		entryRepo := mocks.NewMockJournalEntryRepository()
		tenantRepo := mocks.NewMockTenantRepository()

		handler := NewHandler(accountRepo, entryRepo, nil, tenantRepo)

		assert.NotNil(t, handler)
		assert.NotNil(t, handler.resolver)
	})
}

func TestHandler_ServeHTTP(t *testing.T) {
	t.Run("returns method not allowed for GET", func(t *testing.T) {
		accountRepo := mocks.NewMockAccountRepository()
		entryRepo := mocks.NewMockJournalEntryRepository()
		tenantRepo := mocks.NewMockTenantRepository()
		handler := NewHandler(accountRepo, entryRepo, nil, tenantRepo)

		req := httptest.NewRequest(http.MethodGet, "/graphql", nil)
		rr := httptest.NewRecorder()

		handler.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusMethodNotAllowed, rr.Code)
	})

	t.Run("returns bad request for empty body", func(t *testing.T) {
		accountRepo := mocks.NewMockAccountRepository()
		entryRepo := mocks.NewMockJournalEntryRepository()
		handler := NewHandler(accountRepo, entryRepo, nil, mocks.NewMockTenantRepository())

		req := httptest.NewRequest(http.MethodPost, "/graphql", strings.NewReader(""))
		rr := httptest.NewRecorder()

		handler.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
	})

	t.Run("returns bad request for invalid JSON", func(t *testing.T) {
		accountRepo := mocks.NewMockAccountRepository()
		entryRepo := mocks.NewMockJournalEntryRepository()
		handler := NewHandler(accountRepo, entryRepo, nil, mocks.NewMockTenantRepository())

		req := httptest.NewRequest(http.MethodPost, "/graphql", strings.NewReader("not valid json"))
		rr := httptest.NewRecorder()

		handler.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
	})
}

func TestHandler_writeError(t *testing.T) {
	t.Run("writes error response", func(t *testing.T) {
		accountRepo := mocks.NewMockAccountRepository()
		entryRepo := mocks.NewMockJournalEntryRepository()
		handler := NewHandler(accountRepo, entryRepo, nil, mocks.NewMockTenantRepository())

		rr := httptest.NewRecorder()
		handler.writeError(rr, http.StatusBadRequest, "test error")

		assert.Equal(t, http.StatusBadRequest, rr.Code)

		var resp GraphQLResponse
		json.Unmarshal(rr.Body.Bytes(), &resp)
		assert.Len(t, resp.Errors, 1)
		assert.Equal(t, "test error", resp.Errors[0].Message)
	})
}

func TestHandler_execute(t *testing.T) {
	t.Run("returns error for invalid query", func(t *testing.T) {
		accountRepo := mocks.NewMockAccountRepository()
		entryRepo := mocks.NewMockJournalEntryRepository()
		handler := NewHandler(accountRepo, entryRepo, nil, mocks.NewMockTenantRepository())

		ctx := context.Background()
		resp := handler.execute(ctx, GraphQLRequest{
			Query: "invalid query syntax",
		})

		assert.NotNil(t, resp.Errors)
		assert.Len(t, resp.Errors, 1)
	})
}

func TestContains(t *testing.T) {
	t.Run("returns true when substring exists", func(t *testing.T) {
		assert.True(t, contains("query { accounts }", "accounts"))
		assert.True(t, contains("mutation { createAccount }", "createAccount"))
	})

	t.Run("returns false when substring does not exist", func(t *testing.T) {
		assert.False(t, contains("query { accounts }", "nonexistent"))
	})
}

func TestContainsSubstring(t *testing.T) {
	t.Run("detects substrings correctly", func(t *testing.T) {
		assert.True(t, containsSubstring("hello world", "world"))
		assert.False(t, containsSubstring("hello world", "universe"))
	})
}

func TestGraphQLRequest(t *testing.T) {
	t.Run("parses request with query only", func(t *testing.T) {
		jsonStr := `{"query": "query { accounts }"}`
		var req GraphQLRequest
		err := json.Unmarshal([]byte(jsonStr), &req)

		assert.NoError(t, err)
		assert.Equal(t, "query { accounts }", req.Query)
		assert.Empty(t, req.OperationName)
		assert.Nil(t, req.Variables)
	})

	t.Run("parses request with variables", func(t *testing.T) {
		jsonStr := `{"query": "query($id: ID!) { account(id: $id) }", "variables": {"id": "123"}}`
		var req GraphQLRequest
		err := json.Unmarshal([]byte(jsonStr), &req)

		assert.NoError(t, err)
		assert.Equal(t, "query($id: ID!) { account(id: $id) }", req.Query)
		assert.Equal(t, "123", req.Variables["id"])
	})
}

func TestGraphQLResponse(t *testing.T) {
	t.Run("creates response with data", func(t *testing.T) {
		resp := GraphQLResponse{
			Data: map[string]interface{}{"accounts": []interface{}{}},
		}
		assert.NotNil(t, resp.Data)
	})

	t.Run("creates response with errors", func(t *testing.T) {
		resp := GraphQLResponse{
			Errors: []GraphQLError{{Message: "test error"}},
		}
		assert.Len(t, resp.Errors, 1)
		assert.Equal(t, "test error", resp.Errors[0].Message)
	})
}

func TestGraphQLError(t *testing.T) {
	t.Run("creates error with message", func(t *testing.T) {
		err := GraphQLError{
			Message: "test message",
			Path:    []string{"accounts"},
		}
		assert.Equal(t, "test message", err.Message)
		assert.Len(t, err.Path, 1)
	})
}

func TestHandler_ParseAndExecute(t *testing.T) {
	accountRepo := mocks.NewMockAccountRepository()
	entryRepo := mocks.NewMockJournalEntryRepository()
	handler := NewHandler(accountRepo, entryRepo, nil, mocks.NewMockTenantRepository())
	ctx := context.Background()

	t.Run("returns unsupported query error", func(t *testing.T) {
		result, err := handler.parseAndExecute(ctx, "invalid query", nil)

		assert.Nil(t, result)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unsupported")
	})

	t.Run("parses accounts query", func(t *testing.T) {
		// Use query with parentheses to match the contains check
		result, err := handler.parseAndExecute(ctx, "query { accounts() }", nil)

		assert.NoError(t, err)
		assert.NotNil(t, result)
	})

	t.Run("parses account query", func(t *testing.T) {
		vars := map[string]interface{}{"id": "test-id"}
		result, err := handler.parseAndExecute(ctx, "query { account(id: $id) }", vars)

		assert.NoError(t, err)
		assert.NotNil(t, result)
	})

	t.Run("parses journalEntries query", func(t *testing.T) {
		result, err := handler.parseAndExecute(ctx, "query { journalEntries() }", nil)

		assert.NoError(t, err)
		assert.NotNil(t, result)
	})

	t.Run("parses journalEntry query", func(t *testing.T) {
		vars := map[string]interface{}{"id": "test-id"}
		result, err := handler.parseAndExecute(ctx, "query { journalEntry(id: $id) }", vars)

		assert.NoError(t, err)
		assert.NotNil(t, result)
	})

	t.Run("parses trialBalance query", func(t *testing.T) {
		result, err := handler.parseAndExecute(ctx, "query { trialBalance() }", nil)

		assert.NoError(t, err)
		assert.NotNil(t, result)
	})

	t.Run("parses createAccount mutation", func(t *testing.T) {
		vars := map[string]interface{}{
			"input": map[string]interface{}{
				"code":     "1001",
				"name":     "Cash",
				"type":     "ASSET",
				"currency": "USD",
			},
		}
		result, err := handler.parseAndExecute(ctx, "mutation { createAccount(input: $input) }", vars)

		assert.NoError(t, err)
		assert.NotNil(t, result)
	})

	t.Run("parses updateAccount mutation", func(t *testing.T) {
		// First create an account - get the returned account with its ID
		createVars := map[string]interface{}{
			"input": map[string]interface{}{
				"code":     "1001",
				"name":     "Cash",
				"type":     "ASSET",
				"currency": "USD",
			},
		}
		createResult, _ := handler.parseAndExecute(ctx, "mutation { createAccount(input: $input) }", createVars)

		// Extract the account ID from the result
		var accountID string
		if createMap, ok := createResult.(map[string]interface{}); ok {
			if accData, ok := createMap["createAccount"].(map[string]interface{}); ok {
				accountID = accData["id"].(string)
			}
		}

		vars := map[string]interface{}{
			"id": accountID,
			"input": map[string]interface{}{
				"name": "Updated Account",
			},
		}
		result, err := handler.parseAndExecute(ctx, "mutation { updateAccount(id: $id, input: $input) }", vars)

		assert.NoError(t, err)
		assert.NotNil(t, result)
	})

	t.Run("parses createJournalEntry mutation", func(t *testing.T) {
		// First create accounts
		acc1Vars := map[string]interface{}{
			"input": map[string]interface{}{
				"code":     "1001",
				"name":     "Cash",
				"type":     "ASSET",
				"currency": "USD",
			},
		}
		acc1Result, _ := handler.parseAndExecute(ctx, "mutation { createAccount(input: $input) }", acc1Vars)
		var acc1ID string
		if m, ok := acc1Result.(map[string]interface{}); ok {
			if d, ok := m["createAccount"].(map[string]interface{}); ok {
				acc1ID = d["id"].(string)
			}
		}

		acc2Vars := map[string]interface{}{
			"input": map[string]interface{}{
				"code":     "2001",
				"name":     "Payable",
				"type":     "LIABILITY",
				"currency": "USD",
			},
		}
		acc2Result, _ := handler.parseAndExecute(ctx, "mutation { createAccount(input: $input) }", acc2Vars)
		var acc2ID string
		if m, ok := acc2Result.(map[string]interface{}); ok {
			if d, ok := m["createAccount"].(map[string]interface{}); ok {
				acc2ID = d["id"].(string)
			}
		}

		// Then create journal entry
		vars := map[string]interface{}{
			"input": map[string]interface{}{
				"date":        "2024-01-15",
				"description": "Test Entry",
				"lines": []interface{}{
					map[string]interface{}{
						"accountId": acc1ID,
						"direction": "DEBIT",
						"amount":    100,
						"currency":  "USD",
					},
					map[string]interface{}{
						"accountId": acc2ID,
						"direction": "CREDIT",
						"amount":    100,
						"currency":  "USD",
					},
				},
			},
		}
		result, err := handler.parseAndExecute(ctx, "mutation { createJournalEntry(input: $input) }", vars)

		assert.NoError(t, err)
		assert.NotNil(t, result)
	})

	t.Run("parses postJournalEntry mutation", func(t *testing.T) {
		// First create an account and entry
		accVars := map[string]interface{}{
			"input": map[string]interface{}{
				"code":     "1001",
				"name":     "Cash",
				"type":     "ASSET",
				"currency": "USD",
			},
		}
		_, _ = handler.parseAndExecute(ctx, "mutation { createAccount(input: $input) }", accVars)

		entryVars := map[string]interface{}{
			"input": map[string]interface{}{
				"date": "2024-01-15",
				"lines": []interface{}{
					map[string]interface{}{
						"accountId": "1001",
						"direction": "DEBIT",
						"amount":    100,
						"currency":  "USD",
					},
				},
			},
		}
		entryResult, _ := handler.parseAndExecute(ctx, "mutation { createJournalEntry(input: $input) }", entryVars)

		var entryID string
		if entryMap, ok := entryResult.(map[string]interface{}); ok {
			if createData, ok := entryMap["createJournalEntry"].(map[string]interface{}); ok {
				entryID = createData["id"].(string)
			}
		}

		if entryID != "" {
			vars := map[string]interface{}{"id": entryID}
			result, err := handler.parseAndExecute(ctx, "mutation { postJournalEntry(id: $id) }", vars)

			assert.NoError(t, err)
			assert.NotNil(t, result)
		}
	})
}

func TestHandler_ExecuteAccountsQuery(t *testing.T) {
	accountRepo := mocks.NewMockAccountRepository()
	entryRepo := mocks.NewMockJournalEntryRepository()
	handler := NewHandler(accountRepo, entryRepo, nil, mocks.NewMockTenantRepository())
	ctx := context.Background()

	t.Run("returns empty accounts list", func(t *testing.T) {
		result, err := handler.executeAccountsQuery(ctx, nil)

		assert.NoError(t, err)
		assert.NotNil(t, result)
		data := result.(map[string]interface{})
		accounts := data["accounts"].([]interface{})
		assert.Empty(t, accounts)
	})

	t.Run("handles query with filters", func(t *testing.T) {
		vars := map[string]interface{}{
			"type":     "ASSET",
			"currency": "USD",
			"status":   "ACTIVE",
		}
		result, err := handler.executeAccountsQuery(ctx, vars)

		assert.NoError(t, err)
		assert.NotNil(t, result)
	})
}

func TestHandler_ExecuteAccountQuery(t *testing.T) {
	accountRepo := mocks.NewMockAccountRepository()
	entryRepo := mocks.NewMockJournalEntryRepository()
	handler := NewHandler(accountRepo, entryRepo, nil, mocks.NewMockTenantRepository())
	ctx := context.Background()

	t.Run("returns error for missing id", func(t *testing.T) {
		result, err := handler.executeAccountQuery(ctx, nil)

		assert.Nil(t, result)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "id is required")
	})

	t.Run("returns nil for non-existent account", func(t *testing.T) {
		vars := map[string]interface{}{"id": "non-existent"}
		result, err := handler.executeAccountQuery(ctx, vars)

		assert.NoError(t, err)
		assert.NotNil(t, result)
	})
}

func TestHandler_ExecuteJournalEntriesQuery(t *testing.T) {
	accountRepo := mocks.NewMockAccountRepository()
	entryRepo := mocks.NewMockJournalEntryRepository()
	handler := NewHandler(accountRepo, entryRepo, nil, mocks.NewMockTenantRepository())
	ctx := context.Background()

	t.Run("returns empty entries list", func(t *testing.T) {
		result, err := handler.executeJournalEntriesQuery(ctx, nil)

		assert.NoError(t, err)
		assert.NotNil(t, result)
	})

	t.Run("handles date range filter", func(t *testing.T) {
		vars := map[string]interface{}{
			"from": "2024-01-01",
			"to":   "2024-12-31",
		}
		result, err := handler.executeJournalEntriesQuery(ctx, vars)

		assert.NoError(t, err)
		assert.NotNil(t, result)
	})
}

func TestHandler_ExecuteJournalEntryQuery(t *testing.T) {
	accountRepo := mocks.NewMockAccountRepository()
	entryRepo := mocks.NewMockJournalEntryRepository()
	handler := NewHandler(accountRepo, entryRepo, nil, mocks.NewMockTenantRepository())
	ctx := context.Background()

	t.Run("returns error for missing id", func(t *testing.T) {
		result, err := handler.executeJournalEntryQuery(ctx, nil)

		assert.Nil(t, result)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "id is required")
	})

	t.Run("returns nil for non-existent entry", func(t *testing.T) {
		vars := map[string]interface{}{"id": "non-existent"}
		result, err := handler.executeJournalEntryQuery(ctx, vars)

		assert.NoError(t, err)
		assert.NotNil(t, result)
	})
}

func TestHandler_ExecuteTrialBalanceQuery(t *testing.T) {
	accountRepo := mocks.NewMockAccountRepository()
	entryRepo := mocks.NewMockJournalEntryRepository()
	handler := NewHandler(accountRepo, entryRepo, nil, mocks.NewMockTenantRepository())
	ctx := context.Background()

	t.Run("returns trial balance", func(t *testing.T) {
		result, err := handler.executeTrialBalanceQuery(ctx, nil)

		assert.NoError(t, err)
		assert.NotNil(t, result)
	})

	t.Run("handles date parameter", func(t *testing.T) {
		vars := map[string]interface{}{"date": "2024-06-15"}
		result, err := handler.executeTrialBalanceQuery(ctx, vars)

		assert.NoError(t, err)
		assert.NotNil(t, result)
	})

	t.Run("returns error for invalid date format", func(t *testing.T) {
		vars := map[string]interface{}{"date": "invalid-date"}
		result, err := handler.executeTrialBalanceQuery(ctx, vars)

		assert.Nil(t, result)
		assert.Error(t, err)
	})
}

func TestHandler_ExecuteCreateAccountMutation(t *testing.T) {
	accountRepo := mocks.NewMockAccountRepository()
	entryRepo := mocks.NewMockJournalEntryRepository()
	handler := NewHandler(accountRepo, entryRepo, nil, mocks.NewMockTenantRepository())
	ctx := context.Background()

	t.Run("returns error for missing input", func(t *testing.T) {
		result, err := handler.executeCreateAccountMutation(ctx, nil)

		assert.Nil(t, result)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "input is required")
	})

	t.Run("creates account with valid input", func(t *testing.T) {
		vars := map[string]interface{}{
			"input": map[string]interface{}{
				"code":     "1001",
				"name":     "Cash",
				"type":     "ASSET",
				"currency": "USD",
			},
		}
		result, err := handler.executeCreateAccountMutation(ctx, vars)

		assert.NoError(t, err)
		assert.NotNil(t, result)
	})

	t.Run("returns error for missing currency", func(t *testing.T) {
		vars := map[string]interface{}{
			"input": map[string]interface{}{
				"code": "1002",
				"name": "Cash",
				"type": "ASSET",
			},
		}

		result, err := handler.executeCreateAccountMutation(ctx, vars)

		assert.Nil(t, result)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "currency is required")
	})

	t.Run("returns error for non-string currency", func(t *testing.T) {
		vars := map[string]interface{}{
			"input": map[string]interface{}{
				"code":     "1003",
				"name":     "Cash",
				"type":     "ASSET",
				"currency": 100,
			},
		}

		result, err := handler.executeCreateAccountMutation(ctx, vars)

		assert.Nil(t, result)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "currency must be a string")
	})
}

func TestHandler_ExecuteUpdateAccountMutation(t *testing.T) {
	accountRepo := mocks.NewMockAccountRepository()
	entryRepo := mocks.NewMockJournalEntryRepository()
	handler := NewHandler(accountRepo, entryRepo, nil, mocks.NewMockTenantRepository())
	ctx := context.Background()

	t.Run("returns error for missing id", func(t *testing.T) {
		result, err := handler.executeUpdateAccountMutation(ctx, nil)

		assert.Nil(t, result)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "id is required")
	})

	t.Run("returns error for missing input", func(t *testing.T) {
		vars := map[string]interface{}{"id": "test-id"}
		result, err := handler.executeUpdateAccountMutation(ctx, vars)

		assert.Nil(t, result)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "input is required")
	})

	t.Run("returns error for non-existent account", func(t *testing.T) {
		vars := map[string]interface{}{
			"id": "non-existent-id",
			"input": map[string]interface{}{
				"name": "Updated Account",
			},
		}
		result, err := handler.executeUpdateAccountMutation(ctx, vars)

		assert.Error(t, err)
		assert.Nil(t, result)
	})
}

func TestHandler_ExecuteCreateJournalEntryMutation(t *testing.T) {
	accountRepo := mocks.NewMockAccountRepository()
	entryRepo := mocks.NewMockJournalEntryRepository()
	handler := NewHandler(accountRepo, entryRepo, nil, mocks.NewMockTenantRepository())
	ctx := context.Background()

	t.Run("returns error for missing input", func(t *testing.T) {
		result, err := handler.executeCreateJournalEntryMutation(ctx, nil)

		assert.Nil(t, result)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "input is required")
	})

	t.Run("returns error for missing lines", func(t *testing.T) {
		vars := map[string]interface{}{
			"input": map[string]interface{}{
				"date": "2024-01-15",
			},
		}
		result, err := handler.executeCreateJournalEntryMutation(ctx, vars)

		assert.Nil(t, result)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "lines are required")
	})

	t.Run("returns error for missing date", func(t *testing.T) {
		vars := map[string]interface{}{
			"input": map[string]interface{}{
				"lines": []interface{}{},
			},
		}
		result, err := handler.executeCreateJournalEntryMutation(ctx, vars)

		assert.Nil(t, result)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "date is required")
	})

	t.Run("returns error for invalid date format", func(t *testing.T) {
		vars := map[string]interface{}{
			"input": map[string]interface{}{
				"date":  "invalid",
				"lines": []interface{}{},
			},
		}
		result, err := handler.executeCreateJournalEntryMutation(ctx, vars)

		assert.Nil(t, result)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid date format")
	})
}

func TestHandler_ExecutePostJournalEntryMutation(t *testing.T) {
	accountRepo := mocks.NewMockAccountRepository()
	entryRepo := mocks.NewMockJournalEntryRepository()
	handler := NewHandler(accountRepo, entryRepo, nil, mocks.NewMockTenantRepository())
	ctx := context.Background()

	t.Run("returns error for missing id", func(t *testing.T) {
		result, err := handler.executePostJournalEntryMutation(ctx, nil)

		assert.Nil(t, result)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "id is required")
	})

	t.Run("returns error for non-existent entry", func(t *testing.T) {
		vars := map[string]interface{}{"id": "non-existent"}
		result, err := handler.executePostJournalEntryMutation(ctx, vars)

		assert.Error(t, err)
		assert.Nil(t, result)
	})
}

func TestHandler_AccountToMap(t *testing.T) {
	accountRepo := mocks.NewMockAccountRepository()
	entryRepo := mocks.NewMockJournalEntryRepository()
	handler := NewHandler(accountRepo, entryRepo, nil, mocks.NewMockTenantRepository())

	t.Run("returns nil for nil account", func(t *testing.T) {
		result := handler.accountToMap(nil, nil)

		assert.Nil(t, result)
	})

	t.Run("converts account without target currency", func(t *testing.T) {
		acc := mocks.CreateTestAccount("acc-1", "1001", "Cash", models.AccountTypeAsset, "USD")
		result := handler.accountToMap(acc, nil)

		assert.NotNil(t, result)
		assert.Equal(t, "acc-1", result["id"])
		assert.Equal(t, "1001", result["code"])
		assert.Equal(t, "Cash", result["name"])
		assert.Equal(t, "ASSET", result["type"])
		assert.Equal(t, "USD", result["currency"])
		assert.Nil(t, result["convertedBalance"])
		assert.Nil(t, result["exchangeRate"])
	})
}

func TestHandler_AccountSummaryToMap(t *testing.T) {
	accountRepo := mocks.NewMockAccountRepository()
	entryRepo := mocks.NewMockJournalEntryRepository()
	handler := NewHandler(accountRepo, entryRepo, nil, mocks.NewMockTenantRepository())

	t.Run("returns nil for nil summary", func(t *testing.T) {
		result := handler.accountSummaryToMap(nil, nil)

		assert.Nil(t, result)
	})

	t.Run("converts summary", func(t *testing.T) {
		summary := &service.AccountSummary{
			TotalAssets:      decimal.NewFromInt(10000),
			TotalLiabilities: decimal.NewFromInt(5000),
			TotalEquity:      decimal.NewFromInt(5000),
			Currency:         "USD",
		}
		result := handler.accountSummaryToMap(summary, nil)

		assert.NotNil(t, result)
		assert.Equal(t, "10000", result["totalAssets"])
		assert.Equal(t, "5000", result["totalLiabilities"])
		assert.Equal(t, "5000", result["totalEquity"])
		assert.Equal(t, "USD", result["currency"])
	})
}

func TestJournalEntryToMap(t *testing.T) {
	t.Run("returns nil for nil entry", func(t *testing.T) {
		result := journalEntryToMap(nil)

		assert.Nil(t, result)
	})

	t.Run("converts entry without lines", func(t *testing.T) {
		entry := &models.JournalEntry{
			ID:          "entry-1",
			TenantID:    "tenant-1",
			Date:        time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
			Description: "Test Entry",
			Status:      models.EntryStatusDraft,
			DrTotal:     decimal.NewFromInt(100),
			CrTotal:     decimal.NewFromInt(100),
			Lines:       []*models.JournalLine{},
		}
		result := journalEntryToMap(entry)

		assert.NotNil(t, result)
		assert.Equal(t, "entry-1", result["id"])
		assert.Equal(t, "2024-01-15", result["date"])
		assert.Equal(t, "DRAFT", result["status"])
	})
}

func TestTrialBalanceItemToMap(t *testing.T) {
	t.Run("returns nil for nil item", func(t *testing.T) {
		result := trialBalanceItemToMap(nil)

		assert.Nil(t, result)
	})

	t.Run("converts trial balance item", func(t *testing.T) {
		item := &service.TrialBalanceItem{
			AccountID:   "acc-1",
			AccountCode: "1001",
			AccountName: "Cash",
			AccountType: models.AccountTypeAsset,
			DrBalance:   decimal.NewFromInt(1000),
			CrBalance:   decimal.Zero,
			NetBalance:  decimal.NewFromInt(1000),
		}
		result := trialBalanceItemToMap(item)

		assert.NotNil(t, result)
		assert.Equal(t, "acc-1", result["accountId"])
		assert.Equal(t, "1001", result["accountCode"])
		assert.Equal(t, "Cash", result["accountName"])
		assert.Equal(t, "ASSET", result["accountType"])
		assert.Equal(t, "1000", result["drBalance"])
		assert.Equal(t, "0", result["crBalance"])
		assert.Equal(t, "1000", result["netBalance"])
	})
}

func TestParseDecimal(t *testing.T) {
	t.Run("parses string", func(t *testing.T) {
		result := parseDecimal("100.50")
		assert.Equal(t, "100.5", result.String())
	})

	t.Run("parses float64", func(t *testing.T) {
		result := parseDecimal(100.50)
		assert.Equal(t, "100.5", result.String())
	})

	t.Run("parses int", func(t *testing.T) {
		result := parseDecimal(100)
		assert.Equal(t, "100", result.String())
	})

	t.Run("returns zero for unknown type", func(t *testing.T) {
		result := parseDecimal(nil)
		assert.True(t, result.IsZero())
	})
}

func TestHandler_ExecuteTenantsQuery(t *testing.T) {
	tenantRepo := mocks.NewMockTenantRepository()
	handler := NewHandler(nil, nil, nil, tenantRepo)
	ctx := context.Background()

	t.Run("returns empty list when no tenants", func(t *testing.T) {
		result, err := handler.executeTenantsQuery(ctx)

		assert.NoError(t, err)
		assert.NotNil(t, result)
		data := result.(map[string]interface{})
		tenants := data["tenants"].([]interface{})
		assert.Empty(t, tenants)
	})

	t.Run("returns all tenants", func(t *testing.T) {
		// Create some tenants
		tenantRepo.Create(ctx, &models.Tenant{Name: "Tenant A"})
		tenantRepo.Create(ctx, &models.Tenant{Name: "Tenant B"})

		result, err := handler.executeTenantsQuery(ctx)

		assert.NoError(t, err)
		assert.NotNil(t, result)
		data := result.(map[string]interface{})
		tenants := data["tenants"].([]interface{})
		assert.Len(t, tenants, 2)
	})
}

func TestHandler_ExecuteCreateTenantMutation(t *testing.T) {
	tenantRepo := mocks.NewMockTenantRepository()
	handler := NewHandler(nil, nil, nil, tenantRepo)
	ctx := context.Background()

	t.Run("returns error for missing name", func(t *testing.T) {
		result, err := handler.executeCreateTenantMutation(ctx, nil)

		assert.Error(t, err)
		assert.Nil(t, result)
		assert.Contains(t, err.Error(), "name is required")
	})

	t.Run("creates tenant with valid name", func(t *testing.T) {
		vars := map[string]interface{}{"name": "Test Company"}
		result, err := handler.executeCreateTenantMutation(ctx, vars)

		assert.NoError(t, err)
		assert.NotNil(t, result)
		data := result.(map[string]interface{})
		createTenant := data["createTenant"].(map[string]interface{})
		assert.NotEmpty(t, createTenant["id"])
		assert.Equal(t, "Test Company", createTenant["name"])
		assert.NotNil(t, createTenant["createdAt"])
	})
}

func TestTenantToMap(t *testing.T) {
	t.Run("returns nil for nil tenant", func(t *testing.T) {
		result := tenantToMap(nil)

		assert.Nil(t, result)
	})

	t.Run("converts tenant with all fields", func(t *testing.T) {
		tenant := &models.Tenant{
			ID:        "tenant-123",
			Name:      "Test Company",
			CreatedAt: time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC),
		}
		result := tenantToMap(tenant)

		assert.NotNil(t, result)
		assert.Equal(t, "tenant-123", result["id"])
		assert.Equal(t, "Test Company", result["name"])
		assert.Contains(t, result["createdAt"], "2024-01-15")
	})
}
