package graphql

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/mbookeeping/journal_service/internal/models"
	"github.com/mbookeeping/journal_service/internal/repository"
	"github.com/mbookeeping/journal_service/internal/service"
	"github.com/shopspring/decimal"
)

// Handler handles GraphQL requests
type Handler struct {
	resolver *Resolver
}

// NewHandler creates a new GraphQL handler
func NewHandler(accountRepo repository.AccountRepositoryInterface, entryRepo repository.JournalEntryRepositoryInterface, rateClient *service.RateClient, tenantRepo repository.TenantRepositoryInterface) *Handler {
	accountSvc := service.NewAccountService(accountRepo)
	entrySvc := service.NewJournalEntryService(entryRepo, accountRepo)
	resolver := NewResolver(accountSvc, entrySvc, rateClient, tenantRepo)
	return &Handler{resolver: resolver}
}

// GraphQLRequest represents a GraphQL request
type GraphQLRequest struct {
	Query         string                 `json:"query"`
	OperationName string                 `json:"operationName,omitempty"`
	Variables     map[string]interface{} `json:"variables,omitempty"`
}

// GraphQLResponse represents a GraphQL response
type GraphQLResponse struct {
	Data   interface{}    `json:"data,omitempty"`
	Errors []GraphQLError `json:"errors,omitempty"`
}

// GraphQLError represents a GraphQL error
type GraphQLError struct {
	Message string   `json:"message"`
	Path    []string `json:"path,omitempty"`
}

// ServeHTTP handles GraphQL HTTP requests
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		h.writeError(w, http.StatusMethodNotAllowed, "Only POST method is allowed")
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "Failed to read request body")
		return
	}

	var req GraphQLRequest
	if err := json.Unmarshal(body, &req); err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid JSON request")
		return
	}

	ctx := r.Context()
	response := h.execute(ctx, req)
	jsonResp, err := json.Marshal(response)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, "Failed to serialize response")
		return
	}
	if _, err := w.Write(jsonResp); err != nil {
		return
	}
}

func (h *Handler) writeError(w http.ResponseWriter, status int, message string) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(GraphQLResponse{
		Errors: []GraphQLError{{Message: message}},
	})
}

func (h *Handler) execute(ctx context.Context, req GraphQLRequest) GraphQLResponse {
	// Simple query parser - in production, use a proper GraphQL parser
	result, err := h.parseAndExecute(ctx, req.Query, req.Variables)
	if err != nil {
		return GraphQLResponse{
			Errors: []GraphQLError{{Message: err.Error()}},
		}
	}
	return GraphQLResponse{Data: result}
}

func (h *Handler) parseAndExecute(ctx context.Context, query string, vars map[string]interface{}) (interface{}, error) {
	// Very basic query parsing for demonstration
	// In production, use graphql-go/graphql or gqlgen's execution engine

	// Check for tenants query FIRST (more specific than accounts)
	if contains(query, "tenants") && !contains(query, "createTenant") {
		return h.executeTenantsQuery(ctx)
	}

	// Check for createTenant mutation
	if contains(query, "createTenant") {
		return h.executeCreateTenantMutation(ctx, vars)
	}

	// Check for accountSummary query FIRST (more specific than accounts)
	if contains(query, "accountSummary") {
		return h.executeAccountSummaryQuery(ctx, vars)
	}

	// Check for accounts query
	if contains(query, "accounts(") || contains(query, "accounts {") {
		return h.executeAccountsQuery(ctx, vars)
	}

	// Check for account query
	if contains(query, "account(") {
		return h.executeAccountQuery(ctx, vars)
	}

	// Check for journalEntries query
	if contains(query, "journalEntries") {
		return h.executeJournalEntriesQuery(ctx, vars)
	}

	// Check for journalEntry query
	if contains(query, "journalEntry(") {
		return h.executeJournalEntryQuery(ctx, vars)
	}

	// Check for trialBalance query
	if contains(query, "trialBalance") {
		return h.executeTrialBalanceQuery(ctx, vars)
	}

	// Check for createAccount mutation
	if contains(query, "createAccount") {
		return h.executeCreateAccountMutation(ctx, vars)
	}

	// Check for updateAccount mutation
	if contains(query, "updateAccount") {
		return h.executeUpdateAccountMutation(ctx, vars)
	}

	// Check for createJournalEntry mutation
	if contains(query, "createJournalEntry") {
		return h.executeCreateJournalEntryMutation(ctx, vars)
	}

	// Check for postJournalEntry mutation
	if contains(query, "postJournalEntry") {
		return h.executePostJournalEntryMutation(ctx, vars)
	}

	return nil, fmt.Errorf("unsupported query/mutation")
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsSubstring(s, substr))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func (h *Handler) executeAccountsQuery(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	var filter repository.AccountFilter
	var targetCurrency *string

	if v, ok := vars["type"]; ok && v != nil {
		filter.Type = v.(string)
	}
	if v, ok := vars["currency"]; ok && v != nil {
		filter.Currency = v.(string)
	}
	if v, ok := vars["status"]; ok && v != nil {
		filter.Status = v.(string)
	}
	if v, ok := vars["targetCurrency"]; ok && v != nil {
		if str, ok := v.(string); ok && str != "" {
			targetCurrency = &str
		}
	}

	tenantID := GetTenantID(ctx)
	accounts, err := h.resolver.accountSvc.List(ctx, tenantID, filter)
	if err != nil {
		return nil, err
	}

	// Convert to map format
	result := make([]interface{}, len(accounts))
	for i, acc := range accounts {
		result[i] = h.accountToMap(acc, targetCurrency)
	}
	return map[string]interface{}{"accounts": result}, nil
}

