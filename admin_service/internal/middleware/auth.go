package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"admin_service/internal/client"
)

type contextKey string

const (
	UserIDKey   contextKey = "user_id"
	TenantIDKey contextKey = "tenant_id"
	EmailKey    contextKey = "email"
	RoleIDKey   contextKey = "role_id"
)

var (
	ErrNoToken             = errors.New("no token provided")
	ErrInvalidToken        = errors.New("invalid token")
	ErrExpiredToken        = errors.New("token has expired")
	ErrIdentityUnreachable = errors.New("identity service unreachable")
)

type IdentityClient interface {
	ValidateToken(ctx context.Context, token string) (*client.IdentityClaims, error)
}

func AuthMiddleware(identityClient IdentityClient) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := extractToken(r)
			if token == "" {
				http.Error(w, "no token provided", http.StatusUnauthorized)
				return
			}

			claims, err := identityClient.ValidateToken(r.Context(), token)
			if err != nil {
				if errors.Is(err, client.ErrInvalidToken) {
					http.Error(w, "invalid token", http.StatusUnauthorized)
					return
				}
				http.Error(w, "authentication service unavailable", http.StatusServiceUnavailable)
				return
			}

			ctx := r.Context()
			ctx = context.WithValue(ctx, UserIDKey, claims.UserID)
			ctx = context.WithValue(ctx, TenantIDKey, claims.TenantID)
			ctx = context.WithValue(ctx, EmailKey, claims.Email)
			ctx = context.WithValue(ctx, RoleIDKey, claims.RoleID)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func extractToken(r *http.Request) string {
	auth := r.Header.Get("Authorization")
	if len(auth) > 7 && auth[:7] == "Bearer " {
		return auth[7:]
	}
	return ""
}

func GetUserID(ctx context.Context) string {
	if v := ctx.Value(UserIDKey); v != nil {
		return v.(string)
	}
	return ""
}

func GetTenantID(ctx context.Context) string {
	if v := ctx.Value(TenantIDKey); v != nil {
		return v.(string)
	}
	return ""
}

func GetEmail(ctx context.Context) string {
	if v := ctx.Value(EmailKey); v != nil {
		return v.(string)
	}
	return ""
}

func GetRoleID(ctx context.Context) string {
	if v := ctx.Value(RoleIDKey); v != nil {
		return v.(string)
	}
	return ""
}

func RequirePermission(permission string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			permissions := ctx.Value("permissions")

			if permissions == nil {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}

			permList, ok := permissions.([]string)
			if !ok {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}

			hasPerm := false
			for _, p := range permList {
				if p == permission || p == "*:*" {
					hasPerm = true
					break
				}
				parts := strings.SplitN(p, ":", 2)
				if len(parts) == 2 {
					resource, action := parts[0], parts[1]
					permParts := strings.SplitN(permission, ":", 2)
					if len(permParts) == 2 {
						pResource, pAction := permParts[0], permParts[1]
						if resource == pResource && (action == pAction || action == "*") {
							hasPerm = true
							break
						}
					}
				}
			}

			if !hasPerm {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func TenantScopeMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			tenantID := GetTenantID(ctx)

			if tenantID == "" {
				http.Error(w, "tenant not found in context", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
