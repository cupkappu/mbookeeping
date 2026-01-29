package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/mbookeeping/journal_service/internal/config"
	"github.com/mbookeeping/journal_service/internal/graphql"
	"github.com/mbookeeping/journal_service/internal/repository"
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

	// Initialize GraphQL handler
	gqlHandler := graphql.NewHandler(accountRepo, entryRepo)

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
	if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
		token := authHeader[7:]
		tenantID, err := graphql.ParseJWT(token, jwtSecret)
		if err == nil && tenantID != "" {
			return tenantID
		}
	}

	// Check API Key header
	apiKey := r.Header.Get(apiKeyHeader)
	if apiKey != "" {
		tenantID, err := graphql.LookupTenantByAPIKey(apiKey)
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
