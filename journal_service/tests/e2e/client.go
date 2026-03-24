package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// E2EClient is a GraphQL HTTP client for E2E testing
type E2EClient struct {
	baseURL   string
	tenantID  string
	jwtToken  string
	apiKey    string
	jwtSecret string
	http      *http.Client
}

// NewClient creates a new E2E client
func NewClient(baseURL string) *E2EClient {
	return &E2EClient{
		baseURL: baseURL,
		http:    &http.Client{Timeout: 30 * time.Second},
	}
}

// WithJWT sets JWT authentication for the client
func (c *E2EClient) WithJWT(tenantID, jwtSecret string) *E2EClient {
	c.tenantID = tenantID
	c.jwtSecret = jwtSecret
	c.jwtToken = c.generateJWT(tenantID, jwtSecret)
	c.apiKey = ""
	return c
}

// WithAPIKey sets API key authentication for the client
func (c *E2EClient) WithAPIKey(tenantID, apiKey string) *E2EClient {
	c.tenantID = tenantID
	c.apiKey = apiKey
	c.jwtToken = ""
	c.jwtSecret = ""
	return c
}

// TenantID returns the current tenant ID
func (c *E2EClient) TenantID() string {
	return c.tenantID
}

// GraphQL sends a GraphQL request and returns the response
func (c *E2EClient) GraphQL(ctx context.Context, query string, variables map[string]interface{}) *Response {
	reqBody := GraphQLRequest{
		Query:     query,
		Variables: variables,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return &Response{Err: fmt.Errorf("failed to marshal request: %w", err)}
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/graphql", bytes.NewReader(body))
	if err != nil {
		return &Response{Err: fmt.Errorf("failed to create request: %w", err)}
	}

	req.Header.Set("Content-Type", "application/json")

	// Add authentication headers
	if c.jwtToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.jwtToken)
	}
	if c.apiKey != "" {
		req.Header.Set("X-API-Key", c.apiKey)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return &Response{Err: fmt.Errorf("failed to send request: %w", err)}
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return &Response{Err: fmt.Errorf("failed to read response: %w", err)}
	}

	var response Response
	if err := json.Unmarshal(respBody, &response); err != nil {
		return &Response{Err: fmt.Errorf("failed to unmarshal response: %w", err), StatusCode: resp.StatusCode}
	}

	response.StatusCode = resp.StatusCode
	if resp.StatusCode >= http.StatusBadRequest {
		message := firstNonEmpty(
			response.ErrorMessage(),
			strings.TrimSpace(string(respBody)),
			http.StatusText(resp.StatusCode),
		)
		return &Response{
			StatusCode: resp.StatusCode,
			Err:        fmt.Errorf("unexpected status %d: %s", resp.StatusCode, message),
		}
	}

	if response.Data == nil && len(response.Errors) == 0 {
		return &Response{
			StatusCode: resp.StatusCode,
			Err:        fmt.Errorf("missing GraphQL payload in response"),
		}
	}

	return &response
}

