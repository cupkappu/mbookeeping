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

	"github.com/mbookeeping/social_service/api/proto/social"
	"github.com/mbookeeping/social_service/internal/config"
	"github.com/mbookeeping/social_service/internal/api/grpchandler"
	"github.com/mbookeeping/social_service/internal/api/rest"
	"github.com/mbookeeping/social_service/internal/repository"
	"github.com/mbookeeping/social_service/internal/service"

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
	cfgPath := "config.yaml"
	if *configPath != "" {
		cfgPath = *configPath
	} else if envPath := os.Getenv("CONFIG_PATH"); envPath != "" {
		cfgPath = envPath
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		logger.Fatal("Failed to load config", zap.Error(err))
	}

	logger.Info("Config loaded",
		zap.String("grpc_port", fmt.Sprintf("%d", cfg.App.GRPCPort)),
		zap.String("http_port", fmt.Sprintf("%d", cfg.App.HTTPPort)),
		zap.String("db_host", cfg.Database.Host),
	)

	// Initialize database
	db, err := repository.NewDB(
		cfg.Database.GetDSN(),
		cfg.Database.MaxOpenConns,
		cfg.Database.MaxIdleConns,
		cfg.Database.ConnMaxLifetime,
	)
	if err != nil {
		logger.Fatal("Failed to connect to database", zap.Error(err))
	}
	defer db.Close()

	// Initialize repository
	socialRepo := repository.NewSocialRepository(db, cfg.Database.TablePrefix)

	// Initialize schema
	if err := socialRepo.InitSchema(context.Background()); err != nil {
		logger.Fatal("Failed to initialize schema", zap.Error(err))
	}

	// Initialize service
	socialSvc := service.NewSocialService(socialRepo, logger)

	// Initialize handlers
	grpcHandler := grpchandler.NewSocialServer(socialSvc, logger)

	// Start gRPC server
	grpcAddr := fmt.Sprintf("%s:%d", cfg.App.Host, cfg.App.GRPCPort)
	grpcListener, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		logger.Fatal("Failed to listen for gRPC", zap.Error(err))
	}

	// Initialize JWT auth
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		logger.Fatal("JWT_SECRET environment variable is required")
	}
	jwtManager, err := security.NewJWTManager(security.JWTConfig{Secret: jwtSecret}, nil)
	if err != nil {
		logger.Fatal("Failed to initialize JWT manager", zap.Error(err))
	}
	authInterceptor := security.NewAuthInterceptor(jwtManager, nil)

	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(authInterceptor.Unary()),
		grpc.StreamInterceptor(authInterceptor.Stream()),
	)
	social.RegisterSocialServiceServer(grpcServer, grpcHandler)
	reflection.Register(grpcServer)

	go func() {
		logger.Info("Starting gRPC server", zap.String("addr", grpcAddr))
		if err := grpcServer.Serve(grpcListener); err != nil {
			logger.Fatal("gRPC server failed", zap.Error(err))
		}
	}()

	// Start REST server
	router := chi.NewMux()
	restHandler := rest.NewHandler(socialSvc, logger)
	restHandler.RegisterRoutes(router)

	httpAddr := fmt.Sprintf("%s:%d", cfg.App.Host, cfg.App.HTTPPort)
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
