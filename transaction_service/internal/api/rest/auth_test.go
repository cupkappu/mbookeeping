package rest

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJWTAuthMiddleware(t *testing.T) {
	secret := "dev-jwt-secret-for-local-development-only"
	validator := NewJWTValidator(secret)
	userID := uuid.New()
	tenantID := uuid.New()

	t.Run("accepts valid token and injects auth context", func(t *testing.T) {
		token := mustGenerateRESTToken(t, secret, userID.String(), tenantID.String(), time.Now().Add(time.Hour), defaultJWTAudience)
		req := httptest.NewRequest(http.MethodGet, "/api/v1/transactions", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()

		validator.JWTAuthMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotTenantID, ok := r.Context().Value("tenant_id").(uuid.UUID)
			require.True(t, ok)
			assert.Equal(t, tenantID, gotTenantID)

			gotUserID, ok := r.Context().Value("user_id").(uuid.UUID)
			require.True(t, ok)
			assert.Equal(t, userID, gotUserID)

			w.WriteHeader(http.StatusNoContent)
		})).ServeHTTP(rec, req)

		assert.Equal(t, http.StatusNoContent, rec.Code)
	})

	t.Run("rejects missing authorization header", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/transactions", nil)
		rec := httptest.NewRecorder()

		validator.JWTAuthMiddleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			t.Fatal("next handler should not be called")
		})).ServeHTTP(rec, req)

		assert.Equal(t, http.StatusUnauthorized, rec.Code)
		assert.Contains(t, rec.Body.String(), "missing authorization header")
	})

	t.Run("rejects invalid authorization header format", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/transactions", nil)
		req.Header.Set("Authorization", "Token not-a-bearer")
		rec := httptest.NewRecorder()

		validator.JWTAuthMiddleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			t.Fatal("next handler should not be called")
		})).ServeHTTP(rec, req)

		assert.Equal(t, http.StatusUnauthorized, rec.Code)
		assert.Contains(t, rec.Body.String(), "invalid authorization header format")
	})

	t.Run("rejects expired token", func(t *testing.T) {
		token := mustGenerateRESTToken(t, secret, userID.String(), tenantID.String(), time.Now().Add(-time.Hour), defaultJWTAudience)
		req := httptest.NewRequest(http.MethodGet, "/api/v1/transactions", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()

		validator.JWTAuthMiddleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			t.Fatal("next handler should not be called")
		})).ServeHTTP(rec, req)

		assert.Equal(t, http.StatusUnauthorized, rec.Code)
		assert.Contains(t, rec.Body.String(), "invalid token")
	})

	t.Run("rejects invalid user_id claim", func(t *testing.T) {
		token := mustGenerateRESTToken(t, secret, "not-a-uuid", tenantID.String(), time.Now().Add(time.Hour), defaultJWTAudience)
		req := httptest.NewRequest(http.MethodGet, "/api/v1/transactions", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()

		validator.JWTAuthMiddleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			t.Fatal("next handler should not be called")
		})).ServeHTTP(rec, req)

		assert.Equal(t, http.StatusUnauthorized, rec.Code)
		assert.Contains(t, rec.Body.String(), "invalid user_id in token")
	})

	t.Run("rejects invalid tenant_id claim", func(t *testing.T) {
		token := mustGenerateRESTToken(t, secret, userID.String(), "not-a-uuid", time.Now().Add(time.Hour), defaultJWTAudience)
		req := httptest.NewRequest(http.MethodGet, "/api/v1/transactions", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()

		validator.JWTAuthMiddleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			t.Fatal("next handler should not be called")
		})).ServeHTTP(rec, req)

		assert.Equal(t, http.StatusUnauthorized, rec.Code)
		assert.Contains(t, rec.Body.String(), "invalid tenant_id in token")
	})

	t.Run("rejects token with wrong audience", func(t *testing.T) {
		token := mustGenerateRESTToken(t, secret, userID.String(), tenantID.String(), time.Now().Add(time.Hour), "wrong-audience")
		req := httptest.NewRequest(http.MethodGet, "/api/v1/transactions", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()

		validator.JWTAuthMiddleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			t.Fatal("next handler should not be called")
		})).ServeHTTP(rec, req)

		assert.Equal(t, http.StatusUnauthorized, rec.Code)
		assert.Contains(t, rec.Body.String(), "invalid token")
	})
}

func TestRequestIdentityExtractionRejectsSpoofedHeaders(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/transactions", nil)
	req.Header.Set("X-Tenant-ID", uuid.New().String())
	req.Header.Set("X-User-ID", uuid.New().String())

	_, err := tenantIDFromRequest(req)
	require.Error(t, err)
	assert.Equal(t, "missing tenant id", err.Error())

	_, _, err = authenticatedIDsFromRequest(req)
	require.Error(t, err)
	assert.Equal(t, "missing tenant id", err.Error())
}

func TestRequestIdentityExtractionRejectsInvalidContextValues(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/transactions", nil)
	req = req.WithContext(context.WithValue(req.Context(), "tenant_id", "not-a-uuid"))

	_, err := tenantIDFromRequest(req)
	require.Error(t, err)
	assert.Equal(t, "invalid tenant id", err.Error())

	req = httptest.NewRequest(http.MethodGet, "/api/v1/transactions", nil)
	req = req.WithContext(context.WithValue(req.Context(), "tenant_id", uuid.New()))
	req = req.WithContext(context.WithValue(req.Context(), "user_id", "not-a-uuid"))

	_, _, err = authenticatedIDsFromRequest(req)
	require.Error(t, err)
	assert.Equal(t, "invalid user id", err.Error())
}

func mustGenerateRESTToken(t *testing.T, secret, userID, tenantID string, exp time.Time, audience string) string {
	t.Helper()

	claims := Claims{
		UserID:   userID,
		TenantID: tenantID,
		Email:    "test@example.com",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(exp),
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-time.Minute)),
			NotBefore: jwt.NewNumericDate(time.Now().Add(-time.Minute)),
			Issuer:    defaultJWTIssuer,
			Subject:   userID,
			Audience:  jwt.ClaimStrings{audience},
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(secret))
	require.NoError(t, err)
	return signed
}
