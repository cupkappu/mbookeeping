package e2e

import (
	"context"
	"testing"

	"rate_service/internal/service"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestGraphPathFinding tests the graph-based path finding functionality
func TestGraphPathFinding(t *testing.T) {
	setupTestEnvironment(t)

	// TC-010: Direct path rate
	t.Run("TC-010_DirectPathRate", func(t *testing.T) {
		rate, err := testSvc.GetRate(context.Background(), "BTC", "ETH")
		require.NoError(t, err, "GetRate should not fail")

		assert.Equal(t, "BTC", rate.Base)
		assert.Equal(t, "ETH", rate.Quote)
		assertRateEqual(t, 18.0, rate.Value, 0.01, "BTC/ETH rate should be 18")
	})

	// TC-011: Indirect path rate via USDT (SOL/BTC)
	t.Run("TC-011_IndirectPathRate", func(t *testing.T) {
		// SOL/BTC should be calculated via SOL/USDT * USDT/BTC
		// SOL/USDT = 100, USDT/BTC = 1/45000
		// SOL/BTC = 100/45000 = 0.002222...

		rate, err := testSvc.GetRate(context.Background(), "SOL", "BTC")
		require.NoError(t, err, "GetRate should not fail")

		assert.Equal(t, "SOL", rate.Base)
		assert.Equal(t, "BTC", rate.Quote)
		// Expected: 100 / 45000 = 0.002222...
		assertRateEqual(t, 0.002222, rate.Value, 0.0001, "SOL/BTC rate should be ~0.002222")

		// Verify: rate * 45000 ≈ 100
		expectedSOLUSDT := rate.Value * 45000.0
		assertRateEqual(t, 100.0, expectedSOLUSDT, 0.1, "verification: rate * 45000 ≈ 100")
	})

	// TC-012: Complex path (ETH/SOL via USDT)
	t.Run("TC-012_ComplexPathRate", func(t *testing.T) {
		// ETH/SOL should be calculated via ETH/USDT / SOL/USDT
		// ETH/USDT = 2500, SOL/USDT = 100
		// ETH/SOL = 2500 / 100 = 25

		rate, err := testSvc.GetRate(context.Background(), "ETH", "SOL")
		require.NoError(t, err, "GetRate should not fail")

		assert.Equal(t, "ETH", rate.Base)
		assert.Equal(t, "SOL", rate.Quote)
		assertRateEqual(t, 25.0, rate.Value, 0.01, "ETH/SOL rate should be 25")

		// Verify: rate * 100 ≈ 2500
		expectedETHUSDT := rate.Value * 100.0
		assertRateEqual(t, 2500.0, expectedETHUSDT, 0.1, "verification: rate * 100 ≈ 2500")
	})

	// Additional path tests
	t.Run("AdditionalPathTests", func(t *testing.T) {
		testCases := []struct {
			name     string
			base     string
			quote    string
			expected float64
			tolerance float64
		}{
			{"BTC/USDT", "BTC", "USDT", 45000.0, 0.01},
			{"ETH/USDT", "ETH", "USDT", 2500.0, 0.01},
			{"SOL/USDT", "SOL", "USDT", 100.0, 0.01},
			{"BTC/ETH", "BTC", "ETH", 18.0, 0.01},
			{"USDT/BTC (inverse)", "USDT", "BTC", 1.0/45000.0, 0.0000001},
			{"USDT/ETH (inverse)", "USDT", "ETH", 1.0/2500.0, 0.000001},
			{"ETH/BTC (inverse)", "ETH", "BTC", 1.0/18.0, 0.001},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				rate, err := testSvc.GetRate(context.Background(), tc.base, tc.quote)
				require.NoError(t, err, "GetRate should not fail for %s/%s", tc.base, tc.quote)

				assertRateEqual(t, tc.expected, rate.Value, tc.tolerance,
					"rate for %s/%s should be %v", tc.base, tc.quote, tc.expected)
			})
		}
	})

	// TC-018: Batch conversions
	t.Run("TC-018_BatchConversions", func(t *testing.T) {
		conversions := []service.ConversionRequest{
			{From: "BTC", To: "USDT", Amount: 1.0},
			{From: "ETH", To: "USDT", Amount: 10.0},
			{From: "SOL", To: "USDT", Amount: 100.0},
		}

		results, err := testSvc.ConvertBatch(context.Background(), conversions)
		require.NoError(t, err, "ConvertBatch should not fail")
		require.Len(t, results, 3, "should have 3 results")

		// Convert results map for easier verification
		resultMap := make(map[string]float64)
		for _, r := range results {
			key := r.From + "->" + r.To
			resultMap[key] = r.Converted
		}

		// Verify all conversions
		assertRateEqual(t, 45000.0, resultMap["BTC->USDT"], 0.01, "BTC->USDT should be 45000")
		assertRateEqual(t, 25000.0, resultMap["ETH->USDT"], 0.01, "ETH->USDT should be 25000")
		assertRateEqual(t, 10000.0, resultMap["SOL->USDT"], 0.01, "SOL->USDT should be 10000")
	})

	// TC-019: Concurrent rate queries
	t.Run("TC-019_ConcurrentRateQueries", func(t *testing.T) {
		pairs := [][2]string{
			{"BTC", "USDT"},
			{"ETH", "USDT"},
			{"SOL", "USDT"},
			{"BTC", "ETH"},
		}

		rates, err := testSvc.GetRateBatch(context.Background(), pairs)
		require.NoError(t, err, "GetRateBatch should not fail")
		require.Len(t, rates, len(pairs), "should have %d rates", len(pairs))

		// Create a map for verification (order is not guaranteed in concurrent execution)
		rateMap := make(map[string]float64)
		for _, rate := range rates {
			key := rate.Base + "/" + rate.Quote
			rateMap[key] = rate.Value
		}

		// Verify all expected pairs are present with correct values
		assertRateEqual(t, 45000.0, rateMap["BTC/USDT"], 0.01)
		assertRateEqual(t, 2500.0, rateMap["ETH/USDT"], 0.01)
		assertRateEqual(t, 100.0, rateMap["SOL/USDT"], 0.01)
		assertRateEqual(t, 18.0, rateMap["BTC/ETH"], 0.01)
	})
}

