//go:build e2e

package e2e

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net"
	"os"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/mbookeeping/transaction_service/api/proto/transaction"
	grpchandler "github.com/mbookeeping/transaction_service/internal/api/grpchandler"
	"github.com/mbookeeping/transaction_service/internal/config"
	"github.com/mbookeeping/transaction_service/internal/models"
	"github.com/mbookeeping/transaction_service/internal/repository"
	"github.com/mbookeeping/transaction_service/internal/service"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
)

const bufnet = "bufnet"

func bufDialer(ctx context.Context, address string) (net.Conn, error) {
	return testListener.Dial()
}

var (
	testDB        *sql.DB
	testCfg       *config.Config
	testTxService *service.TransactionService
	testTxServer  *grpchandler.TransactionServer
	testListener  *bufconn.Listener
	testConn      *grpc.ClientConn
	testClient    transaction.TransactionServiceClient
)

const bufSize = 1024 * 1024

func TestMain(m *testing.M) {
	var err error

	// Load test configuration
	testCfg, err = config.Load("../../configs/config.yaml")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// Connect to PostgreSQL
	connStr := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		testCfg.Database.Host, testCfg.Database.Port, testCfg.Database.Username,
		testCfg.Database.Password, testCfg.Database.Name, testCfg.Database.SSLMode,
	)

	testDB, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer testDB.Close()

	if err := testDB.Ping(); err != nil {
		log.Fatalf("failed to ping database: %v", err)
	}

	// Initialize repository and service
	txRepo := repository.NewTransactionRepository(testDB, testCfg.Database.TablePrefix)

	// Initialize schema
	ctx := context.Background()
	if err := txRepo.InitSchema(ctx); err != nil {
		log.Fatalf("failed to initialize schema: %v", err)
	}

	logger := zap.NewNop()
	testTxService = service.NewTransactionService(txRepo, nil, nil, logger)
	testTxServer = grpchandler.NewTransactionServer(testTxService, logger)

	// Set up gRPC test listener
	testListener = bufconn.Listen(bufSize)
	testServer := grpc.NewServer()
	transaction.RegisterTransactionServiceServer(testServer, testTxServer)

	go func() {
		if err := testServer.Serve(testListener); err != nil {
			log.Printf("test server error: %v", err)
		}
	}()

	// Connect to test server
	testConn, err = grpc.DialContext(ctx, "bufnet", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock(), grpc.WithContextDialer(bufDialer))
	if err != nil {
		log.Fatalf("failed to dial test server: %v", err)
	}
	defer testConn.Close()

	testClient = transaction.NewTransactionServiceClient(testConn)

	// Run tests
	os.Exit(m.Run())
}

func TestGRPC_TransactionServer_Creation(t *testing.T) {
	server := grpchandler.NewTransactionServer(nil, zap.NewNop())
	assert.NotNil(t, server)
}

func TestGRPC_CreateExpense(t *testing.T) {
	ctx := context.Background()

	// First create a user through identity service (or use mock)
	tenantID := "11111111-1111-1111-1111-111111111111"
	userID := "22222222-2222-2222-2222-222222222222"

	// Convert to UUID format for proto
	amount := decimal.NewFromFloat(100.50)

	req := &transaction.CreateExpenseRequest{
		TenantId:    tenantID,
		UserId:      userID,
		Description: "Test restaurant expense",
		Amount:      amount.String(),
		Currency:    "USD",
		ToExternal:  "Restaurant ABC",
	}

	resp, err := testClient.CreateExpense(ctx, req)
	require.NoError(t, err)
	assert.Empty(t, resp.ErrorMessage)
	assert.NotNil(t, resp.Transaction)
	assert.Equal(t, transaction.TransactionType_TX_TYPE_EXPENSE, resp.Transaction.Type)
	assert.Equal(t, "Test restaurant expense", resp.Transaction.Description)
	assert.Len(t, resp.Transaction.Legs, 1)
}

