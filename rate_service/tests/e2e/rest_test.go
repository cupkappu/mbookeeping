package e2e

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestRESTHealthCheck tests the health check endpoint
func TestRESTHealthCheck(t *testing.T) {
	// Skip if server not running
	skipIfServerNotRunning(t)

	// TC-001: Health check endpoint
	t.Run("TC-001_HealthCheck", func(t *testing.T) {
		resp, body := makeRESTRequest(t, http.MethodGet, defaultHTTPURL+"/health", nil)

		assert.Equal(t, http.StatusOK, resp.StatusCode, "expected status 200")

		var healthResp HealthResponse
		err := json.Unmarshal(body, &healthResp)
		require.NoError(t, err, "failed to unmarshal health response")

		assert.Equal(t, "healthy", healthResp.Status, "expected status 'healthy'")
		assert.NotEmpty(t, healthResp.Timestamp, "timestamp should not be empty")
	})
}

// TestRESTRateQuery tests the rate query endpoints
func TestRESTRateQuery(t *testing.T) {
	// Skip if server not running
	skipIfServerNotRunning(t)

	// TC-003: Direct rate query
	t.Run("TC-003_DirectRateQuery", func(t *testing.T) {
		resp, body := makeRESTRequest(t, http.MethodGet, defaultHTTPURL+"/v1/rate/BTC/USDT", nil)

		assert.Equal(t, http.StatusOK, resp.StatusCode, "expected status 200")

		var rateResp RateResponse
		err := json.Unmarshal(body, &rateResp)
		require.NoError(t, err, "failed to unmarshal rate response")

		assertRateContainsPair(t, &rateResp, "BTC", "USDT")
		assertRateEqual(t, 45000.0, rateResp.Value, 0.01, "BTC/USDT rate should be 45000")
		assert.NotEmpty(t, rateResp.Source, "source should not be empty")
	})

	// TC-004: Non-existent pair
	t.Run("TC-004_NonExistentPair", func(t *testing.T) {
		resp, _ := makeRESTRequest(t, http.MethodGet, defaultHTTPURL+"/v1/rate/XYZ/ABC", nil)

		assert.Equal(t, http.StatusNotFound, resp.StatusCode, "expected status 404")
	})

	// TC-005: Batch rate query
	t.Run("TC-005_BatchRateQuery", func(t *testing.T) {
		batchReq := map[string]interface{}{
			"pairs": [][]string{
				{"BTC", "USDT"},
				{"ETH", "USDT"},
				{"SOL", "USDT"},
			},
		}

		resp, body := makeRESTRequest(t, http.MethodPost, defaultHTTPURL+"/v1/rates", batchReq)

		assert.Equal(t, http.StatusOK, resp.StatusCode, "expected status 200")

		var batchResp BatchRateResponse
		err := json.Unmarshal(body, &batchResp)
		require.NoError(t, err, "failed to unmarshal batch response")

		assert.Len(t, batchResp.Rates, 3, "expected 3 rates")

		// Build a map of expected pairs for easy lookup
		expectedPairs := map[string]bool{
			"BTC/USDT": true,
			"ETH/USDT": true,
			"SOL/USDT": true,
		}

		// Check that all expected pairs are present (order may vary due to concurrent processing)
		for _, rate := range batchResp.Rates {
			pairKey := rate.Base + "/" + rate.Quote
			assert.True(t, expectedPairs[pairKey], "unexpected pair: %s", pairKey)
			delete(expectedPairs, pairKey)
		}
		assert.Empty(t, expectedPairs, "missing expected pairs")
	})

	// TC-006: Get supported pairs
	t.Run("TC-006_SupportedPairs", func(t *testing.T) {
		resp, body := makeRESTRequest(t, http.MethodGet, defaultHTTPURL+"/v1/pairs", nil)

		assert.Equal(t, http.StatusOK, resp.StatusCode, "expected status 200")

		var pairsResp PairsResponse
		err := json.Unmarshal(body, &pairsResp)
		require.NoError(t, err, "failed to unmarshal pairs response")

		assert.Equal(t, 4, pairsResp.Count, "expected 4 pairs")
		assert.Contains(t, pairsResp.Pairs, "BTC/USDT")
		assert.Contains(t, pairsResp.Pairs, "ETH/USDT")
		assert.Contains(t, pairsResp.Pairs, "SOL/USDT")
		assert.Contains(t, pairsResp.Pairs, "BTC/ETH")
	})
}