// TestGraphStructure tests the graph structure and edge additions
func TestGraphStructure(t *testing.T) {
	setupTestEnvironment(t)

	graph := testSvc.GetGraph()

	// Verify graph is properly built
	t.Run("GraphVertices", func(t *testing.T) {
		// The graph should have vertices for all currencies
		// BTC, USDT, ETH, SOL
		assert.NotNil(t, graph, "graph should not be nil")
	})

	// Test bidirectional edges
	t.Run("BidirectionalEdges", func(t *testing.T) {
		// Test BTC/USDT edge exists
		btcUsdt, err := testSvc.GetRate(context.Background(), "BTC", "USDT")
		require.NoError(t, err)
		assertRateEqual(t, 45000.0, btcUsdt.Value, 0.01)

		// Test USDT/BTC (inverse) edge exists
		usdtBtc, err := testSvc.GetRate(context.Background(), "USDT", "BTC")
		require.NoError(t, err)
		assertRateEqual(t, 1.0/45000.0, usdtBtc.Value, 0.0000001)
	})
}

// TestPathCalculationAccuracy tests the accuracy of path-based rate calculations
func TestPathCalculationAccuracy(t *testing.T) {
	setupTestEnvironment(t)

	t.Run("ThreeHopPath", func(t *testing.T) {
		// Test a 3-hop path: BTC -> ETH -> USDT -> SOL
		// BTC/ETH = 18, ETH/USDT = 2500, USDT/SOL = 0.01
		// Expected: 18 * 2500 * 0.01 = 450

		rate, err := testSvc.GetRate(context.Background(), "BTC", "SOL")
		require.NoError(t, err)

		// Verify through USDT
		// BTC/SOL = (BTC/ETH) * (ETH/USDT) * (USDT/SOL) = 18 * 2500 * 0.01 = 450
		assertRateEqual(t, 450.0, rate.Value, 0.1, "BTC/SOL rate should be ~450")
	})
}
