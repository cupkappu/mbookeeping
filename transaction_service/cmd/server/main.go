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
	"strings"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	_ "github.com/lib/pq"
	"github.com/mbookeeping/transaction_service/api/proto/transaction"
	grpchandler "github.com/mbookeeping/transaction_service/internal/api/grpchandler"
	"github.com/mbookeeping/transaction_service/internal/api/rest"
	"github.com/mbookeeping/transaction_service/internal/client"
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
	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	if os.Getenv("DEBUG") == "1" {
		logger, err = zap.NewDevelopment()
		if err != nil {
			log.Fatalf("Failed to initialize development logger: %v", err)
		}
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

	// Initialize journal client
	var journalClient service.JournalClient
	journalEndpoint := strings.TrimSpace(os.Getenv("JOURNAL_GRPC_ADDR"))
	if journalEndpoint == "" {
		journalEndpoint = strings.TrimSpace(os.Getenv("JOURNAL_HTTP_ADDR"))
	}
	if journalEndpoint == "" {
		journalEndpoint = strings.TrimSpace(cfg.Journal.GRPCAddr)
	}
	if journalEndpoint != "" {
		journalClient, err = client.NewJournalClient(journalEndpoint)
		if err != nil {
			logger.Warn("failed to connect to journal service, continuing without journal integration", zap.Error(err))
		}
	}

	// Initialize rate client
	var rateClient service.RateClient
	if cfg.Rate.GRPCAddr != "" {
		rateClient, err = client.NewRateClient(cfg.Rate.GRPCAddr)
		if err != nil {
			logger.Warn("failed to connect to rate service, continuing without rate conversion", zap.Error(err))
		}
	}

	// Initialize service with real clients
	txService := service.NewTransactionService(txRepo, journalClient, rateClient, logger)

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		logger.Fatal("JWT_SECRET environment variable is required")
	}
	httpJWTValidator := rest.NewJWTValidator(jwtSecret)

	// Initialize REST handler
	restHandler := rest.NewHandler(txService)

	// Setup REST router
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))

	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"healthy"}`))
	})
	r.Group(func(r chi.Router) {
		r.Use(httpJWTValidator.JWTAuthMiddleware)
		restHandler.RegisterRoutes(r)
	})

	// Start REST server in a goroutine
	restAddr := fmt.Sprintf(":%d", cfg.App.HTTPPort)
	httpServer := &http.Server{
		Addr:         restAddr,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	go func() {
		logger.Info("starting REST server", zap.String("addr", restAddr))
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("REST server error", zap.Error(err))
		}
	}()

	// Initialize gRPC server with auth interceptor
	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(grpchandler.UnaryAuthInterceptor(jwtSecret)),
		grpc.StreamInterceptor(grpchandler.StreamAuthInterceptor(jwtSecret)),
	)

	// Register transaction service
	txServer := grpchandler.NewTransactionServer(txService, logger)
	transaction.RegisterTransactionServiceServer(grpcServer, txServer)

	// Enable reflection for debugging
	reflection.Register(grpcServer)

	// Start gRPC server
	grpcAddr := fmt.Sprintf(":%d", cfg.App.GRPCPort)
	lis, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		log.Fatalf("failed to listen for gRPC: %v", err)
	}

	// Graceful shutdown
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh

		// Shutdown REST server
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		httpServer.Shutdown(shutdownCtx)

		// Stop gRPC server
		grpcServer.GracefulStop()
	}()

	logger.Info("starting transaction service", zap.String("rest_addr", restAddr), zap.String("grpc_addr", grpcAddr))
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
