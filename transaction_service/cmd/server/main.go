package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	_ "github.com/lib/pq"
	"github.com/mbookeeping/transaction_service/api/proto/transaction"
	grpchandler "github.com/mbookeeping/transaction_service/internal/api/grpchandler"
	resthandler "github.com/mbookeeping/transaction_service/internal/api/rest"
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

	// Initialize REST handler
	restHandler := resthandler.NewHandler(txRepo, logger)
	router := chi.NewMux()
	restHandler.RegisterRoutes(router)

	// Start gRPC server
	grpcAddr := fmt.Sprintf(":%d", cfg.App.GRPCPort)
	grpcLis, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		log.Fatalf("failed to listen for gRPC: %v", err)
	}

	// Start HTTP server
	httpAddr := fmt.Sprintf(":%d", cfg.App.HTTPPort)
	httpServer := &http.Server{
		Addr:         httpAddr,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		logger.Info("starting gRPC server", zap.String("addr", grpcAddr))
		if err := grpcServer.Serve(grpcLis); err != nil {
			log.Fatalf("gRPC server failed: %v", err)
		}
	}()

	go func() {
		logger.Info("starting HTTP server", zap.String("addr", httpAddr))
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server failed: %v", err)
		}
	}()

	logger.Info("transaction service started",
		zap.String("grpc_addr", grpcAddr),
		zap.String("http_addr", httpAddr))

	<-quit
	logger.Info("shutting down servers...")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		logger.Error("HTTP server shutdown error", zap.Error(err))
	}
	grpcServer.GracefulStop()

	logger.Info("servers stopped")
}