func (h *Handler) executeAccountQuery(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	id, ok := vars["id"].(string)
	if !ok {
		return nil, fmt.Errorf("id is required")
	}

	var targetCurrency *string
	if v, ok := vars["targetCurrency"]; ok && v != nil {
		if str, ok := v.(string); ok && str != "" {
			targetCurrency = &str
		}
	}

	tenantID := GetTenantID(ctx)
	account, err := h.resolver.accountSvc.GetByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{"account": h.accountToMap(account, targetCurrency)}, nil
}

func (h *Handler) executeAccountSummaryQuery(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	var targetCurrency *string
	if v, ok := vars["targetCurrency"]; ok && v != nil {
		if str, ok := v.(string); ok && str != "" {
			targetCurrency = &str
		}
	}

	tenantID := GetTenantID(ctx)
	summary, err := h.resolver.accountSvc.GetSummary(ctx, tenantID, targetCurrency)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{"accountSummary": h.accountSummaryToMap(summary, targetCurrency)}, nil
}

func (h *Handler) executeJournalEntriesQuery(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	var filter repository.JournalEntryFilter

	if v, ok := vars["from"]; ok && v != nil {
		if t, err := time.Parse("2006-01-02", v.(string)); err == nil {
			filter.From = t
		}
	}
	if v, ok := vars["to"]; ok && v != nil {
		if t, err := time.Parse("2006-01-02", v.(string)); err == nil {
			filter.To = t
		}
	}
	if v, ok := vars["accountId"]; ok && v != nil {
		filter.AccountID = v.(string)
	}

	tenantID := GetTenantID(ctx)
	entries, err := h.resolver.journalSvc.List(ctx, tenantID, filter)
	if err != nil {
		return nil, err
	}

	result := make([]interface{}, len(entries))
	for i, entry := range entries {
		result[i] = journalEntryToMap(entry)
	}
	return map[string]interface{}{"journalEntries": result}, nil
}

func (h *Handler) executeJournalEntryQuery(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	id, ok := vars["id"].(string)
	if !ok {
		return nil, fmt.Errorf("id is required")
	}

	tenantID := GetTenantID(ctx)
	entry, err := h.resolver.journalSvc.GetByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{"journalEntry": journalEntryToMap(entry)}, nil
}

func (h *Handler) executeTrialBalanceQuery(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	var date time.Time
	if v, ok := vars["date"].(string); ok && v != "" {
		var err error
		date, err = time.Parse("2006-01-02", v)
		if err != nil {
			return nil, fmt.Errorf("invalid date format")
		}
	}

	tenantID := GetTenantID(ctx)
	items, err := h.resolver.journalSvc.GetTrialBalance(ctx, tenantID, date)
	if err != nil {
		return nil, err
	}

	result := make([]interface{}, len(items))
	for i, item := range items {
		result[i] = trialBalanceItemToMap(item)
	}
	return map[string]interface{}{"trialBalance": result}, nil
}

