package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/mbookeeping/report_service/internal/api/rest"
	"github.com/mbookeeping/report_service/internal/client"
	"github.com/mbookeeping/report_service/internal/config"
	mw "github.com/mbookeeping/report_service/internal/middleware"
	"github.com/mbookeeping/report_service/internal/service"
	"go.uber.org/zap"
)

func main() {
	configPath := flag.String("config", "configs/config.yaml", "path to config file")
	flag.Parse()

	// Load config
	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}
	if strings.TrimSpace(cfg.JWT.Secret) == "" {
		log.Fatalf("JWT secret is required")
	}

	// Initialize logger
	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatalf("failed to create logger: %v", err)
	}
	defer logger.Sync()

	// Initialize real clients
	txClient, err := client.NewTransactionGRPCClient(cfg.Services.Transaction.Addr, logger)
	if err != nil {
		logger.Fatal("failed to create transaction client", zap.Error(err))
	}
	defer txClient.Close()

	categoryClient, err := client.NewCategoryRESTClient(cfg.Services.Category.Addr, logger)
	if err != nil {
		logger.Fatal("failed to create category client", zap.Error(err))
	}

	// Journal client is not used currently but kept for future use
	journalClient := client.NewMockJournalClient()

	// Initialize service
	svc := service.NewReportService(txClient, journalClient, categoryClient, logger)

	// Initialize handler
	handler := rest.NewHandler(svc, logger)

	// Setup router
	router := chi.NewRouter()
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)

	// Initialize JWT validator
	jwtValidator := mw.NewJWTValidator(cfg.JWT.Secret)

	// Create a sub-router for authenticated routes
	router.Group(func(r chi.Router) {
		// Apply JWT auth middleware to API routes
		r.Use(jwtValidator.JWTAuthMiddleware)
		handler.RegisterRoutes(r)
	})

	// Health check endpoint (no auth required)
	router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"healthy"}`))
	})

	// Create server
	server := &http.Server{
		Addr:         fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		logger.Info("starting report service", zap.String("addr", server.Addr))
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down server...")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("server forced to shutdown: %v", err)
	}

	logger.Info("server exited")
}
