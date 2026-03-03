package main

import (
	"context"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"identity_service/api/proto/identity"
	"identity_service/configs"
	"identity_service/internal/api/grpchandler"
	"identity_service/internal/api/rest"
	"identity_service/internal/repository"
	"identity_service/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/mbookeeping/pkg/security"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	// Parse command line flags
	configPath := flag.String("config", "", "Path to config file")
	flag.Parse()

	// Initialize logger
	logger, err := zap.NewProduction()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

	// Load configuration
	cfgPath := "configs/config.yaml"
	if *configPath != "" {
		cfgPath = *configPath
	} else if envPath := os.Getenv("CONFIG_PATH"); envPath != "" {
		cfgPath = envPath
	}

	cfg, err := configs.Load(cfgPath)
	if err != nil {
		logger.Fatal("Failed to load config", zap.Error(err))
	}

	// Validate JWT secret is not empty
	if cfg.Auth.JWTSecret == "" {
		logger.Fatal("JWT_SECRET is required (set via config or JWT_SECRET env var)")
	}

	// Initialize database
	db, err := repository.NewDB(
		cfg.Database.GetDSN(),
		cfg.Database.MaxOpenConns,
		cfg.Database.MaxIdleConns,
		cfg.Database.ConnMaxLifetime.String(),
	)
	if err != nil {
		logger.Fatal("Failed to connect to database", zap.Error(err))
	}
	defer db.Close()

	// Auto-create tables
	if err := repository.InitDB(db); err != nil {
		logger.Fatal("Failed to initialize database tables", zap.Error(err))
	}

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	tenantRepo := repository.NewTenantRepository(db)

	// Initialize services
	jwtService := service.NewJWTService(cfg.Auth.JWTSecret, cfg.Auth.JWTExpiry)

	// Start gRPC server
	grpcAddr := fmt.Sprintf(":%d", cfg.GRPC.Port)
	grpcListener, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		logger.Fatal("Failed to listen for gRPC", zap.Error(err))
	}

	// Initialize JWT auth (for validation)
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		logger.Fatal("JWT_SECRET environment variable is required")
	}
	jwtManager, err := security.NewJWTManager(security.JWTConfig{Secret: jwtSecret}, nil)
	if err != nil {
		logger.Fatal("Failed to initialize JWT manager", zap.Error(err))
	}
	// Login and Register are public (no auth required)
	authInterceptor := security.NewAuthInterceptor(jwtManager, []string{
		"/identity.IdentityService/Login",
		"/identity.IdentityService/Register",
	})

	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(authInterceptor.Unary()),
		grpc.StreamInterceptor(authInterceptor.Stream()),
	)
	identityHandler := grpchandler.NewIdentityServer(userRepo, tenantRepo, jwtService, cfg.Auth.BCryptCost, logger)

	// Register gRPC service
	identity.RegisterIdentityServiceServer(grpcServer, identityHandler)
	reflection.Register(grpcServer)

	go func() {
		logger.Info("Starting gRPC server", zap.String("addr", grpcAddr))
		if err := grpcServer.Serve(grpcListener); err != nil {
			logger.Fatal("gRPC server failed", zap.Error(err))
		}
	}()

	// Start REST server
	router := chi.NewMux()
	handler := rest.NewHandler(userRepo, tenantRepo, jwtService, cfg.Auth.BCryptCost, logger)
	handler.RegisterRoutes(router)

	httpAddr := fmt.Sprintf(":%d", cfg.HTTP.Port)
	httpServer := &http.Server{
		Addr:         httpAddr,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	go func() {
		logger.Info("Starting HTTP server", zap.String("addr", httpAddr))
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("HTTP server failed", zap.Error(err))
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down servers...")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		logger.Error("HTTP server shutdown error", zap.Error(err))
	}

	grpcServer.GracefulStop()

	logger.Info("Servers stopped")
}
