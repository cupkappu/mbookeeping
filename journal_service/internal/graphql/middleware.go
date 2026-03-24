package graphql

import (
	"context"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const TenantIDKey contextKey = "tenantID"

const (
	defaultJWTIssuer   = "identity_service"
	defaultJWTAudience = "accounting_services"
)

// Claims represents the JWT claims structure
type Claims struct {
	TenantID string `json:"tenant_id"`
	jwt.RegisteredClaims
}

func GetTenantID(ctx context.Context) string {
	if id := ctx.Value(TenantIDKey); id != nil {
		if s, ok := id.(string); ok {
			return s
		}
	}
	return ""
}

// AuthMiddleware extracts tenant info from JWT
func AuthMiddleware(jwtSecret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			var tenantID string

			// Extract JWT from Authorization header
			authHeader := r.Header.Get("Authorization")
			if strings.HasPrefix(authHeader, "Bearer ") {
				token := strings.TrimPrefix(authHeader, "Bearer ")
				var err error
				tenantID, err = parseJWT(token, jwtSecret)
				if err != nil {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusUnauthorized)
					w.Write([]byte(`{"error": "unauthorized", "message": "invalid JWT token"}`))
					return
				}
			}

			// Reject request if no valid authentication
			if tenantID == "" {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				w.Write([]byte(`{"error": "unauthorized", "message": "valid JWT authentication required"}`))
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
	}, jwt.WithAudience(defaultJWTAudience), jwt.WithIssuer(defaultJWTIssuer))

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
