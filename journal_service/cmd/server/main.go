package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/go-chi/cors"
	journal_proto "github.com/mbookeeping/journal_service/api/proto/journal"
	grpchandler "github.com/mbookeeping/journal_service/internal/api/grpchandler"
	"github.com/mbookeeping/journal_service/internal/config"
	"github.com/mbookeeping/journal_service/internal/graphql"
	"github.com/mbookeeping/journal_service/internal/repository"
	"github.com/mbookeeping/journal_service/internal/service"
	"github.com/mbookeeping/pkg/security"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	cfgPath := "configs/config.yaml"
	if envPath := os.Getenv("CONFIG_PATH"); envPath != "" {
		cfgPath = envPath
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}
	if cfg.Auth.JWTSecret == "" {
		log.Fatalf("JWT_SECRET is required")
	}

	log.Printf("Starting server on %s:%d", cfg.App.Host, cfg.App.Port)
	log.Printf("Config loaded: env=%s, clickhouse=%s:%d", cfg.App.Env, cfg.ClickHouse.Host, cfg.ClickHouse.Port)

	// Initialize ClickHouse connection
	db, err := repository.NewClickHouseDB(&cfg.ClickHouse)
	if err != nil {
		log.Fatalf("Failed to connect to ClickHouse: %v", err)
	}
	defer db.Close()

	// Create tenants table if it doesn't exist
	if err := createTenantsTable(context.Background(), db, cfg.ClickHouse.Database); err != nil {
		log.Printf("Warning: Failed to create tenants table: %v", err)
	}

	// Initialize tenant-aware repositories
	accountRepo := repository.NewTenantAwareAccountRepository(db)
	entryRepo := repository.NewTenantAwareJournalEntryRepository(db)

	// Initialize tenant repository
	tenantRepo := repository.NewTenantRepository(db, cfg.ClickHouse.Database)

	// Initialize rate service client (optional, may fail if rate_service is not available)
	var rateClient *service.RateClient
	if cfg.RateService.GRPCEndpoint != "" {
		timeout := cfg.RateService.Timeout
		if timeout == 0 {
			timeout = 5 * time.Second
		}
		retryCount := cfg.RateService.RetryCount
		if retryCount == 0 {
			retryCount = 3
		}

		rateClient, err = service.NewRateClient(cfg.RateService.GRPCEndpoint, timeout, retryCount)
		if err != nil {
			log.Printf("Warning: Failed to connect to rate service: %v", err)
			log.Printf("Continuing without rate service - currency conversion will not be available")
			rateClient = nil
		} else {
			log.Printf("Connected to rate service at %s", cfg.RateService.GRPCEndpoint)
		}
	} else {
		log.Printf("Rate service endpoint not configured - currency conversion will not be available")
	}

	// Initialize GraphQL handler
	gqlHandler := graphql.NewHandler(accountRepo, entryRepo, rateClient, tenantRepo)

	// Initialize journal entry service
	entryService := service.NewJournalEntryService(entryRepo, accountRepo)

	// Start gRPC server
	if cfg.App.GRPCPort > 0 {
		go startGRPCServer(cfg.App.GRPCPort, entryService, tenantRepo, cfg.Auth.JWTSecret)
		log.Printf("gRPC server will start on port %d", cfg.App.GRPCPort)
	}

	// Create a context-aware handler that sets tenant ID
	handlerWithAuth := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		// Extract tenant ID from JWT
		tenantID := extractTenantID(r, cfg.Auth.JWTSecret)
		if tenantID == "" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"error": "unauthorized", "message": "valid JWT authentication required"}`))
			return
		}

		// Set tenant ID for the repositories
		accountRepo.SetTenantID(tenantID)
		entryRepo.SetTenantID(tenantID)

		// Also set in context for the resolver
		ctx = graphql.GetTenantIDContext(ctx, tenantID)

		// Create a new request with the updated context
		newReq := r.WithContext(ctx)
		gqlHandler.ServeHTTP(w, newReq)
	})

	// Enable GraphQL Playground in development mode
	if cfg.App.Env == "development" {
		log.Printf("GraphQL Playground available at http://%s:%d/", cfg.App.Host, cfg.App.Port)
		http.Handle("/", playground.Handler("Journal API Playground", "/graphql"))
	}

	// GraphQL endpoint with authentication (with CORS)
	allowedOrigins := cfg.App.AllowedOrigins
	if len(allowedOrigins) == 0 {
		allowedOrigins = []string{"http://localhost:3000"}
	}
	corsHandler := cors.New(cors.Options{
		AllowedOrigins:   allowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowCredentials: false,
	})
	http.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		if err := db.Ping(ctx); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"status":"unhealthy"}`))
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"healthy"}`))
	})
	http.Handle("/graphql", corsHandler.Handler(handlerWithAuth))

	addr := fmt.Sprintf("%s:%d", cfg.App.Host, cfg.App.Port)

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Printf("HTTP server listening on %s", addr)
		if err := http.ListenAndServe(addr, nil); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server failed: %v", err)
		}
	}()

	<-quit
	log.Println("Shutting down servers...")

	// gRPC server will be stopped via GracefulStop when HTTP server closes
}

// startGRPCServer starts the gRPC server with auth
func startGRPCServer(port int, entryService *service.JournalEntryService, tenantRepo repository.TenantRepositoryInterface, jwtSecret string) {
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		log.Fatalf("Failed to listen for gRPC: %v", err)
	}

	// Initialize JWT auth
	jwtManager, err := security.NewJWTManager(security.JWTConfig{Secret: jwtSecret}, nil)
	if err != nil {
		log.Fatalf("Failed to initialize JWT manager: %v", err)
	}
	authInterceptor := security.NewAuthInterceptor(jwtManager, nil)

	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(authInterceptor.Unary()),
		grpc.StreamInterceptor(authInterceptor.Stream()),
	)
	journalServer := grpchandler.NewJournalServer(entryService, zap.NewNop()).WithTenantRepository(tenantRepo)

	// Register journal proto service
	journal_proto.RegisterJournalServiceServer(grpcServer, journalServer)
	reflection.Register(grpcServer)

	log.Printf("gRPC server listening on port %d", port)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("gRPC server failed: %v", err)
	}
}

// extractTenantID extracts tenant ID from JWT Authorization header
func extractTenantID(r *http.Request, jwtSecret string) string {
	authHeader := r.Header.Get("Authorization")
	if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
		token := authHeader[7:]
		tenantID, err := graphql.ParseJWT(token, jwtSecret)
		if err == nil && tenantID != "" {
			return tenantID
		}
	}

	return ""
}

// createTenantsTable creates the shared tenants table if it doesn't exist
func createTenantsTable(ctx context.Context, db clickhouse.Conn, database string) error {
	query := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s.tenants (
			id String,
			name String,
			created_at DateTime64(3),
			updated_at DateTime64(3)
		) ENGINE = ReplacingMergeTree(updated_at)
		ORDER BY (id)
		PRIMARY KEY (id)
	`, database)
	return db.Exec(ctx, query)
}
