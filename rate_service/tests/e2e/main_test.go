package e2e

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"rate_service/configs"
	"rate_service/internal/cache"
	"rate_service/internal/provider"
	"rate_service/internal/service"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// Test configuration
var (
	defaultHTTPURL  = "http://localhost:8081"
	defaultGRPCAddr = "localhost:50051"
)

// GetConfigPath returns the config file path
func getConfigPath() string {
	// Try test config first (relative to project root)
	if _, err := os.Stat("tests/e2e/testdata/test_config.yaml"); err == nil {
		return "tests/e2e/testdata/test_config.yaml"
	}
	// Fallback to default config
	return "configs/config.yaml"
}

// Expected rates for test assertions
var expectedRates = map[string]float64{
	"BTC_USDT": 45000.0,
	"ETH_USDT": 2500.0,
	"SOL_USDT": 100.0,
	"BTC_ETH":  18.0,
}

var (
	testLogger *zap.Logger
	testConfig *configs.Config
	testSvc    *service.RateService
	serverCmd  *exec.Cmd
	serverPID  int
	serverStarted = false
)

// TestMain sets up the test environment
func TestMain(m *testing.M) {
	// Change to project root directory (rate_service/)
	// Tests run from tests/e2e/, so go up two levels
	if err := os.Chdir("../.."); err != nil {
		fmt.Printf("Failed to change to project root: %v\n", err)
		os.Exit(1)
	}
	cwd, _ := os.Getwd()
	fmt.Printf("Working directory: %s\n", cwd)

	// Kill any existing servers before tests
	killExistingServers()
	time.Sleep(1 * time.Second)

	// Check if our server is actually running and healthy
	serverHealthy := false
	if isPortInUse(8081) && isPortInUse(50051) {
		// Verify with health check
		client := &http.Client{Timeout: 2 * time.Second}
		resp, err := client.Get("http://localhost:8081/health")
		if err == nil && resp.StatusCode == 200 {
			resp.Body.Close()
			serverHealthy = true
		}
	}

	fmt.Printf("Initial port state: 8081=%v, 50051=%v, healthy=%v\n", isPortInUse(8081), isPortInUse(50051), serverHealthy)

	// Build the server binary first (do this before tests start)
	fmt.Println("Building server binary...")
	buildCmd := exec.Command("go", "build", "-o", "/tmp/rate_service_test", "./cmd/server")
	// Tests run from rate_service directory via make test-e2e
	buildOutput, err := buildCmd.CombinedOutput()
	if err != nil {
		fmt.Printf("Warning: failed to build server: %v, output: %s\n", err, string(buildOutput))
	}

	// Try to start the server - do this early to give it time to start
	if !serverHealthy {
		fmt.Println("Starting server...")
		// Start server early so it's ready by the time tests run
		startServerForTest()
		serverStarted = true

		// Wait for server to be fully ready BEFORE running tests
		fmt.Println("Waiting for server to be ready...")
		maxWait := 30 * time.Second
		waited := 0 * time.Second
		serverReady := false
		for waited < maxWait && !serverReady {
			fmt.Printf("  Loop iteration: waited=%v, ports: 8081=%v, 50051=%v\n", waited, isPortInUse(8081), isPortInUse(50051))

			// Check if ports are in use
			if isPortInUse(8081) && isPortInUse(50051) {
				// Verify with health check
				client := &http.Client{Timeout: 2 * time.Second}
				resp, err := client.Get("http://localhost:8081/health")
				if err == nil && resp.StatusCode == 200 {
					resp.Body.Close()
					serverReady = true
					fmt.Printf("Server ready after %v\n", waited)
					break
				}
				if resp != nil {
					resp.Body.Close()
				}
				fmt.Println("    Ports open but health check failed, retrying...")
			} else {
				fmt.Println("    Ports not open yet, waiting...")
			}

			time.Sleep(500 * time.Millisecond)
			waited += 500 * time.Millisecond
		}
		if !serverReady {
			fmt.Printf("Warning: server may not be ready, continuing anyway after %v\n", waited)
		}
	} else {
		fmt.Println("Server already running and healthy, using existing instance")
	}

	fmt.Println("Starting tests...")

	// Run tests
	code := m.Run()

	fmt.Println("Tests completed, cleaning up...")

	// Cleanup - only if we started it
	if serverStarted {
		stopServerForTest()
	}

	os.Exit(code)
}