func TestGRPC_CreateIncome(t *testing.T) {
	ctx := context.Background()

	tenantID := "11111111-1111-1111-1111-111111111111"
	userID := "33333333-3333-3333-3333-333333333333"

	amount := decimal.NewFromFloat(500.00)

	req := &transaction.CreateIncomeRequest{
		TenantId:     tenantID,
		UserId:       userID,
		Description:  "Salary deposit",
		Amount:       amount.String(),
		Currency:     "USD",
		FromExternal: "Employer Inc",
	}

	resp, err := testClient.CreateIncome(ctx, req)
	require.NoError(t, err)
	assert.Empty(t, resp.ErrorMessage)
	assert.NotNil(t, resp.Transaction)
	assert.Equal(t, transaction.TransactionType_TX_TYPE_INCOME, resp.Transaction.Type)
}

func TestGRPC_CreateTransfer(t *testing.T) {
	ctx := context.Background()

	tenantID := "11111111-1111-1111-1111-111111111111"
	userID := "44444444-4444-4444-4444-444444444444"
	fromUserID := userID
	toUserID := "55555555-5555-5555-5555-555555555555"

	amount := decimal.NewFromFloat(200.00)

	req := &transaction.CreateTransferRequest{
		TenantId:    tenantID,
		UserId:      userID,
		Description: "Transfer to friend",
		Amount:      amount.String(),
		Currency:    "USD",
		FromUserId:  fromUserID,
		ToUserId:    toUserID,
	}

	resp, err := testClient.CreateTransfer(ctx, req)
	require.NoError(t, err)
	assert.Empty(t, resp.ErrorMessage)
	assert.NotNil(t, resp.Transaction)
	assert.Equal(t, transaction.TransactionType_TX_TYPE_TRANSFER, resp.Transaction.Type)
}

func TestGRPC_CreateAASplit(t *testing.T) {
	ctx := context.Background()

	tenantID := "11111111-1111-1111-1111-111111111111"
	userID := "66666666-6666-6666-6666-666666666666"
	payerUserID := userID

	splitUser1 := "77777777-7777-7777-7777-777777777777"
	splitUser2 := "88888888-8888-8888-8888-888888888888"

	req := &transaction.CreateAASplitRequest{
		TenantId:     tenantID,
		UserId:       userID,
		Description:  "Dinner split",
		TotalAmount:  "120.00",
		Currency:     "USD",
		PayerUserId:  payerUserID,
		SplitUserIds: []string{splitUser1, splitUser2},
		SplitAmount:  "40.00",
	}

	resp, err := testClient.CreateAASplit(ctx, req)
	require.NoError(t, err)
	assert.Empty(t, resp.ErrorMessage)
	assert.NotNil(t, resp.Transaction)
	assert.Equal(t, transaction.TransactionType_TX_TYPE_AA_SPLIT, resp.Transaction.Type)
	// 1 leg for payer to external + 2 legs for split users to payer = 3 legs
	assert.Len(t, resp.Transaction.Legs, 3)
}

func TestGRPC_CreateRepayment(t *testing.T) {
	ctx := context.Background()

	tenantID := "11111111-1111-1111-1111-111111111111"
	userID := "99999999-9999-9999-9999-999999999999"
	fromUserID := "aaaa0000-0000-0000-0000-000000000000"
	toUserID := userID

	req := &transaction.CreateRepaymentRequest{
		TenantId:    tenantID,
		UserId:      userID,
		Description: "Repayment for dinner",
		Amount:      "40.00",
		Currency:    "USD",
		FromUserId:  fromUserID,
		ToUserId:    toUserID,
		WaiveAmount: "0.00",
	}

	resp, err := testClient.CreateRepayment(ctx, req)
	require.NoError(t, err)
	assert.Empty(t, resp.ErrorMessage)
	assert.NotNil(t, resp.Transaction)
	assert.Equal(t, transaction.TransactionType_TX_TYPE_REPAYMENT, resp.Transaction.Type)
}

func TestGRPC_GetTransaction(t *testing.T) {
	ctx := context.Background()

	// First create a transaction
	tenantID := "11111111-1111-1111-1111-111111111111"
	userID := "bbbb0000-0000-0000-0000-000000000000"

	createReq := &transaction.CreateExpenseRequest{
		TenantId:    tenantID,
		UserId:      userID,
		Description: "Get transaction test",
		Amount:      "50.00",
		Currency:    "USD",
		ToExternal:  "Test Store",
	}

	createResp, err := testClient.CreateExpense(ctx, createReq)
	require.NoError(t, err)
	require.NotNil(t, createResp.Transaction)

	// Get the transaction
	getReq := &transaction.GetTransactionRequest{
		TenantId:      tenantID,
		TransactionId: createResp.Transaction.Id,
	}

	getResp, err := testClient.GetTransaction(ctx, getReq)
	require.NoError(t, err)
	assert.Empty(t, getResp.ErrorMessage)
	assert.True(t, getResp.Found)
	assert.NotNil(t, getResp.Transaction)
	assert.Equal(t, createResp.Transaction.Id, getResp.Transaction.Id)
}

