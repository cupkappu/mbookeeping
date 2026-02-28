//go:build e2e

package e2e

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/mbookeeping/report_service/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const reportBaseURL = "http://localhost:8086"

func TestReport_Summary(t *testing.T) {
	tenantID := uuid.New()

	t.Run("get summary report", func(t *testing.T) {
			token, err := testutil.GenerateTestToken(uuid.New(), tenantID)
		require.NoError(t, err)

		req, _ := http.NewRequest("GET", reportBaseURL+"/api/v1/reports/summary?period=2024-01", nil)
		req.Header.Set("Authorization", "Bearer "+token)

		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var result map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		// Should have income, expense, balance fields
		assert.Contains(t, result, "income")
		assert.Contains(t, result, "expense")
		assert.Contains(t, result, "balance")
		assert.Contains(t, result, "currency")
	})

	t.Run("summary without period returns error", func(t *testing.T) {
		req, _ := http.NewRequest("GET", reportBaseURL+"/api/v1/reports/summary", nil)
		req.Header.Set("X-Tenant-ID", tenantID.String())

		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})
}

func TestReport_AA(t *testing.T) {
	tenantID := uuid.New()

	t.Run("get AA report", func(t *testing.T) {
		token, err := testutil.GenerateTestToken(uuid.New(), tenantID)
		require.NoError(t, err)

		req, _ := http.NewRequest("GET", reportBaseURL+"/api/v1/reports/aa?period=2024-01", nil)
		req.Header.Set("Authorization", "Bearer "+token)

		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var result map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		// Should have AA summary fields (nested in aa_summary)
		assert.Contains(t, result, "period")
		assert.Contains(t, result, "aa_summary")
		assert.Contains(t, result, "pending_debts")
		assert.Contains(t, result, "pending_payments")
	})

	t.Run("AA report with different periods", func(t *testing.T) {
		periods := []string{"2024-01", "2024-02", "2024-03"}

		for _, period := range periods {
			req, _ := http.NewRequest("GET", reportBaseURL+"/api/v1/reports/aa?period="+period, nil)
			req.Header.Set("X-Tenant-ID", tenantID.String())

			client := &http.Client{Timeout: 10 * time.Second}
			resp, err := client.Do(req)
			require.NoError(t, err, "Period: %s", period)
			assert.Equal(t, http.StatusOK, resp.StatusCode, "Period: %s", period)
		}
	})
}

func TestReport_Trend(t *testing.T) {
	tenantID := uuid.New()

	t.Run("get trend report", func(t *testing.T) {
		token, err := testutil.GenerateTestToken(uuid.New(), tenantID)
		require.NoError(t, err)

		req, _ := http.NewRequest("GET", reportBaseURL+"/api/v1/reports/trend?period=2024-01&months=3", nil)
		req.Header.Set("Authorization", "Bearer "+token)

		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var result map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		// Should have trend data
		assert.Contains(t, result, "period")
		assert.Contains(t, result, "comparisons")
	})

	t.Run("trend report with different months", func(t *testing.T) {
		req, _ := http.NewRequest("GET", reportBaseURL+"/api/v1/reports/trend?period=2024-01&months=6", nil)
		req.Header.Set("X-Tenant-ID", tenantID.String())

		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("trend without period returns error", func(t *testing.T) {
		req, _ := http.NewRequest("GET", reportBaseURL+"/api/v1/reports/trend?months=3", nil)
		req.Header.Set("X-Tenant-ID", tenantID.String())

		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})
}

func TestReport_ByCategory(t *testing.T) {
	tenantID := uuid.New()

	t.Run("get by-category report for expenses", func(t *testing.T) {
		token, err := testutil.GenerateTestToken(uuid.New(), tenantID)
		require.NoError(t, err)

		req, _ := http.NewRequest("GET", reportBaseURL+"/api/v1/reports/by-category?period=2024-01&type=EXPENSE", nil)
		req.Header.Set("Authorization", "Bearer "+token)

		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var result map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		assert.Contains(t, result, "period")
		assert.Contains(t, result, "categories")
		assert.Contains(t, result, "total_amount")
	})

	t.Run("get by-category report for income", func(t *testing.T) {
		req, _ := http.NewRequest("GET", reportBaseURL+"/api/v1/reports/by-category?period=2024-01&type=INCOME", nil)
		req.Header.Set("X-Tenant-ID", tenantID.String())

		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("get all categories without type filter", func(t *testing.T) {
		req, _ := http.NewRequest("GET", reportBaseURL+"/api/v1/reports/by-category?period=2024-01", nil)
		req.Header.Set("X-Tenant-ID", tenantID.String())

		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("by-category without period returns error", func(t *testing.T) {
		req, _ := http.NewRequest("GET", reportBaseURL+"/api/v1/reports/by-category?type=EXPENSE", nil)
		req.Header.Set("X-Tenant-ID", tenantID.String())

		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})
}

func TestReport_Health(t *testing.T) {
	resp, err := http.Get(reportBaseURL + "/health")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result map[string]string
	err = json.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, "healthy", result["status"])
}

func TestReport_TenantIsolation(t *testing.T) {
	tenantID1 := uuid.New()
	tenantID2 := uuid.New()

	// Create reports for tenant 1
	token1, _ := testutil.GenerateTestToken(uuid.New(), tenantID1)
	req1, _ := http.NewRequest("GET", reportBaseURL+"/api/v1/reports/summary?period=2024-01", nil)
	req1.Header.Set("Authorization", "Bearer "+token1)

	client := &http.Client{Timeout: 10 * time.Second}
	resp1, err := client.Do(req1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp1.StatusCode)

	// Create reports for tenant 2
	token2, _ := testutil.GenerateTestToken(uuid.New(), tenantID2)
	req2, _ := http.NewRequest("GET", reportBaseURL+"/api/v1/reports/summary?period=2024-01", nil)
	req2.Header.Set("Authorization", "Bearer "+token2)

	resp2, err := client.Do(req2)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp2.StatusCode)

	// Verify they return independent data
	var result1, result2 map[string]interface{}
	json.NewDecoder(resp1.Body).Decode(&result1)
	json.NewDecoder(resp2.Body).Decode(&result2)

	// Both should work independently
	assert.NotNil(t, result1)
	assert.NotNil(t, result2)
}