func (h *Handler) executeCreateAccountMutation(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	inputMap, ok := vars["input"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("input is required")
	}

	code, err := getRequiredStringField(inputMap, "code")
	if err != nil {
		return nil, err
	}
	name, err := getRequiredStringField(inputMap, "name")
	if err != nil {
		return nil, err
	}
	accountType, err := getRequiredStringField(inputMap, "type")
	if err != nil {
		return nil, err
	}
	currency, err := getRequiredStringField(inputMap, "currency")
	if err != nil {
		return nil, err
	}

	input := service.CreateAccountInput{
		Code:     code,
		Name:     name,
		Type:     models.AccountType(accountType),
		Currency: currency,
	}

	account, err := h.resolver.accountSvc.Create(ctx, GetTenantID(ctx), input)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{"createAccount": h.accountToMap(account, nil)}, nil
}

func (h *Handler) executeUpdateAccountMutation(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	id, ok := vars["id"].(string)
	if !ok {
		return nil, fmt.Errorf("id is required")
	}

	inputMap, ok := vars["input"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("input is required")
	}

	input := service.UpdateAccountInput{}
	if name, err := getOptionalStringField(inputMap, "name"); err != nil {
		return nil, err
	} else if name != nil {
		input.Name = name
	}
	if status, err := getOptionalStringField(inputMap, "status"); err != nil {
		return nil, err
	} else if status != nil {
		accountStatus := models.AccountStatus(*status)
		input.Status = &accountStatus
	}

	account, err := h.resolver.accountSvc.Update(ctx, GetTenantID(ctx), id, input)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{"updateAccount": h.accountToMap(account, nil)}, nil
}

func getRequiredStringField(input map[string]interface{}, field string) (string, error) {
	value, ok := input[field]
	if !ok || value == nil {
		return "", fmt.Errorf("%s is required", field)
	}

	text, ok := value.(string)
	if !ok {
		return "", fmt.Errorf("%s must be a string", field)
	}

	return text, nil
}

func getOptionalStringField(input map[string]interface{}, field string) (*string, error) {
	value, ok := input[field]
	if !ok || value == nil {
		return nil, nil
	}

	text, ok := value.(string)
	if !ok {
		return nil, fmt.Errorf("%s must be a string", field)
	}

	return &text, nil
}

func (h *Handler) executeCreateJournalEntryMutation(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	inputMap, ok := vars["input"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("input is required")
	}

	linesRaw, ok := inputMap["lines"].([]interface{})
	if !ok {
		return nil, fmt.Errorf("lines are required")
	}

	lines := make([]service.CreateJournalLineInput, len(linesRaw))
	for i, lineRaw := range linesRaw {
		lineMap := lineRaw.(map[string]interface{})
		lines[i] = service.CreateJournalLineInput{
			AccountID: lineMap["accountId"].(string),
			Direction: models.LineDirection(lineMap["direction"].(string)),
			Amount:    parseDecimal(lineMap["amount"]),
			Currency:  lineMap["currency"].(string),
		}
	}

	dateStr, ok := inputMap["date"].(string)
	if !ok {
		return nil, fmt.Errorf("date is required")
	}
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return nil, fmt.Errorf("invalid date format")
	}

	input := service.CreateJournalEntryInput{
		Date:  date,
		Lines: lines,
	}
	if v, ok := inputMap["description"]; ok && v != nil {
		desc := v.(string)
		input.Description = &desc
	}

	entry, err := h.resolver.journalSvc.Create(ctx, GetTenantID(ctx), input)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{"createJournalEntry": journalEntryToMap(entry)}, nil
}

func (h *Handler) executeTenantsQuery(ctx context.Context) (interface{}, error) {
	tenants, err := h.resolver.tenantRepo.List(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]interface{}, len(tenants))
	for i, tenant := range tenants {
		result[i] = tenantToMap(tenant)
	}
	return map[string]interface{}{"tenants": result}, nil
}

func (h *Handler) executeCreateTenantMutation(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	name, ok := vars["name"].(string)
	if !ok {
		return nil, fmt.Errorf("name is required")
	}

	tenant := &models.Tenant{
		ID:   GetTenantID(ctx),
		Name: name,
	}
	if err := h.resolver.tenantRepo.Create(ctx, tenant); err != nil {
		return nil, err
	}

	return map[string]interface{}{"createTenant": tenantToMap(tenant)}, nil
}

func tenantToMap(t *models.Tenant) map[string]interface{} {
	if t == nil {
		return nil
	}
	return map[string]interface{}{
		"id":        t.ID,
		"name":      t.Name,
		"createdAt": t.CreatedAt.Format(time.RFC3339),
	}
}

