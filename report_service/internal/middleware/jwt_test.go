package middleware

import (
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

	t.Run("accepts valid token and injects context", func(t *testing.T) {
		token := mustGenerateReportToken(t, secret, userID.String(), tenantID.String(), time.Now().Add(time.Hour), defaultJWTAudience)
		req := httptest.NewRequest(http.MethodGet, "/api/v1/reports/summary", nil)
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

	t.Run("rejects expired token", func(t *testing.T) {
		token := mustGenerateReportToken(t, secret, userID.String(), tenantID.String(), time.Now().Add(-time.Hour), defaultJWTAudience)
		req := httptest.NewRequest(http.MethodGet, "/api/v1/reports/summary", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()

		validator.JWTAuthMiddleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			t.Fatal("next handler should not be called")
		})).ServeHTTP(rec, req)

		assert.Equal(t, http.StatusUnauthorized, rec.Code)
		assert.Contains(t, rec.Body.String(), "Token has expired")
	})

	t.Run("rejects invalid tenant_id claim", func(t *testing.T) {
		token := mustGenerateReportToken(t, secret, userID.String(), "not-a-uuid", time.Now().Add(time.Hour), defaultJWTAudience)
		req := httptest.NewRequest(http.MethodGet, "/api/v1/reports/summary", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()

		validator.JWTAuthMiddleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			t.Fatal("next handler should not be called")
		})).ServeHTTP(rec, req)

		assert.Equal(t, http.StatusUnauthorized, rec.Code)
		assert.Contains(t, rec.Body.String(), "Invalid tenant_id in token")
	})

	t.Run("rejects token with wrong audience", func(t *testing.T) {
		token := mustGenerateReportToken(t, secret, userID.String(), tenantID.String(), time.Now().Add(time.Hour), "wrong-audience")
		req := httptest.NewRequest(http.MethodGet, "/api/v1/reports/summary", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()

		validator.JWTAuthMiddleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			t.Fatal("next handler should not be called")
		})).ServeHTTP(rec, req)

		assert.Equal(t, http.StatusUnauthorized, rec.Code)
		assert.Contains(t, rec.Body.String(), "Invalid token")
	})
}

func mustGenerateReportToken(t *testing.T, secret, userID, tenantID string, exp time.Time, audience string) string {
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
