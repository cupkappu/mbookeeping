package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type categoryResponse struct {
	ID string `json:"id"`
}

type transactionResponse struct {
	ID     string `json:"id"`
	Type   string `json:"type"`
	Status string `json:"status"`
}

type listTransactionsResponse struct {
	Transactions []transactionResponse `json:"transactions"`
	Total        int                   `json:"total"`
}

type summaryResponse struct {
	Period     string `json:"period"`
	Income     string `json:"income"`
	Expense    string `json:"expense"`
	Balance    string `json:"balance"`
	ByCategory []struct {
		Category string `json:"category"`
		Amount   string `json:"amount"`
		Type     string `json:"type"`
	} `json:"by_category"`
}

type byCategoryResponse struct {
	Period     string `json:"period"`
	Type       string `json:"type"`
	TotalAmount string `json:"total_amount"`
	Categories []struct {
		Category string `json:"category"`
		Amount   string `json:"amount"`
		Type     string `json:"type"`
	} `json:"categories"`
}

type trendResponse struct {
	Period      string `json:"period"`
	Comparisons []struct {
		Period  string `json:"period"`
		Income  string `json:"income"`
		Expense string `json:"expense"`
		Balance string `json:"balance"`
	} `json:"comparisons"`
}

func main() {
	tenantID := uuid.New()
	userID := uuid.New()
	period := time.Now().UTC().Format("2006-01")

	token, err := generateToken(userID, tenantID, envOrDefault("JWT_SECRET", "dev-jwt-secret-for-local-development-only"))
	if err != nil {
		fail("generate token: %v", err)
	}

	fmt.Printf("1. generated JWT for tenant=%s user=%s\n", tenantID, userID)

	expenseCategoryID := createCategory("2", token, "Probe Expense", "EXPENSE")
	incomeCategoryID := createCategory("3", token, "Probe Income", "INCOME")

	expenseID := createTransaction("4", token, map[string]any{
		"type":        "EXPENSE",
		"description": "Probe expense",
		"currency":    "HKD",
		"amount":      120.0,
		"category_id": expenseCategoryID,
	})
	incomeID := createTransaction("5", token, map[string]any{
		"type":        "INCOME",
		"description": "Probe income",
		"currency":    "HKD",
		"amount":      500.0,
		"category_id": incomeCategoryID,
	})

	listed := listTransactions(token)
	assertTransactionPresent(listed, expenseID)
	assertTransactionPresent(listed, incomeID)

	expenseBefore := getTransaction(token, expenseID)
	incomeBefore := getTransaction(token, incomeID)
	if expenseBefore.Status != "PENDING" || incomeBefore.Status != "PENDING" {
		fail("unexpected initial statuses: expense=%s income=%s", expenseBefore.Status, incomeBefore.Status)
	}
	fmt.Printf("7. GET /api/v1/transactions/{id} -> expense=%s income=%s\n", expenseBefore.Status, incomeBefore.Status)

	expenseAfter := completeTransaction(token, expenseID)
	incomeAfter := completeTransaction(token, incomeID)
	if expenseAfter.Status != "COMPLETED" || incomeAfter.Status != "COMPLETED" {
		fail("unexpected completed statuses: expense=%s income=%s", expenseAfter.Status, incomeAfter.Status)
	}
	fmt.Printf("8. PUT /api/v1/transactions/{id}/complete -> expense=%s income=%s\n", expenseAfter.Status, incomeAfter.Status)

	summary := getSummary(token, period)
	byCategory := getByCategory(token, period, "EXPENSE")
	trend := getTrend(token, period, 2)
	assertEqual("summary income", summary.Income, "500")
	assertEqual("summary expense", summary.Expense, "120")
	assertEqual("summary balance", summary.Balance, "380")
	assertCategoryAmount(summary.ByCategory, "Probe Expense", "EXPENSE", "120")
	assertCategoryAmount(summary.ByCategory, "Probe Income", "INCOME", "500")
	assertEqual("by-category total", byCategory.TotalAmount, "120")
	assertCategoryAmount(byCategory.Categories, "Probe Expense", "EXPENSE", "120")
	assertTrendContainsPeriod(trend, period, "500", "120", "380")
	fmt.Printf("9. GET /api/v1/reports/summary -> income=%s expense=%s balance=%s\n", summary.Income, summary.Expense, summary.Balance)
	fmt.Printf("10. GET /api/v1/reports/by-category?type=EXPENSE -> total=%s categories=%d\n", byCategory.TotalAmount, len(byCategory.Categories))
	fmt.Printf("11. GET /api/v1/reports/trend -> comparisons=%d\n", len(trend.Comparisons))

	assertStatus("GET", "http://localhost:8085/api/v1/reports/summary?period=bad", token, http.StatusBadRequest)
	fmt.Println("12. GET /api/v1/reports/summary?period=bad -> 400")

	fmt.Printf("PASS period=%s expense_tx=%s income_tx=%s\n", period, expenseID, incomeID)
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func generateToken(userID, tenantID uuid.UUID, secret string) (string, error) {
	claims := jwt.MapClaims{
		"user_id":   userID.String(),
		"tenant_id": tenantID.String(),
		"email":     "probe@example.com",
		"exp":       time.Now().Add(24 * time.Hour).Unix(),
		"iat":       time.Now().Unix(),
		"nbf":       time.Now().Unix(),
		"iss":       "identity_service",
		"sub":       userID.String(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

func createCategory(step, token, name, categoryType string) string {
	resp := doJSON("POST", "http://localhost:8084/api/v1/categories", token, map[string]any{
		"name": name,
		"type": categoryType,
	}, http.StatusCreated)
	defer resp.Body.Close()

	var body categoryResponse
	decodeJSON(resp.Body, &body)
	if body.ID == "" {
		fail("category create returned empty id for %s", name)
	}
	fmt.Printf("%s. POST /api/v1/categories (%s) -> 201 id=%s\n", step, categoryType, body.ID)
	return body.ID
}

func createTransaction(step, token string, payload map[string]any) string {
	resp := doJSON("POST", "http://localhost:8086/api/v1/transactions", token, payload, http.StatusCreated)
	defer resp.Body.Close()

	var body transactionResponse
	decodeJSON(resp.Body, &body)
	if body.ID == "" {
		fail("transaction create returned empty id")
	}
	fmt.Printf("%s. POST /api/v1/transactions (%s) -> 201 id=%s status=%s\n", step, body.Type, body.ID, body.Status)
	return body.ID
}

func listTransactions(token string) listTransactionsResponse {
	resp := doRequest("GET", "http://localhost:8086/api/v1/transactions", token, nil, http.StatusOK)
	defer resp.Body.Close()

	var body listTransactionsResponse
	decodeJSON(resp.Body, &body)
	fmt.Printf("6. GET /api/v1/transactions -> total=%d\n", body.Total)
	return body
}

func getTransaction(token, txID string) transactionResponse {
	resp := doRequest("GET", "http://localhost:8086/api/v1/transactions/"+txID, token, nil, http.StatusOK)
	defer resp.Body.Close()

	var body transactionResponse
	decodeJSON(resp.Body, &body)
	if body.ID != txID {
		fail("transaction lookup mismatch: want=%s got=%s", txID, body.ID)
	}
	return body
}

func completeTransaction(token, txID string) transactionResponse {
	resp := doRequest("PUT", "http://localhost:8086/api/v1/transactions/"+txID+"/complete", token, nil, http.StatusOK)
	defer resp.Body.Close()

	var body transactionResponse
	decodeJSON(resp.Body, &body)
	if body.ID != txID {
		fail("transaction completion mismatch: want=%s got=%s", txID, body.ID)
	}
	return body
}

func getSummary(token, period string) summaryResponse {
	resp := doRequest("GET", "http://localhost:8085/api/v1/reports/summary?period="+period, token, nil, http.StatusOK)
	defer resp.Body.Close()

	var body summaryResponse
	decodeJSON(resp.Body, &body)
	if body.Period != period {
		fail("summary period mismatch: want=%s got=%s", period, body.Period)
	}
	return body
}

func getByCategory(token, period, reportType string) byCategoryResponse {
	resp := doRequest("GET", "http://localhost:8085/api/v1/reports/by-category?period="+period+"&type="+reportType, token, nil, http.StatusOK)
	defer resp.Body.Close()

	var body byCategoryResponse
	decodeJSON(resp.Body, &body)
	if body.Period != period {
		fail("by-category period mismatch: want=%s got=%s", period, body.Period)
	}
	return body
}

func getTrend(token, period string, months int) trendResponse {
	resp := doRequest("GET", fmt.Sprintf("http://localhost:8085/api/v1/reports/trend?period=%s&months=%d", period, months), token, nil, http.StatusOK)
	defer resp.Body.Close()

	var body trendResponse
	decodeJSON(resp.Body, &body)
	if body.Period != period {
		fail("trend period mismatch: want=%s got=%s", period, body.Period)
	}
	return body
}

func assertStatus(method, url, token string, expectedStatus int) {
	resp := doRequest(method, url, token, nil, expectedStatus)
	defer resp.Body.Close()
}

func assertTransactionPresent(body listTransactionsResponse, txID string) {
	for _, tx := range body.Transactions {
		if tx.ID == txID {
			return
		}
	}
	fail("transaction %s missing from list response", txID)
}

func assertCategoryAmount(categories []struct {
	Category string `json:"category"`
	Amount   string `json:"amount"`
	Type     string `json:"type"`
}, category, categoryType, amount string) {
	for _, item := range categories {
		if item.Category == category && item.Type == categoryType {
			assertEqual("category amount for "+category, item.Amount, amount)
			return
		}
	}
	fail("category %s (%s) missing from response", category, categoryType)
}

func assertTrendContainsPeriod(body trendResponse, period, income, expense, balance string) {
	for _, item := range body.Comparisons {
		if item.Period == period {
			assertEqual("trend income for "+period, item.Income, income)
			assertEqual("trend expense for "+period, item.Expense, expense)
			assertEqual("trend balance for "+period, item.Balance, balance)
			return
		}
	}
	fail("trend response missing period %s", period)
}

func assertEqual(label, got, want string) {
	if got != want {
		fail("%s mismatch: got=%s want=%s", label, got, want)
	}
}

func doJSON(method, url, token string, payload any, expectedStatus int) *http.Response {
	body, err := json.Marshal(payload)
	if err != nil {
		fail("marshal payload for %s %s: %v", method, url, err)
	}
	return doRequest(method, url, token, bytes.NewReader(body), expectedStatus)
}

func doRequest(method, url, token string, body io.Reader, expectedStatus int) *http.Response {
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		fail("build request %s %s: %v", method, url, err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		fail("request %s %s: %v", method, url, err)
	}
	if resp.StatusCode != expectedStatus {
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		fail("unexpected status for %s %s: got=%d want=%d body=%s", method, url, resp.StatusCode, expectedStatus, string(raw))
	}
	return resp
}

func decodeJSON(r io.Reader, target any) {
	if err := json.NewDecoder(r).Decode(target); err != nil {
		fail("decode json: %v", err)
	}
}

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
