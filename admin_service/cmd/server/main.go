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

	"admin_service/api/proto/admin"
	"admin_service/configs"
	"admin_service/internal/api/grpchandler"
	"admin_service/internal/api/rest"
	"admin_service/internal/client"
	"admin_service/internal/middleware"
	"admin_service/internal/repository"
	"admin_service/internal/service"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/mbookeeping/pkg/security"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	configPath := flag.String("config", "", "Path to config file")
	flag.Parse()

	logger, err := zap.NewProduction()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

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

	db, err := repository.NewDB(
		cfg.Database.GetDSN(),
		cfg.Database.MaxOpenConns,
		cfg.Database.MaxIdleConns,
		"5m",
	)
	if err != nil {
		logger.Fatal("Failed to connect to database", zap.Error(err))
	}
	defer db.Close()

	if err := repository.InitDB(db); err != nil {
		logger.Fatal("Failed to initialize database tables", zap.Error(err))
	}

	roleRepo := repository.NewRoleRepository(db)
	permissionRepo := repository.NewPermissionRepository(db)
	tenantRepo := repository.NewTenantRepository(db)
	auditRepo := repository.NewAuditLogRepository(db)

	rbacService := service.NewRBACService(roleRepo, permissionRepo, logger)
	tenantService := service.NewTenantService(tenantRepo, logger)
	auditService := service.NewAuditService(auditRepo, logger)

	identityBaseURL := cfg.Services.IdentityURL
	if identityBaseURL == "" {
		identityBaseURL = "http://localhost:8080"
	}

	router := chi.NewMux()
	router.Use(chiMiddleware.Logger)
	router.Use(chiMiddleware.Recoverer)
	router.Use(chiMiddleware.RequestID)

	// Public routes (no auth required)
	router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"healthy"}`))
	})

	// Protected routes (auth required)
	router.Group(func(r chi.Router) {
		r.Use(middleware.AuthMiddleware(client.NewIdentityClient(identityBaseURL)))
		r.Mount("/api/v1/admin", rest.NewHandler(rbacService, tenantService, auditService, logger))
	})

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

	grpcAddr := fmt.Sprintf(":%d", cfg.GRPC.Port)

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
		grpc.ChainUnaryInterceptor(
			loggingInterceptor(logger),
			recoveryInterceptor(logger),
			authInterceptor.Unary(),
		),
	)

	adminServer := grpchandler.NewServer(rbacService, tenantService, auditService, logger)
	admin.RegisterAdminServiceServer(grpcServer, adminServer)
	reflection.Register(grpcServer)

	go func() {
		listener, err := net.Listen("tcp", grpcAddr)
		if err != nil {
			logger.Fatal("Failed to create gRPC listener", zap.Error(err))
		}
		logger.Info("Starting gRPC server", zap.String("addr", grpcAddr))
		if err := grpcServer.Serve(listener); err != nil {
			logger.Fatal("gRPC server failed", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down servers...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	grpcServer.GracefulStop()
	httpServer.Shutdown(ctx)
	logger.Info("Servers stopped")
}

func loggingInterceptor(logger *zap.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		duration := time.Since(start)

		logger.Info("gRPC call",
			zap.String("method", info.FullMethod),
			zap.Duration("duration", duration),
			zap.Error(err),
		)

		return resp, err
	}
}

func recoveryInterceptor(logger *zap.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		defer func() {
			if r := recover(); r != nil {
				logger.Error("gRPC panic recovered",
					zap.String("method", info.FullMethod),
					zap.Any("panic", r),
				)
			}
		}()
		return handler(ctx, req)
	}
}
