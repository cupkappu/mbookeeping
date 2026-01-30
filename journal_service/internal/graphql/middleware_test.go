package graphql

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetTenantID(t *testing.T) {
	t.Run("returns tenant ID from context", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), TenantIDKey, "tenant-123")
		tenantID := GetTenantID(ctx)

		assert.Equal(t, "tenant-123", tenantID)
	})

	t.Run("returns empty string when not in context", func(t *testing.T) {
		tenantID := GetTenantID(context.Background())

		assert.Equal(t, "", tenantID)
	})

	t.Run("returns empty string for nil value", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), TenantIDKey, nil)
		tenantID := GetTenantID(ctx)

		assert.Equal(t, "", tenantID)
	})
}

func TestGetTenantIDContext(t *testing.T) {
	t.Run("creates context with tenant ID", func(t *testing.T) {
		ctx := GetTenantIDContext(context.Background(), "tenant-456")

		tenantID := GetTenantID(ctx)
		assert.Equal(t, "tenant-456", tenantID)
	})
}

func TestParseJWT(t *testing.T) {
	t.Run("parses valid JWT token", func(t *testing.T) {
		// Create a valid JWT token
		claims := &Claims{
			TenantID: "test-tenant",
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
				IssuedAt:  jwt.NewNumericDate(time.Now()),
			},
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		tokenString, err := token.SignedString([]byte("test-secret"))
		require.NoError(t, err)

		tenantID, err := ParseJWT(tokenString, "test-secret")

		require.NoError(t, err)
		assert.Equal(t, "test-tenant", tenantID)
	})

	t.Run("returns error for invalid token", func(t *testing.T) {
		tenantID, err := ParseJWT("invalid-token", "test-secret")

		require.Error(t, err)
		assert.Equal(t, "", tenantID)
	})

	t.Run("returns error for wrong secret", func(t *testing.T) {
		claims := &Claims{
			TenantID: "test-tenant",
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			},
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		tokenString, err := token.SignedString([]byte("wrong-secret"))
		require.NoError(t, err)

		tenantID, err := ParseJWT(tokenString, "test-secret")

		require.Error(t, err)
		assert.Equal(t, "", tenantID)
	})

	t.Run("returns error for expired token", func(t *testing.T) {
		claims := &Claims{
			TenantID: "test-tenant",
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
				IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
			},
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		tokenString, err := token.SignedString([]byte("test-secret"))
		require.NoError(t, err)

		tenantID, err := ParseJWT(tokenString, "test-secret")

		require.Error(t, err)
		assert.Equal(t, "", tenantID)
	})
}

func TestLookupTenantByAPIKey(t *testing.T) {
	t.Run("returns API key as tenant ID", func(t *testing.T) {
		tenantID, err := LookupTenantByAPIKey("api-key-123")

		require.NoError(t, err)
		assert.Equal(t, "api-key-123", tenantID)
	})

	t.Run("returns empty for empty API key", func(t *testing.T) {
		tenantID, err := LookupTenantByAPIKey("")

		require.NoError(t, err)
		assert.Equal(t, "", tenantID)
	})
}

func TestAuthMiddleware(t *testing.T) {
	t.Run("sets tenant ID from JWT", func(t *testing.T) {
		// Create a valid JWT
		claims := &Claims{
			TenantID: "jwt-tenant",
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			},
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		tokenString, _ := token.SignedString([]byte("test-secret"))

		middleware := AuthMiddleware("test-secret", "X-API-Key")
		handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tenantID := GetTenantID(r.Context())
			w.Write([]byte(tenantID))
		}))

		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set("Authorization", "Bearer "+tokenString)
		rr := httptest.NewRecorder()

		handler.ServeHTTP(rr, req)

		assert.Equal(t, "jwt-tenant", rr.Body.String())
	})

	t.Run("sets tenant ID from API key", func(t *testing.T) {
		middleware := AuthMiddleware("test-secret", "X-API-Key")
		handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tenantID := GetTenantID(r.Context())
			w.Write([]byte(tenantID))
		}))

		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set("X-API-Key", "api-key-tenant")
		rr := httptest.NewRecorder()

		handler.ServeHTTP(rr, req)

		assert.Equal(t, "api-key-tenant", rr.Body.String())
	})

	t.Run("prefers JWT over API key", func(t *testing.T) {
		claims := &Claims{
			TenantID: "jwt-tenant",
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			},
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		tokenString, _ := token.SignedString([]byte("test-secret"))

		middleware := AuthMiddleware("test-secret", "X-API-Key")
		handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tenantID := GetTenantID(r.Context())
			w.Write([]byte(tenantID))
		}))

		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set("Authorization", "Bearer "+tokenString)
		req.Header.Set("X-API-Key", "api-key-tenant")
		rr := httptest.NewRecorder()

		handler.ServeHTTP(rr, req)

		assert.Equal(t, "jwt-tenant", rr.Body.String())
	})

	t.Run("continues without tenant ID for invalid JWT", func(t *testing.T) {
		middleware := AuthMiddleware("test-secret", "X-API-Key")
		handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tenantID := GetTenantID(r.Context())
			w.Write([]byte(tenantID))
		}))

		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set("Authorization", "Bearer invalid-token")
		rr := httptest.NewRecorder()

		handler.ServeHTTP(rr, req)

		assert.Equal(t, "", rr.Body.String())
	})
}

func TestClaims(t *testing.T) {
	t.Run("Claims structure works correctly", func(t *testing.T) {
		claims := &Claims{
			TenantID: "tenant-789",
			RegisteredClaims: jwt.RegisteredClaims{
				Subject:   "user-123",
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			},
		}

		assert.Equal(t, "tenant-789", claims.TenantID)
		assert.Equal(t, "user-123", claims.Subject)
	})
}