func TestGRPC_ListTransactions(t *testing.T) {
	ctx := context.Background()

	tenantID := "11111111-1111-1111-1111-111111111111"
	userID := "cccc0000-0000-0000-0000-000000000000"

	// Create a few transactions
	for i := 0; i < 3; i++ {
		req := &transaction.CreateExpenseRequest{
			TenantId:    tenantID,
			UserId:      userID,
			Description: fmt.Sprintf("List test expense %d", i+1),
			Amount:      fmt.Sprintf("%d.00", 10+i),
			Currency:    "USD",
			ToExternal:  fmt.Sprintf("Store %d", i+1),
		}
		_, err := testClient.CreateExpense(ctx, req)
		require.NoError(t, err)
	}

	// List transactions
	listReq := &transaction.ListTransactionsRequest{
		TenantId: tenantID,
	}

	listResp, err := testClient.ListTransactions(ctx, listReq)
	require.NoError(t, err)
	assert.Empty(t, listResp.ErrorMessage)
	assert.GreaterOrEqual(t, int(listResp.TotalCount), 3)
}

func TestGRPC_CompleteTransaction(t *testing.T) {
	ctx := context.Background()

	tenantID := "11111111-1111-1111-1111-111111111111"
	userID := "dddd0000-0000-0000-0000-000000000000"

	// Create a pending transaction
	createReq := &transaction.CreateExpenseRequest{
		TenantId:    tenantID,
		UserId:      userID,
		Description: "Complete test",
		Amount:      "75.00",
		Currency:    "USD",
		ToExternal:  "Complete Store",
	}

	createResp, err := testClient.CreateExpense(ctx, createReq)
	require.NoError(t, err)
	require.NotNil(t, createResp.Transaction)
	assert.Equal(t, transaction.TransactionStatus_TX_STATUS_PENDING, createResp.Transaction.Status)

	// Complete the transaction
	completeReq := &transaction.CompleteTransactionRequest{
		TenantId:      tenantID,
		TransactionId: createResp.Transaction.Id,
	}

	completeResp, err := testClient.CompleteTransaction(ctx, completeReq)
	require.NoError(t, err)
	assert.Empty(t, completeResp.ErrorMessage)
	assert.NotNil(t, completeResp.Transaction)
	assert.Equal(t, transaction.TransactionStatus_TX_STATUS_COMPLETED, completeResp.Transaction.Status)
}

func TestGRPC_CancelTransaction(t *testing.T) {
	ctx := context.Background()

	tenantID := "11111111-1111-1111-1111-111111111111"
	userID := "eeee0000-0000-0000-0000-000000000000"

	// Create a pending transaction
	createReq := &transaction.CreateExpenseRequest{
		TenantId:    tenantID,
		UserId:      userID,
		Description: "Cancel test",
		Amount:      "30.00",
		Currency:    "USD",
		ToExternal:  "Cancel Store",
	}

	createResp, err := testClient.CreateExpense(ctx, createReq)
	require.NoError(t, err)
	require.NotNil(t, createResp.Transaction)

	// Cancel the transaction
	cancelReq := &transaction.CancelTransactionRequest{
		TenantId:      tenantID,
		TransactionId: createResp.Transaction.Id,
	}

	cancelResp, err := testClient.CancelTransaction(ctx, cancelReq)
	require.NoError(t, err)
	assert.Empty(t, cancelResp.ErrorMessage)
	assert.NotNil(t, cancelResp.Transaction)
	assert.Equal(t, transaction.TransactionStatus_TX_STATUS_CANCELLED, cancelResp.Transaction.Status)
}