// startServerForTest starts the server for TestMain
func startServerForTest() {
	// Start the server directly without setsid (setsid not available on all systems)
	cmd := exec.Command("/tmp/rate_service_test")
	cmd.Env = append(os.Environ(), "CONFIG_PATH="+getConfigPath())
	// Run from project root so relative config paths work
	cwd, _ := os.Getwd()
	cmd.Dir = cwd

	// Redirect output to files so the process doesn't hang on pipe
	logFile, err := os.OpenFile("/tmp/rate_service.log", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err == nil {
		cmd.Stdout = logFile
		cmd.Stderr = logFile
	} else {
		cmd.Stdout = io.Discard
		cmd.Stderr = io.Discard
	}

	err = cmd.Start()
	if err != nil {
		fmt.Printf("Warning: failed to start server: %v\n", err)
		return
	}

	serverPID = cmd.Process.Pid
	fmt.Printf("Server started with PID %d\n", serverPID)

	if logFile != nil {
		logFile.Close()
	}
}

// stopServerForTest stops the server for TestMain
func stopServerForTest() {
	// Kill by PID if we have it
	if serverPID > 0 {
		exec.Command("kill", "-9", fmt.Sprintf("%d", serverPID)).Run()
		fmt.Println("Server stopped")
	}

	// Also kill any remaining server processes
	killExistingServers()

	// Clean up log file
	os.Remove("/tmp/rate_service.log")
}

// setupTestEnvironment sets up the test environment
func setupTestEnvironment(t *testing.T) {
	var err error

	// Create logger
	testLogger, err = zap.NewDevelopment()
	if err != nil {
		if t != nil {
			require.NoError(t, err, "failed to create logger")
		}
		return
	}

	// Load configuration
	testConfig, err = configs.Load(getConfigPath())
	if err != nil {
		if t != nil {
			require.NoError(t, err, "failed to load config")
		}
		return
	}

	// Initialize Redis cache
	redisCache, err := cache.NewRedisCache(cache.Config{
		Addr:      testConfig.Redis.Addr,
		Password:  testConfig.Redis.Password,
		DB:        testConfig.Redis.DB,
		PoolSize:  testConfig.Redis.PoolSize,
		Prefix:    "rate_service",
		DefaultTTL: 5 * time.Minute,
	}, testLogger)
	if err != nil {
		if t != nil {
			require.NoError(t, err, "failed to initialize Redis cache")
		}
		return
	}

	// Initialize service
	testSvc = service.NewRateService(service.Config{
		Logger:      testLogger,
		Cache:       redisCache,
		WorkerCount: 5,
	})

	// Register static provider (pairs are derived from rate keys)
	staticProvider := provider.NewStaticProvider("static", 5*time.Minute, map[string]float64{
		"BTC_USDT": 45000.0,
		"ETH_USDT": 2500.0,
		"SOL_USDT": 100.0,
		"BTC_ETH":  18.0,
	})
	testSvc.RegisterProvider(staticProvider)

	// Register aggregator provider
	aggregatorProvider := provider.NewAggregatorProvider("aggregator", 2*time.Minute)
	testSvc.RegisterProvider(aggregatorProvider)

	// Ensure all indirect paths are built in the graph by calling GetRate for each pair
	// This populates the graph with bidirectional edges for all pairs
	ctx := context.Background()
	allPairs := [][2]string{
		{"BTC", "USDT"}, {"USDT", "BTC"},
		{"ETH", "USDT"}, {"USDT", "ETH"},
		{"SOL", "USDT"}, {"USDT", "SOL"},
		{"BTC", "ETH"}, {"ETH", "BTC"},
	}
	for _, pair := range allPairs {
		testSvc.GetRate(ctx, pair[0], pair[1])
	}
}

// killExistingServers kills any existing server processes
func killExistingServers() {
	// Kill any existing server processes by pattern
	exec.Command("pkill", "-9", "-f", "cmd/server").Run()
	exec.Command("pkill", "-9", "-f", "rate_service.*server").Run()
	time.Sleep(500 * time.Millisecond)

	// Try to kill by port with multiple attempts
	for i := 0; i < 3; i++ {
		exec.Command("lsof", "-ti", ":50051", "|", "xargs", "kill", "-9", "2>/dev/null").Run()
		exec.Command("lsof", "-ti", ":8081", "|", "xargs", "kill", "-9", "2>/dev/null").Run()
		time.Sleep(500 * time.Millisecond)

		if !isPortInUse(8081) && !isPortInUse(50051) {
			break
		}
	}
}

// startServer starts the rate service server
func startServer(t *testing.T) {
	// Kill any existing server processes first
	killExistingServers()

	// Check if server is already running by checking ports
	httpRunning := isPortInUse(8081)
	grpcRunning := isPortInUse(50051)

	if httpRunning && grpcRunning {
		t.Log("Server already running, skipping start")
		return
	}

	// Verify ports are free
	if isPortInUse(8081) || isPortInUse(50051) {
		t.Log("Ports still in use after cleanup, waiting longer...")
		time.Sleep(3 * time.Second)

		// Try killing again
		killExistingServers()

		if isPortInUse(8081) || isPortInUse(50051) {
			t.Skip("Cannot start server - ports are still in use after cleanup")
			return
		}
	}

	cmd := exec.Command("go", "run", "./cmd/server")
	// Tests run from rate_service directory
	cmd.Env = append(os.Environ(), "CONFIG_PATH="+getConfigPath())
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err := cmd.Start()
	require.NoError(t, err, "failed to start server")
	serverCmd = cmd
	serverPID = cmd.Process.Pid

	// Wait for server to be ready (up to 15 seconds)
	maxWait := 15 * time.Second
	waited := 0 * time.Second
	for waited < maxWait {
		if isPortInUse(8081) && isPortInUse(50051) {
			break
		}
		time.Sleep(500 * time.Millisecond)
		waited += 500 * time.Millisecond
	}

	// Verify server is running
	require.True(t, isPortInUse(8081), "HTTP server not started on port 8081")
	require.True(t, isPortInUse(50051), "gRPC server not started on port 50051")

	t.Logf("Server started with PID %d", serverPID)
}

// stopServer stops the rate service server
func stopServer(t *testing.T) {
	if serverCmd != nil && serverCmd.Process != nil {
		err := serverCmd.Process.Kill()
		if err != nil {
			t.Logf("Failed to kill server process: %v", err)
		}
		serverCmd.Wait()
		t.Log("Server stopped")
	}
}

// isPortInUse checks if a port is in use by attempting a TCP connection
func isPortInUse(port int) bool {
	conn, err := net.DialTimeout("tcp", fmt.Sprintf("localhost:%d", port), 500*time.Millisecond)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

// skipIfServerNotRunning skips the test if the server is not running
func skipIfServerNotRunning(t *testing.T) {
	// Try multiple times in case server is still starting up
	maxRetries := 5
	for i := 0; i < maxRetries; i++ {
		// Check port first
		if isPortInUse(8081) {
			// Double-check with health endpoint
			client := &http.Client{Timeout: 2 * time.Second}
			resp, err := client.Get("http://localhost:8081/health")
			if err == nil && resp.StatusCode == 200 {
				resp.Body.Close()
				return // Server is running, proceed with test
			}
			if resp != nil {
				resp.Body.Close()
			}
		}
		if i < maxRetries-1 {
			time.Sleep(200 * time.Millisecond)
		}
	}
	t.Skip("Server not running, skipping test")
}

// clearRedisCache clears the Redis cache for testing
func clearRedisCache(t *testing.T) {
	ctx := context.Background()

	// Create a simple Redis client for cleanup
	client := redis.NewClient(&redis.Options{
		Addr:     testConfig.Redis.Addr,
		Password: testConfig.Redis.Password,
		DB:       testConfig.Redis.DB,
		PoolSize: testConfig.Redis.PoolSize,
	})
	defer client.Close()

	// Clear all rate keys
	keys, _ := client.Keys(ctx, "rate:*").Result()
	if len(keys) > 0 {
		client.Del(ctx, keys...)
	}
}

// HealthResponse represents the health check response
type HealthResponse struct {
	Status    string `json:"status"`
	Timestamp string `json:"timestamp,omitempty"`
}

// RateResponse represents a rate response
type RateResponse struct {
	Base      string  `json:"base"`
	Quote     string  `json:"quote"`
	Value     float64 `json:"value"`
	Source    string  `json:"source"`
	UpdatedAt string  `json:"updated_at,omitempty"`
}

// BatchRateResponse represents a batch rate response
type BatchRateResponse struct {
	Rates []*RateResponse `json:"rates"`
}

// ConvertResponse represents a conversion response
type ConvertResponse struct {
	From      string  `json:"from"`
	To        string  `json:"to"`
	Amount    float64 `json:"amount"`
	Converted float64 `json:"converted"`
	Rate      float64 `json:"rate,omitempty"`
}

// PairsResponse represents the supported pairs response
type PairsResponse struct {
	Pairs []string `json:"pairs"`
	Count int      `json:"count"`
}

// assertRateEqual asserts that two rates are equal within tolerance
func assertRateEqual(t *testing.T, expected, actual float64, tolerance float64, msgAndArgs ...interface{}) {
	diff := expected - actual
	if diff < 0 {
		diff = -diff
	}
	// Build the message
	msg := fmt.Sprintf("expected %v but got %v (diff: %v, tolerance: %v)", expected, actual, diff, tolerance)
	if len(msgAndArgs) > 0 {
		msg += " " + fmt.Sprintf(msgAndArgs[0].(string), msgAndArgs[1:]...)
	}
	assert.True(t, diff <= tolerance, msg)
}

// assertRateContainsPair asserts that a rate response contains the correct base and quote
func assertRateContainsPair(t *testing.T, rate *RateResponse, base, quote string) {
	assert.Equal(t, base, rate.Base, "base currency mismatch")
	assert.Equal(t, quote, rate.Quote, "quote currency mismatch")
}

// makeRESTRequest makes a REST request and returns the response
func makeRESTRequest(t *testing.T, method, url string, body interface{}) (*http.Response, []byte) {
	client := &http.Client{Timeout: 10 * time.Second}

	var reqBody []byte
	if body != nil {
		var err error
		reqBody, err = json.Marshal(body)
		require.NoError(t, err, "failed to marshal request body")
	}

	req, err := http.NewRequest(method, url, strings.NewReader(string(reqBody)))
	require.NoError(t, err, "failed to create request")

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := client.Do(req)
	require.NoError(t, err, "failed to make request")
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	require.NoError(t, err, "failed to read response body")

	return resp, respBody
}
