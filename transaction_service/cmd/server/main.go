package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	_ "github.com/lib/pq"
	"github.com/mbookeeping/transaction_service/api/proto/transaction"
	grpchandler "github.com/mbookeeping/transaction_service/internal/api/grpchandler"
	"github.com/mbookeeping/transaction_service/internal/config"
	"github.com/mbookeeping/transaction_service/internal/repository"
	"github.com/mbookeeping/transaction_service/internal/service"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func loadConfig(path string) (*config.Config, error) {
	return config.Load(path)
}

func main() {
	logger, _ := zap.NewProduction()
	if os.Getenv("DEBUG") == "1" {
		logger, _ = zap.NewDevelopment()
	}
	defer logger.Sync()

	// Load configuration
	cfg, err := loadConfig("configs/config.yaml")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// Connect to PostgreSQL
	connStr := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Database.Host, cfg.Database.Port, cfg.Database.Username,
		cfg.Database.Password, cfg.Database.Name, cfg.Database.SSLMode,
	)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("failed to ping database: %v", err)
	}

	// Initialize repository
	txRepo := repository.NewTransactionRepository(db, cfg.Database.TablePrefix)

	// Initialize schema
	ctx := context.Background()
	if err := txRepo.InitSchema(ctx); err != nil {
		log.Fatalf("failed to initialize schema: %v", err)
	}

	// Initialize service (journal and rate clients are nil for now - real implementation would connect them)
	txService := service.NewTransactionService(txRepo, nil, nil, logger)

	// Initialize gRPC server
	grpcServer := grpc.NewServer()

	// Register transaction service
	txServer := grpchandler.NewTransactionServer(txService, logger)
	transaction.RegisterTransactionServiceServer(grpcServer, txServer)

	// Enable reflection for debugging
	reflection.Register(grpcServer)

	// Start gRPC server
	addr := fmt.Sprintf(":%d", cfg.App.GRPCPort)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	// Graceful shutdown
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		grpcServer.GracefulStop()
	}()

	logger.Info("starting transaction service", zap.String("addr", addr))
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