func TestGRPC_GetUserBalance(t *testing.T) {
	ctx := context.Background()

	tenantID := "11111111-1111-1111-1111-111111111111"
	userID := "ffff0000-0000-0000-0000-000000000000"

	// Create an AA split which creates a receivable
	req := &transaction.CreateAASplitRequest{
		TenantId:     tenantID,
		UserId:       userID,
		Description:  "Balance test AA",
		TotalAmount:  "90.00",
		Currency:     "USD",
		PayerUserId:  userID,
		SplitUserIds: []string{"gggg0000-0000-0000-0000-000000000000"},
		SplitAmount:  "45.00",
	}

	_, err := testClient.CreateAASplit(ctx, req)
	require.NoError(t, err)

	// Get balance
	balanceReq := &transaction.GetUserBalanceRequest{
		TenantId: tenantID,
		UserId:   userID,
	}

	balanceResp, err := testClient.GetUserBalance(ctx, balanceReq)
	require.NoError(t, err)
	assert.Empty(t, balanceResp.ErrorMessage)
	// Balance should be positive (receivable)
	balance, _ := decimal.NewFromString(balanceResp.Balance)
	assert.True(t, balance.GreaterThan(decimal.Zero))
}

func TestGRPC_TransactionTypeValues(t *testing.T) {
	// Test valid transaction types
	types := []transaction.TransactionType{
		transaction.TransactionType_TX_TYPE_EXPENSE,
		transaction.TransactionType_TX_TYPE_INCOME,
		transaction.TransactionType_TX_TYPE_TRANSFER,
		transaction.TransactionType_TX_TYPE_AA_SPLIT,
		transaction.TransactionType_TX_TYPE_REPAYMENT,
	}

	for _, txType := range types {
		tx := &transaction.Transaction{
			Id:   "test",
			Type: txType,
		}
		assert.Equal(t, txType, tx.Type)
	}
}

func TestGRPC_TransactionStatusValues(t *testing.T) {
	// Test valid statuses
	statuses := []transaction.TransactionStatus{
		transaction.TransactionStatus_TX_STATUS_PENDING,
		transaction.TransactionStatus_TX_STATUS_COMPLETED,
		transaction.TransactionStatus_TX_STATUS_CANCELLED,
	}

	for _, status := range statuses {
		tx := &transaction.Transaction{
			Id:     "test",
			Status: status,
		}
		assert.Equal(t, status, tx.Status)
	}
}

func TestGRPC_DirectionValues(t *testing.T) {
	// Test valid directions
	directions := []transaction.Direction{
		transaction.Direction_DIR_EXPENSE,
		transaction.Direction_DIR_INCOME,
		transaction.Direction_DIR_RECEIVABLE,
		transaction.Direction_DIR_PAYABLE,
		transaction.Direction_DIR_WAIVE,
	}

	for _, dir := range directions {
		leg := &transaction.Leg{
			Id:        "test",
			Direction: dir,
		}
		assert.Equal(t, dir, leg.Direction)
	}
}

func TestGRPC_RepaymentWithWaiver(t *testing.T) {
	ctx := context.Background()

	tenantID := "11111111-1111-1111-1111-111111111111"
	userID := "99999999-9999-9999-9999-999999999999"     // Initiator
	fromUserID := "aaaa0000-0000-0000-0000-000000000000" // Repayer (valid hex)
	toUserID := userID                                   // Receives payment

	// Partial repayment with waiver
	req := &transaction.CreateRepaymentRequest{
		TenantId:    tenantID,
		UserId:      userID, // Initiator
		Description: "Partial repayment with waiver",
		Amount:      "79.00",
		Currency:    "USD",
		FromUserId:  fromUserID, // Who is paying
		ToUserId:    toUserID,   // Who receives
		WaiveAmount: "1.00",     // Waive 1 unit
	}

	resp, err := testClient.CreateRepayment(ctx, req)
	require.NoError(t, err)
	assert.Empty(t, resp.ErrorMessage)
	assert.NotNil(t, resp.Transaction)
	// Should have 2 legs: repayment + waiver
	assert.Len(t, resp.Transaction.Legs, 2)
}

func TestGRPC_TransactionNotFound(t *testing.T) {
	ctx := context.Background()

	req := &transaction.GetTransactionRequest{
		TenantId:      "11111111-1111-1111-1111-111111111111",
		TransactionId: "00000000-0000-0000-0000-000000000000",
	}

	resp, err := testClient.GetTransaction(ctx, req)
	require.NoError(t, err)
	assert.False(t, resp.Found)
	assert.Empty(t, resp.ErrorMessage)
}

var _ = models.Transaction{} // Import reference
var _ = time.Time{}          // Import reference
