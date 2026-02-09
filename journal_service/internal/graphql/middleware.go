package graphql

import (
	"context"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const TenantIDKey contextKey = "tenantID"

// Claims represents the JWT claims structure
type Claims struct {
	TenantID string `json:"tenant_id"`
	jwt.RegisteredClaims
}

func GetTenantID(ctx context.Context) string {
	if id := ctx.Value(TenantIDKey); id != nil {
		return id.(string)
	}
	return ""
}

// AuthMiddleware extracts tenant info from JWT or API Key
func AuthMiddleware(jwtSecret, apiKeyHeader string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			var tenantID string
			var authErr error

			// Try JWT from Authorization header first
			authHeader := r.Header.Get("Authorization")
			if strings.HasPrefix(authHeader, "Bearer ") {
				token := strings.TrimPrefix(authHeader, "Bearer ")
				tenantID, authErr = parseJWT(token, jwtSecret)
			}

			// If no JWT, try API Key
			if tenantID == "" && authErr == nil {
				apiKey := r.Header.Get(apiKeyHeader)
				if apiKey != "" {
					tenantID, authErr = LookupTenantByAPIKey(apiKey)
				}
			}

			// Reject request if no valid authentication
			if tenantID == "" {
				w.WriteHeader(http.StatusUnauthorized)
				w.Write([]byte(`{"error": "unauthorized", "message": "valid authentication required"}`))
				return
			}

			ctx = context.WithValue(ctx, TenantIDKey, tenantID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func parseJWT(token, secret string) (string, error) {
	// Parse and validate JWT token
	claims := &Claims{}
	tokenObj, err := jwt.ParseWithClaims(token, claims, func(token *jwt.Token) (interface{}, error) {
		// Validate signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(secret), nil
	})

	if err != nil {
		return "", err
	}

	if !tokenObj.Valid {
		return "", jwt.ErrSignatureInvalid
	}

	return claims.TenantID, nil
}

// ParseJWT is an exported wrapper for parseJWT
func ParseJWT(token, secret string) (string, error) {
	return parseJWT(token, secret)
}

// GetTenantIDContext returns a context with the tenant ID set
func GetTenantIDContext(ctx context.Context, tenantID string) context.Context {
	return context.WithValue(ctx, TenantIDKey, tenantID)
}

// LookupTenantByAPIKey looks up a tenant by API key
func LookupTenantByAPIKey(apiKey string) (string, error) {
	// For testing purposes, treat the API key as the tenant ID
	// In production, this would query a database or cache
	if apiKey == "" {
		return "", nil
	}
	// Return the API key itself as tenant ID for simple testing
	return apiKey, nil
}