func (h *Handler) executePostJournalEntryMutation(ctx context.Context, vars map[string]interface{}) (interface{}, error) {
	id, ok := vars["id"].(string)
	if !ok {
		return nil, fmt.Errorf("id is required")
	}

	entry, err := h.resolver.journalSvc.Post(ctx, GetTenantID(ctx), id)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{"postJournalEntry": journalEntryToMap(entry)}, nil
}

func (h *Handler) accountToMap(a *models.Account, targetCurrency *string) map[string]interface{} {
	if a == nil {
		return nil
	}

	result := map[string]interface{}{
		"id":        a.ID,
		"tenantId":  a.TenantID,
		"code":      a.Code,
		"name":      a.Name,
		"type":      string(a.Type),
		"currency":  a.Currency,
		"balance":   a.Balance.String(),
		"status":    string(a.Status),
		"createdAt": a.CreatedAt.Format(time.RFC3339),
		"updatedAt": a.UpdatedAt.Format(time.RFC3339),
	}

	// Add converted fields if targetCurrency is provided
	if targetCurrency != nil && *targetCurrency != "" {
		convertedBalance, _ := h.resolver.ConvertedBalance(context.Background(), a, *targetCurrency)
		if convertedBalance != nil {
			result["convertedBalance"] = convertedBalance.String()
		} else {
			result["convertedBalance"] = nil
		}

		exchangeRate, _ := h.resolver.ExchangeRate(context.Background(), a, *targetCurrency)
		if exchangeRate != nil {
			result["exchangeRate"] = exchangeRate.String()
		} else {
			result["exchangeRate"] = nil
		}
	} else {
		result["convertedBalance"] = nil
		result["exchangeRate"] = nil
	}

	return result
}

func (h *Handler) accountSummaryToMap(summary *service.AccountSummary, targetCurrency *string) map[string]interface{} {
	if summary == nil {
		return nil
	}

	result := map[string]interface{}{
		"totalAssets":      summary.TotalAssets.String(),
		"totalLiabilities": summary.TotalLiabilities.String(),
		"totalEquity":      summary.TotalEquity.String(),
		"currency":         summary.Currency,
	}

	// Add convertedSummary if targetCurrency is provided
	if targetCurrency != nil && *targetCurrency != "" {
		converted, _ := h.resolver.ConvertedSummary(context.Background(), summary, *targetCurrency)
		if converted != nil {
			result["convertedSummary"] = map[string]interface{}{
				"totalAssets":      converted.TotalAssets.String(),
				"totalLiabilities": converted.TotalLiabilities.String(),
				"totalEquity":      converted.TotalEquity.String(),
				"currency":         converted.Currency,
			}
		} else {
			result["convertedSummary"] = nil
		}
	} else {
		result["convertedSummary"] = nil
	}

	return result
}

func journalEntryToMap(e *models.JournalEntry) map[string]interface{} {
	if e == nil {
		return nil
	}

	lines := make([]interface{}, len(e.Lines))
	for i, line := range e.Lines {
		lines[i] = map[string]interface{}{
			"id":        line.ID,
			"entryId":   line.EntryID,
			"accountId": line.AccountID,
			"direction": string(line.Direction),
			"amount":    line.Amount.String(),
			"currency":  line.Currency,
			"createdAt": line.CreatedAt.Format(time.RFC3339),
		}
	}

	return map[string]interface{}{
		"id":          e.ID,
		"tenantId":    e.TenantID,
		"date":        e.Date.Format("2006-01-02"),
		"description": e.Description,
		"status":      string(e.Status),
		"lines":       lines,
		"drTotal":     e.DrTotal.String(),
		"crTotal":     e.CrTotal.String(),
		"createdAt":   e.CreatedAt.Format(time.RFC3339),
		"updatedAt":   e.UpdatedAt.Format(time.RFC3339),
	}
}

func trialBalanceItemToMap(item *service.TrialBalanceItem) map[string]interface{} {
	if item == nil {
		return nil
	}
	return map[string]interface{}{
		"accountId":   item.AccountID,
		"accountCode": item.AccountCode,
		"accountName": item.AccountName,
		"accountType": string(item.AccountType),
		"drBalance":   item.DrBalance.String(),
		"crBalance":   item.CrBalance.String(),
		"netBalance":  item.NetBalance.String(),
	}
}

func parseDecimal(v interface{}) decimal.Decimal {
	switch val := v.(type) {
	case string:
		d, _ := decimal.NewFromString(val)
		return d
	case float64:
		return decimal.NewFromFloat(val)
	case int:
		return decimal.NewFromInt(int64(val))
	default:
		return decimal.Zero
	}
}
