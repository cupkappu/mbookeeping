package e2e

import (
	"context"
	"testing"

	"rate_service/api/proto/rate"
	"rate_service/internal/api/grpchandler"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// gRPC client for testing
type grpcClient struct {
	conn   *grpc.ClientConn
	client rate.RateServiceClient
}

func newGRPCClient(t *testing.T) *grpcClient {
	conn, err := grpc.NewClient(defaultGRPCAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	require.NoError(t, err, "failed to connect to gRPC server")

	return &grpcClient{
		conn:   conn,
		client: rate.NewRateServiceClient(conn),
	}
}

func (c *grpcClient) close() {
	c.conn.Close()
}

// TestGRPCGetRate tests the gRPC GetRate method
func TestGRPCGetRate(t *testing.T) {
	// Skip if server not running
	skipIfServerNotRunning(t)

	client := newGRPCClient(t)
	defer client.close()

	// TC-015: gRPC GetRate
	t.Run("TC-015_GRPCGetRate", func(t *testing.T) {
		resp, err := client.client.GetRate(context.Background(), &rate.GetRateRequest{
			Base:  "BTC",
			Quote: "USDT",
		})
		require.NoError(t, err, "GetRate should not fail")

		assert.Equal(t, "BTC", resp.Base, "base should be BTC")
		assert.Equal(t, "USDT", resp.Quote, "quote should be USDT")
		assertRateEqual(t, 45000.0, resp.Value, 0.01, "BTC/USDT rate should be 45000")
		assert.NotEmpty(t, resp.Source, "source should not be empty")
	})

	// Test with ETH/USDT
	t.Run("TC-015_GRPCGetRate_ETH_USDT", func(t *testing.T) {
		resp, err := client.client.GetRate(context.Background(), &rate.GetRateRequest{
			Base:  "ETH",
			Quote: "USDT",
		})
		require.NoError(t, err, "GetRate should not fail")

		assert.Equal(t, "ETH", resp.Base)
		assert.Equal(t, "USDT", resp.Quote)
		assertRateEqual(t, 2500.0, resp.Value, 0.01, "ETH/USDT rate should be 2500")
	})

	// Test non-existent pair
	t.Run("TC-015_GRPCGetRate_NonExistent", func(t *testing.T) {
		_, err := client.client.GetRate(context.Background(), &rate.GetRateRequest{
			Base:  "XYZ",
			Quote: "ABC",
		})
		assert.Error(t, err, "GetRate should fail for non-existent pair")
	})
}

// TestGRPCGetRateBatch tests the gRPC GetRateBatch method
func TestGRPCGetRateBatch(t *testing.T) {
	// Skip if server not running
	skipIfServerNotRunning(t)

	client := newGRPCClient(t)
	defer client.close()

	// TC-016: gRPC GetRateBatch
	t.Run("TC-016_GRPCGetRateBatch", func(t *testing.T) {
		resp, err := client.client.GetRateBatch(context.Background(), &rate.GetRateBatchRequest{
			Pairs: []*rate.Pair{
				{Base: "BTC", Quote: "USDT"},
				{Base: "ETH", Quote: "USDT"},
			},
		})
		require.NoError(t, err, "GetRateBatch should not fail")

		assert.Len(t, resp.Rates, 2, "expected 2 rates")

		// Check that all expected pairs are present (order may vary due to concurrent processing)
		expectedRates := map[string]float64{
			"BTC_USDT": 45000.0,
			"ETH_USDT": 2500.0,
		}
		for _, rate := range resp.Rates {
			pairKey := rate.Base + "_" + rate.Quote
			expectedRate, ok := expectedRates[pairKey]
			assert.True(t, ok, "unexpected pair: %s", pairKey)
			assertRateEqual(t, expectedRate, rate.Value, 0.01, "%s rate mismatch", pairKey)
			delete(expectedRates, pairKey)
		}
		assert.Empty(t, expectedRates, "missing expected pairs")
	})

	// Test empty pairs
	t.Run("TC-016_GRPCGetRateBatch_Empty", func(t *testing.T) {
		_, err := client.client.GetRateBatch(context.Background(), &rate.GetRateBatchRequest{
			Pairs: []*rate.Pair{},
		})
		assert.Error(t, err, "GetRateBatch should fail with empty pairs")
	})
}

// TestGRPCConvert tests the gRPC Convert method
func TestGRPCConvert(t *testing.T) {
	// Skip if server not running
	skipIfServerNotRunning(t)

	client := newGRPCClient(t)
	defer client.close()

	// TC-017: gRPC Convert
	t.Run("TC-017_GRPCConvert", func(t *testing.T) {
		resp, err := client.client.Convert(context.Background(), &rate.ConvertRequest{
			Amount: 1.0,
			From:   "BTC",
			To:     "USDT",
		})
		require.NoError(t, err, "Convert should not fail")

		assert.Equal(t, "BTC", resp.From)
		assert.Equal(t, "USDT", resp.To)
		assert.Equal(t, 1.0, resp.Amount)
		assertRateEqual(t, 45000.0, resp.Converted, 0.01, "converted should be 45000")
		assertRateEqual(t, 45000.0, resp.Rate, 0.01, "rate should be 45000")
	})

	// Test reverse conversion
	t.Run("TC-017_GRPCConvert_Reverse", func(t *testing.T) {
		resp, err := client.client.Convert(context.Background(), &rate.ConvertRequest{
			Amount: 45000.0,
			From:   "USDT",
			To:     "BTC",
		})
		require.NoError(t, err, "Convert should not fail")

		assertRateEqual(t, 1.0, resp.Converted, 0.01, "converted should be 1.0")
	})

	// Test invalid request
	t.Run("TC-017_GRPCConvert_Invalid", func(t *testing.T) {
		_, err := client.client.Convert(context.Background(), &rate.ConvertRequest{
			Amount: -1.0,
			From:   "BTC",
			To:     "USDT",
		})
		assert.Error(t, err, "Convert should fail with negative amount")
	})
}

// TestGRPCService tests the gRPC service directly using the service layer
func TestGRPCService(t *testing.T) {
	setupTestEnvironment(t)

	logger, _ := zap.NewDevelopment()
	svc := testSvc
	server := grpchandler.NewServer(svc, logger)

	// TC-015: Direct service test - GetRate
	t.Run("TC-015_GRPCService_GetRate", func(t *testing.T) {
		resp, err := server.GetRate(context.Background(), &rate.GetRateRequest{
			Base:  "BTC",
			Quote: "USDT",
		})
		require.NoError(t, err, "GetRate should not fail")

		assert.Equal(t, "BTC", resp.Base)
		assert.Equal(t, "USDT", resp.Quote)
		assertRateEqual(t, 45000.0, resp.Value, 0.01)
	})

	// TC-016: Direct service test - GetRateBatch
	t.Run("TC-016_GRPCService_GetRateBatch", func(t *testing.T) {
		resp, err := server.GetRateBatch(context.Background(), &rate.GetRateBatchRequest{
			Pairs: []*rate.Pair{
				{Base: "BTC", Quote: "USDT"},
				{Base: "ETH", Quote: "USDT"},
			},
		})
		require.NoError(t, err, "GetRateBatch should not fail")
		assert.Len(t, resp.Rates, 2)
	})

	// TC-017: Direct service test - Convert
	t.Run("TC-017_GRPCService_Convert", func(t *testing.T) {
		resp, err := server.Convert(context.Background(), &rate.ConvertRequest{
			Amount: 1.0,
			From:   "BTC",
			To:     "USDT",
		})
		require.NoError(t, err, "Convert should not fail")
		assertRateEqual(t, 45000.0, resp.Converted, 0.01)
	})
}

// TestGRPCServiceDirect tests the gRPC server with direct service calls
func TestGRPCServiceDirect(t *testing.T) {
	// Test without running server, using direct service calls
	t.Run("GRPCServiceDirect", func(t *testing.T) {
		setupTestEnvironment(t)

		logger, _ := zap.NewDevelopment()
		server := grpchandler.NewServer(testSvc, logger)

		// Test GetRate
		resp, err := server.GetRate(context.Background(), &rate.GetRateRequest{
			Base:  "BTC",
			Quote: "USDT",
		})
		require.NoError(t, err)
		assert.Equal(t, "BTC", resp.Base)
		assertRateEqual(t, 45000.0, resp.Value, 0.01)

		// Test GetRateBatch
		batchResp, err := server.GetRateBatch(context.Background(), &rate.GetRateBatchRequest{
			Pairs: []*rate.Pair{
				{Base: "BTC", Quote: "USDT"},
				{Base: "ETH", Quote: "USDT"},
			},
		})
		require.NoError(t, err)
		assert.Len(t, batchResp.Rates, 2)

		// Test Convert
		convResp, err := server.Convert(context.Background(), &rate.ConvertRequest{
			Amount: 1.0,
			From:   "BTC",
			To:     "USDT",
		})
		require.NoError(t, err)
		assertRateEqual(t, 45000.0, convResp.Converted, 0.01)
	})
}