// generateJWT generates a test JWT token
func (c *E2EClient) generateJWT(tenantID, secret string) string {
	claims := jwt.MapClaims{
		"tenant_id": tenantID,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, _ := token.SignedString([]byte(secret))
	return tokenString
}

// GraphQLRequest represents a GraphQL request
type GraphQLRequest struct {
	Query         string                 `json:"query"`
	OperationName string                 `json:"operationName,omitempty"`
	Variables     map[string]interface{} `json:"variables,omitempty"`
}

// Response represents a GraphQL response
type Response struct {
	Data       interface{}    `json:"data,omitempty"`
	Errors     []GraphQLError `json:"errors,omitempty"`
	StatusCode int
	Err        error
}

// GraphQLError represents a GraphQL error
type GraphQLError struct {
	Message string   `json:"message"`
	Path    []string `json:"path,omitempty"`
}

// HasError returns true if there are any errors
func (r *Response) HasError() bool {
	return len(r.Errors) > 0 || r.Err != nil
}

// ErrorMessage returns the first error message
func (r *Response) ErrorMessage() string {
	if r.Err != nil {
		return r.Err.Error()
	}
	if len(r.Errors) > 0 {
		return r.Errors[0].Message
	}
	return ""
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

// CreateAccount creates a new account
func (c *E2EClient) CreateAccount(ctx context.Context, code, name, accountType, currency string) (string, error) {
	query := `
		mutation CreateAccount($input: CreateAccountInput!) {
			createAccount(input: $input) {
				id
				code
				name
				type
				currency
				balance
				status
			}
		}
	`

	variables := map[string]interface{}{
		"input": map[string]interface{}{
			"code":     code,
			"name":     name,
			"type":     accountType,
			"currency": currency,
		},
	}

	resp := c.GraphQL(ctx, query, variables)
	if resp.HasError() {
		return "", fmt.Errorf("createAccount error: %s", resp.ErrorMessage())
	}

	data := resp.Data.(map[string]interface{})
	createAccount := data["createAccount"].(map[string]interface{})
	return createAccount["id"].(string), nil
}

// GetAccount retrieves an account by ID
func (c *E2EClient) GetAccount(ctx context.Context, id string) (*Account, error) {
	query := `
		query GetAccount($id: ID!) {
			account(id: $id) {
				id
				code
				name
				type
				currency
				balance
				status
			}
		}
	`

	variables := map[string]interface{}{
		"id": id,
	}

	resp := c.GraphQL(ctx, query, variables)
	if resp.HasError() {
		return nil, fmt.Errorf("getAccount error: %s", resp.ErrorMessage())
	}

	data := resp.Data.(map[string]interface{})
	accountData := data["account"]
	if accountData == nil {
		return nil, fmt.Errorf("account not found")
	}
	return parseAccount(accountData.(map[string]interface{})), nil
}

// ListAccounts lists all accounts
func (c *E2EClient) ListAccounts(ctx context.Context) ([]*Account, error) {
	query := `
		query ListAccounts {
			accounts {
				id
				code
				name
				type
				currency
				balance
				status
			}
		}
	`

	resp := c.GraphQL(ctx, query, nil)
	if resp.HasError() {
		return nil, fmt.Errorf("listAccounts error: %s", resp.ErrorMessage())
	}

	data := resp.Data.(map[string]interface{})
	accountsData := data["accounts"].([]interface{})
	accounts := make([]*Account, len(accountsData))
	for i, a := range accountsData {
		accounts[i] = parseAccount(a.(map[string]interface{}))
	}
	return accounts, nil
}

// UpdateAccount updates an account
func (c *E2EClient) UpdateAccount(ctx context.Context, id string, name, status *string) (*Account, error) {
	query := `
		mutation UpdateAccount($id: ID!, $input: UpdateAccountInput!) {
			updateAccount(id: $id, input: $input) {
				id
				code
				name
				type
				currency
				balance
				status
			}
		}
	`

	input := map[string]interface{}{}
	if name != nil {
		input["name"] = *name
	}
	if status != nil {
		input["status"] = *status
	}

	variables := map[string]interface{}{
		"id":    id,
		"input": input,
	}

	resp := c.GraphQL(ctx, query, variables)
	if resp.HasError() {
		return nil, fmt.Errorf("updateAccount error: %s", resp.ErrorMessage())
	}

	data := resp.Data.(map[string]interface{})
	updateAccount := data["updateAccount"].(map[string]interface{})
	return parseAccount(updateAccount), nil
}

// CreateJournalEntry creates a new journal entry
func (c *E2EClient) CreateJournalEntry(ctx context.Context, date string, description string, lines []JournalLineInput) (*JournalEntry, error) {
	query := `
		mutation CreateJournalEntry($input: CreateJournalEntryInput!) {
			createJournalEntry(input: $input) {
				id
				date
				description
				status
				drTotal
				crTotal
				lines {
					id
					accountId
					direction
					amount
					currency
				}
			}
		}
	`

	variables := map[string]interface{}{
		"input": map[string]interface{}{
			"date":        date,
			"description": description,
			"lines":       lines,
		},
	}

	resp := c.GraphQL(ctx, query, variables)
	if resp.HasError() {
		return nil, fmt.Errorf("createJournalEntry error: %s", resp.ErrorMessage())
	}

	data := resp.Data.(map[string]interface{})
	entryData := data["createJournalEntry"].(map[string]interface{})
	return parseJournalEntry(entryData), nil
}

// PostJournalEntry posts a journal entry
func (c *E2EClient) PostJournalEntry(ctx context.Context, id string) (*JournalEntry, error) {
	query := `
		mutation PostJournalEntry($id: ID!) {
			postJournalEntry(id: $id) {
				id
				date
				description
				status
				drTotal
				crTotal
			}
		}
	`

	variables := map[string]interface{}{
		"id": id,
	}

	resp := c.GraphQL(ctx, query, variables)
	if resp.HasError() {
		return nil, fmt.Errorf("postJournalEntry error: %s", resp.ErrorMessage())
	}

	data := resp.Data.(map[string]interface{})
	entryData := data["postJournalEntry"].(map[string]interface{})
	return parseJournalEntry(entryData), nil
}

// GetJournalEntry retrieves a journal entry by ID
func (c *E2EClient) GetJournalEntry(ctx context.Context, id string) (*JournalEntry, error) {
	query := `
		query GetJournalEntry($id: ID!) {
			journalEntry(id: $id) {
				id
				date
				description
				status
				drTotal
				crTotal
				lines {
					id
					accountId
					direction
					amount
					currency
				}
			}
		}
	`

	variables := map[string]interface{}{
		"id": id,
	}

	resp := c.GraphQL(ctx, query, variables)
	if resp.HasError() {
		return nil, fmt.Errorf("getJournalEntry error: %s", resp.ErrorMessage())
	}

	data := resp.Data.(map[string]interface{})
	entryData := data["journalEntry"].(map[string]interface{})
	return parseJournalEntry(entryData), nil
}

// ListJournalEntries lists journal entries
func (c *E2EClient) ListJournalEntries(ctx context.Context) ([]*JournalEntry, error) {
	query := `
		query ListJournalEntries {
			journalEntries {
				id
				date
				description
				status
				drTotal
				crTotal
				lines {
					id
					accountId
					direction
					amount
					currency
				}
			}
		}
	`

	resp := c.GraphQL(ctx, query, nil)
	if resp.HasError() {
		return nil, fmt.Errorf("listJournalEntries error: %s", resp.ErrorMessage())
	}

	data := resp.Data.(map[string]interface{})
	entriesData := data["journalEntries"].([]interface{})
	entries := make([]*JournalEntry, len(entriesData))
	for i, e := range entriesData {
		entries[i] = parseJournalEntry(e.(map[string]interface{}))
	}
	return entries, nil
}

// GetTrialBalance retrieves the trial balance
func (c *E2EClient) GetTrialBalance(ctx context.Context, date string) ([]*TrialBalanceItem, error) {
	query := `
		query GetTrialBalance($date: Date!) {
			trialBalance(date: $date) {
				accountId
				accountCode
				accountName
				accountType
				drBalance
				crBalance
				netBalance
			}
		}
	`

	variables := map[string]interface{}{
		"date": date,
	}

	resp := c.GraphQL(ctx, query, variables)
	if resp.HasError() {
		return nil, fmt.Errorf("getTrialBalance error: %s", resp.ErrorMessage())
	}

	data := resp.Data.(map[string]interface{})
	itemsData := data["trialBalance"].([]interface{})
	items := make([]*TrialBalanceItem, len(itemsData))
	for i, item := range itemsData {
		items[i] = parseTrialBalanceItem(item.(map[string]interface{}))
	}
	return items, nil
}

// Helper types and parsing functions

// JournalLineInput represents input for a journal entry line
type JournalLineInput struct {
	AccountID string  `json:"accountId"`
	Direction string  `json:"direction"`
	Amount    string  `json:"amount"`
	Currency  string  `json:"currency"`
}

// Account represents an account in the system
type Account struct {
	ID       string
	Code     string
	Name     string
	Type     string
	Currency string
	Balance  string
	Status   string
}

// JournalEntry represents a journal entry
type JournalEntry struct {
	ID          string
	Date        string
	Description string
	Status      string
	DrTotal     string
	CrTotal     string
	Lines       []*JournalLine
}

// JournalLine represents a journal entry line
type JournalLine struct {
	ID        string
	AccountID string
	Direction string
	Amount    string
	Currency  string
}

// TrialBalanceItem represents a trial balance item
type TrialBalanceItem struct {
	AccountID   string
	AccountCode string
	AccountName string
	AccountType string
	DrBalance   string
	CrBalance   string
	NetBalance  string
}

// AccountSummary represents an account summary
type AccountSummary struct {
	TotalAssets      string
	TotalLiabilities string
	TotalEquity      string
	Currency         string
	ConvertedSummary *ConvertedSummary
}

// ConvertedSummary represents a converted account summary
type ConvertedSummary struct {
	TotalAssets      string
	TotalLiabilities string
	TotalEquity      string
	Currency         string
}

// GetAccountSummary retrieves the account summary
func (c *E2EClient) GetAccountSummary(ctx context.Context, targetCurrency string) (*AccountSummary, error) {
	query := `
		query GetAccountSummary($targetCurrency: String) {
			accountSummary(targetCurrency: $targetCurrency) {
				totalAssets
				totalLiabilities
				totalEquity
				currency
				convertedSummary(targetCurrency: $targetCurrency) {
					totalAssets
					totalLiabilities
					totalEquity
					currency
				}
			}
		}
	`

	variables := map[string]interface{}{
		"targetCurrency": targetCurrency,
	}

	resp := c.GraphQL(ctx, query, variables)
	if resp.HasError() {
		return nil, fmt.Errorf("getAccountSummary error: %s", resp.ErrorMessage())
	}

	data := resp.Data.(map[string]interface{})
	summaryData := data["accountSummary"].(map[string]interface{})
	return parseAccountSummary(summaryData), nil
}

func parseAccount(data map[string]interface{}) *Account {
	if data == nil {
		return nil
	}
	return &Account{
		ID:       getString(data, "id"),
		Code:     getString(data, "code"),
		Name:     getString(data, "name"),
		Type:     getString(data, "type"),
		Currency: getString(data, "currency"),
		Balance:  getString(data, "balance"),
		Status:   getString(data, "status"),
	}
}

func parseJournalEntry(data map[string]interface{}) *JournalEntry {
	if data == nil {
		return nil
	}
	entry := &JournalEntry{
		ID:          getString(data, "id"),
		Date:        getString(data, "date"),
		Description: getString(data, "description"),
		Status:      getString(data, "status"),
		DrTotal:     getString(data, "drTotal"),
		CrTotal:     getString(data, "crTotal"),
	}

	if linesData, ok := data["lines"].([]interface{}); ok {
		entry.Lines = make([]*JournalLine, len(linesData))
		for i, l := range linesData {
			lineData := l.(map[string]interface{})
			entry.Lines[i] = &JournalLine{
				ID:        getString(lineData, "id"),
				AccountID: getString(lineData, "accountId"),
				Direction: getString(lineData, "direction"),
				Amount:    getString(lineData, "amount"),
				Currency:  getString(lineData, "currency"),
			}
		}
	}

	return entry
}

func parseTrialBalanceItem(data map[string]interface{}) *TrialBalanceItem {
	if data == nil {
		return nil
	}
	return &TrialBalanceItem{
		AccountID:   getString(data, "accountId"),
		AccountCode: getString(data, "accountCode"),
		AccountName: getString(data, "accountName"),
		AccountType: getString(data, "accountType"),
		DrBalance:   getString(data, "drBalance"),
		CrBalance:   getString(data, "crBalance"),
		NetBalance:  getString(data, "netBalance"),
	}
}

func parseAccountSummary(data map[string]interface{}) *AccountSummary {
	if data == nil {
		return nil
	}
	summary := &AccountSummary{
		TotalAssets:      getString(data, "totalAssets"),
		TotalLiabilities: getString(data, "totalLiabilities"),
		TotalEquity:      getString(data, "totalEquity"),
		Currency:         getString(data, "currency"),
	}

	if convData, ok := data["convertedSummary"].(map[string]interface{}); ok && convData != nil {
		summary.ConvertedSummary = &ConvertedSummary{
			TotalAssets:      getString(convData, "totalAssets"),
			TotalLiabilities: getString(convData, "totalLiabilities"),
			TotalEquity:      getString(convData, "totalEquity"),
			Currency:         getString(convData, "currency"),
		}
	}

	return summary
}

func getString(data map[string]interface{}, key string) string {
	if v, ok := data[key].(string); ok {
		return v
	}
	return ""
}
