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

	"rate_service/api/proto/rate"
	"rate_service/configs"
	"rate_service/internal/api/grpchandler"
	"rate_service/internal/api/rest"
	"rate_service/internal/cache"
	"rate_service/internal/provider"
	"rate_service/internal/service"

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
	// CLI flag takes priority, then environment variable
	if *configPath != "" {
		cfgPath = *configPath
	} else if envPath := os.Getenv("CONFIG_PATH"); envPath != "" {
		cfgPath = envPath
	}

	cfg, err := configs.Load(cfgPath)
	if err != nil {
		logger.Fatal("Failed to load config", zap.Error(err))
	}

	// Initialize Redis cache
	redisCache, err := cache.NewRedisCache(cache.Config{
		Addr:       cfg.Redis.Addr,
		Password:   cfg.Redis.Password,
		DB:         cfg.Redis.DB,
		PoolSize:   cfg.Redis.PoolSize,
		Prefix:     "rate_service",
		DefaultTTL: 5 * time.Minute,
	}, logger)
	if err != nil {
		logger.Fatal("Failed to initialize Redis cache", zap.Error(err))
	}
	defer redisCache.Close()

	// Initialize rate service
	rateService := service.NewRateService(service.Config{
		Logger:      logger,
		Cache:       redisCache,
		WorkerCount: 4,
	})

	// Register providers from config
	if err := registerProviders(rateService, cfg.Providers, logger); err != nil {
		logger.Fatal("Failed to register providers", zap.Error(err))
	}

	// Start gRPC server
	grpcAddr := fmt.Sprintf(":%d", cfg.GRPC.Port)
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
	grpcHandler := grpchandler.NewServer(rateService, logger)

	// Register gRPC service
	rate.RegisterRateServiceServer(grpcServer, grpcHandler)
	reflection.Register(grpcServer)

	go func() {
		logger.Info("Starting gRPC server", zap.String("addr", grpcAddr))
		if err := grpcServer.Serve(grpcListener); err != nil {
			logger.Fatal("gRPC server failed", zap.Error(err))
		}
	}()

	// Start REST server
	router := chi.NewMux()
	handler := rest.NewHandler(rateService, logger)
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

	rateService.Stop()

	logger.Info("Servers stopped")
}

// registerProviders registers providers from configuration.
func registerProviders(svc *service.RateService, providerConfigs []configs.ProviderConfig, logger *zap.Logger) error {
	for _, pc := range providerConfigs {
		var p provider.Provider
		var err error
		providerConfig := mergeProviderConfig(pc.Config, pc.Currencies)

		switch pc.Type {
		case "static":
			p, err = provider.NewStaticProviderFromConfig(pc.Name, providerConfig)
		case "exchange":
			p, err = provider.NewExchangeProviderFromConfig(pc.Name, providerConfig)
		case "frankfurter":
			p, err = provider.NewFrankfurterProviderFromConfig(pc.Name, providerConfig)
		case "cryptocompare":
			p, err = provider.NewCryptoCompareProviderFromConfig(pc.Name, providerConfig)
		case "aggregator":
			p, err = provider.NewAggregatorProviderFromConfig(pc.Name, providerConfig)
		default:
			logger.Warn("Unknown provider type, skipping", zap.String("type", pc.Type))
			continue
		}

		if err != nil {
			return fmt.Errorf("failed to create provider %s: %w", pc.Name, err)
		}

		svc.RegisterProvider(p)
		logger.Info("Registered provider", zap.String("name", pc.Name), zap.String("type", pc.Type))
	}

	return nil
}

func mergeProviderConfig(config map[string]interface{}, currencies []string) map[string]interface{} {
	merged := make(map[string]interface{}, len(config)+1)
	for k, v := range config {
		merged[k] = v
	}

	if len(currencies) > 0 {
		values := make([]interface{}, len(currencies))
		for i, c := range currencies {
			values[i] = c
		}
		merged["currencies"] = values
	}

	return merged
}