// TestRESTConversion tests the currency conversion endpoint
func TestRESTConversion(t *testing.T) {
	// Skip if server not running
	skipIfServerNotRunning(t)

	// TC-007: Simple conversion
	t.Run("TC-007_SimpleConversion", func(t *testing.T) {
		convReq := map[string]interface{}{
			"from":   "BTC",
			"to":     "USDT",
			"amount": 1.0,
		}

		resp, body := makeRESTRequest(t, http.MethodPost, defaultHTTPURL+"/v1/convert", convReq)

		assert.Equal(t, http.StatusOK, resp.StatusCode, "expected status 200")

		var convResp ConvertResponse
		err := json.Unmarshal(body, &convResp)
		require.NoError(t, err, "failed to unmarshal convert response")

		assert.Equal(t, "BTC", convResp.From)
		assert.Equal(t, "USDT", convResp.To)
		assert.Equal(t, 1.0, convResp.Amount)
		assertRateEqual(t, 45000.0, convResp.Converted, 0.01, "converted amount should be 45000")
		assertRateEqual(t, 45000.0, convResp.Rate, 0.01, "rate should be 45000")
	})

	// TC-008: Reverse conversion
	t.Run("TC-008_ReverseConversion", func(t *testing.T) {
		convReq := map[string]interface{}{
			"from":   "USDT",
			"to":     "BTC",
			"amount": 45000.0,
		}

		resp, body := makeRESTRequest(t, http.MethodPost, defaultHTTPURL+"/v1/convert", convReq)

		assert.Equal(t, http.StatusOK, resp.StatusCode, "expected status 200")

		var convResp ConvertResponse
		err := json.Unmarshal(body, &convResp)
		require.NoError(t, err, "failed to unmarshal convert response")

		assertRateEqual(t, 1.0, convResp.Converted, 0.01, "converted amount should be 1.0")
	})

	// TC-009: Same currency conversion
	t.Run("TC-009_SameCurrencyConversion", func(t *testing.T) {
		convReq := map[string]interface{}{
			"from":   "BTC",
			"to":     "BTC",
			"amount": 100.0,
		}

		resp, body := makeRESTRequest(t, http.MethodPost, defaultHTTPURL+"/v1/convert", convReq)

		assert.Equal(t, http.StatusOK, resp.StatusCode, "expected status 200")

		var convResp ConvertResponse
		err := json.Unmarshal(body, &convResp)
		require.NoError(t, err, "failed to unmarshal convert response")

		assert.Equal(t, 100.0, convResp.Converted, "converted amount should equal original amount")
	})

	// TC-020: Zero amount conversion
	t.Run("TC-020_ZeroAmountConversion", func(t *testing.T) {
		convReq := map[string]interface{}{
			"from":   "BTC",
			"to":     "USDT",
			"amount": 0,
		}

		resp, _ := makeRESTRequest(t, http.MethodPost, defaultHTTPURL+"/v1/convert", convReq)

		assert.Equal(t, http.StatusBadRequest, resp.StatusCode, "expected status 400")
	})

	// TC-021: Large amount conversion
	t.Run("TC-021_LargeAmountConversion", func(t *testing.T) {
		convReq := map[string]interface{}{
			"from":   "BTC",
			"to":     "USDT",
			"amount": 1000000.0,
		}

		resp, body := makeRESTRequest(t, http.MethodPost, defaultHTTPURL+"/v1/convert", convReq)

		assert.Equal(t, http.StatusOK, resp.StatusCode, "expected status 200")

		var convResp ConvertResponse
		err := json.Unmarshal(body, &convResp)
		require.NoError(t, err, "failed to unmarshal convert response")

		assertRateEqual(t, 45000000000.0, convResp.Converted, 1.0, "converted amount should be 45000000000")
	})

	// TC-022: Invalid request format
	t.Run("TC-022_InvalidRequestFormat", func(t *testing.T) {
		resp, _ := makeRESTRequest(t, http.MethodGet, defaultHTTPURL+"/v1/rate/BTC", nil)

		assert.True(t, resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusBadRequest,
			"expected status 404 or 400", resp.StatusCode)
	})
}

// TestRESTServerStart tests server startup verification
func TestRESTServerStart(t *testing.T) {
	// TC-001: Server start verification
	t.Run("TC-001_ServerStartVerification", func(t *testing.T) {
		// Try to start the server
		setupTestEnvironment(t)
		startServer(t)
		defer stopServer(t)

		// Verify HTTP port is listening
		assert.True(t, isPortInUse(8080), "HTTP server should be listening on port 8080")

		// Verify gRPC port is listening
		assert.True(t, isPortInUse(50051), "gRPC server should be listening on port 50051")

		// Wait a bit for initialization
		time.Sleep(1 * time.Second)

		// Verify Redis connection by making a health check
		resp, _ := makeRESTRequest(t, http.MethodGet, defaultHTTPURL+"/health", nil)
		assert.Equal(t, http.StatusOK, resp.StatusCode, "health check should succeed")
	})
}
