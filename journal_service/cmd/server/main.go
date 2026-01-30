package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/mbookeeping/journal_service/internal/config"
	"github.com/mbookeeping/journal_service/internal/graphql"
	"github.com/mbookeeping/journal_service/internal/repository"
	"github.com/mbookeeping/journal_service/internal/service"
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

	log.Printf("Starting server on %s:%d", cfg.App.Host, cfg.App.Port)
	log.Printf("Config loaded: env=%s, clickhouse=%s:%d", cfg.App.Env, cfg.ClickHouse.Host, cfg.ClickHouse.Port)

	// Initialize ClickHouse connection
	db, err := repository.NewClickHouseDB(&cfg.ClickHouse)
	if err != nil {
		log.Fatalf("Failed to connect to ClickHouse: %v", err)
	}
	defer db.Close()

	// Initialize tenant-aware repositories
	accountRepo := repository.NewTenantAwareAccountRepository(db)
	entryRepo := repository.NewTenantAwareJournalEntryRepository(db)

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
	gqlHandler := graphql.NewHandler(accountRepo, entryRepo, rateClient)

	// Create a context-aware handler that sets tenant ID
	handlerWithAuth := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		// Extract tenant ID from JWT or API key
		tenantID := extractTenantID(r, cfg.Auth.JWTSecret, cfg.Auth.APIKeyHeader)
		if tenantID != "" {
			// Set tenant ID for the repositories
			accountRepo.SetTenantID(tenantID)
			entryRepo.SetTenantID(tenantID)

			// Also set in context for the resolver
			ctx = graphql.GetTenantIDContext(ctx, tenantID)
		}

		// Create a new request with the updated context
		newReq := r.WithContext(ctx)
		gqlHandler.ServeHTTP(w, newReq)
	})

	// Enable GraphQL Playground in development mode
	if cfg.App.Env == "development" {
		log.Printf("GraphQL Playground available at http://%s:%d/", cfg.App.Host, cfg.App.Port)
		http.Handle("/", playground.Handler("Journal API Playground", "/graphql"))
	}

	// GraphQL endpoint with authentication
	http.Handle("/graphql", handlerWithAuth)

	addr := fmt.Sprintf("%s:%d", cfg.App.Host, cfg.App.Port)
	log.Fatal(http.ListenAndServe(addr, nil))
}

// extractTenantID extracts tenant ID from JWT or API Key header
func extractTenantID(r *http.Request, jwtSecret, apiKeyHeader string) string {
	// Check Authorization header for JWT
	authHeader := r.Header.Get("Authorization")
	authPreview := authHeader
	if len(authHeader) > 50 {
		authPreview = authHeader[:50]
	}
	log.Printf("Auth header: %s", authPreview)
	if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
		token := authHeader[7:]
		tokenPreview := token
		if len(token) > 50 {
			tokenPreview = token[:50]
		}
		log.Printf("Extracted token: %s...", tokenPreview)
		tenantID, err := graphql.ParseJWT(token, jwtSecret)
		log.Printf("JWT parse result: tenantID=%s, err=%v", tenantID, err)
		if err == nil && tenantID != "" {
			return tenantID
		}
	}

	// Check API Key header
	apiKey := r.Header.Get(apiKeyHeader)
	log.Printf("API Key header: %s", apiKey)
	if apiKey != "" {
		tenantID, err := graphql.LookupTenantByAPIKey(apiKey)
		log.Printf("API Key lookup: tenantID=%s, err=%v", tenantID, err)
		if err == nil && tenantID != "" {
			return tenantID
		}
	}

	return ""
}

// init is a placeholder for any initialization code
func init() {
	// Prevent unused import warning
	_ = context.Background()
}
