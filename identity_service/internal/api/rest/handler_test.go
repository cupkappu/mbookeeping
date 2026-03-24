package rest

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"identity_service/internal/models"
	"identity_service/internal/repository"
	"identity_service/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// MockUserRepository and MockTenantRepository are re-exported from repository package
type MockUserRepository = repository.MockUserRepository
type MockTenantRepository = repository.MockTenantRepository

func newTestHandler() (*Handler, *MockUserRepository, *MockTenantRepository, *service.JWTService) {
	logger := zap.NewNop()
	userRepo := repository.NewMockUserRepository()
	tenantRepo := repository.NewMockTenantRepository()
	jwtService := service.NewJWTService("test-secret-key", time.Hour)
	bcryptCost := 4

	handler := NewHandler(userRepo, tenantRepo, jwtService, bcryptCost, logger)
	return handler, userRepo, tenantRepo, jwtService
}

func TestHealth(t *testing.T) {
	handler, _, _, _ := newTestHandler()
	router := chi.NewMux()
	handler.RegisterRoutes(router)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, "healthy", resp["status"])
}

func TestRegister_Validation(t *testing.T) {
	handler, _, _, _ := newTestHandler()
	router := chi.NewMux()
	handler.RegisterRoutes(router)

	tests := []struct {
		name       string
		body       map[string]interface{}
		wantStatus int
		wantErr    string
	}{
		{
			name:       "missing email",
			body:       map[string]interface{}{"password": "Password123"},
			wantStatus: http.StatusBadRequest,
			wantErr:    "email and password are required",
		},
		{
			name:       "missing password",
			body:       map[string]interface{}{"email": "test@example.com"},
			wantStatus: http.StatusBadRequest,
			wantErr:    "email and password are required",
		},
		{
			name:       "password too short",
			body:       map[string]interface{}{"email": "test@example.com", "password": "short"},
			wantStatus: http.StatusBadRequest,
			wantErr:    "password must be at least 8 characters",
		},
		{
			name:       "password without uppercase",
			body:       map[string]interface{}{"email": "test@example.com", "password": "password123"},
			wantStatus: http.StatusBadRequest,
			wantErr:    "password must contain uppercase, lowercase, and digit",
		},
		{
			name:       "password without lowercase",
			body:       map[string]interface{}{"email": "test@example.com", "password": "PASSWORD123"},
			wantStatus: http.StatusBadRequest,
			wantErr:    "password must contain uppercase, lowercase, and digit",
		},
		{
			name:       "password without digit",
			body:       map[string]interface{}{"email": "test@example.com", "password": "PasswordABC"},
			wantStatus: http.StatusBadRequest,
			wantErr:    "password must contain uppercase, lowercase, and digit",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, _ := json.Marshal(tt.body)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.wantStatus, w.Code)
			var resp ErrorResponse
			err := json.Unmarshal(w.Body.Bytes(), &resp)
			require.NoError(t, err)
			assert.Contains(t, resp.Error, tt.wantErr)
		})
	}
}

func TestRegister_Success(t *testing.T) {
	handler, userRepo, tenantRepo, _ := newTestHandler()
	router := chi.NewMux()
	handler.RegisterRoutes(router)

	body := map[string]interface{}{
		"email":       "newuser@example.com",
		"password":    "SecurePass123",
		"tenant_name": "Test Tenant",
	}
	bodyBytes, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	var resp AuthResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.NotEmpty(t, resp.Token)
	assert.NotEmpty(t, resp.User.(map[string]interface{})["id"])
	assert.NotEmpty(t, resp.User.(map[string]interface{})["tenant_id"])
	assert.Equal(t, "", resp.User.(map[string]interface{})["name"])
	assert.Equal(t, "HKD", resp.User.(map[string]interface{})["preferred_currency"])

	// Verify user was created
	_, err = userRepo.GetByEmail("newuser@example.com")
	assert.NoError(t, err)
	_, err = tenantRepo.GetByName("Test Tenant")
	assert.NoError(t, err)
}

func TestRegister_DuplicateEmailRejectedBeforeTenantCreation(t *testing.T) {
	handler, userRepo, tenantRepo, _ := newTestHandler()
	router := chi.NewMux()
	handler.RegisterRoutes(router)

	tenant := repository.NewTenant("existing")
	require.NoError(t, tenantRepo.Create(tenant))

	passwordHash, err := service.HashPassword("SecurePass123", 4)
	require.NoError(t, err)
	require.NoError(t, userRepo.Create(repository.NewUser("dupe@example.com", passwordHash, tenant.ID)))

	body := map[string]interface{}{
		"email":       " dupe@example.com ",
		"password":    "SecurePass123",
		"tenant_name": "Should Not Exist",
	}
	bodyBytes, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusConflict, w.Code)
	var resp ErrorResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "email already in use", resp.Error)
	_, err = tenantRepo.GetByName("Should Not Exist")
	assert.Error(t, err)
}

func TestRegister_NormalizesEmail(t *testing.T) {
	handler, userRepo, _, _ := newTestHandler()
	router := chi.NewMux()
	handler.RegisterRoutes(router)

	body := map[string]interface{}{
		"email":    " NewUser@Example.com ",
		"password": "SecurePass123",
	}
	bodyBytes, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	_, err := userRepo.GetByEmail("newuser@example.com")
	assert.NoError(t, err)
}

func TestLogin_Validation(t *testing.T) {
	handler, _, _, _ := newTestHandler()
	router := chi.NewMux()
	handler.RegisterRoutes(router)

	tests := []struct {
		name       string
		body       map[string]interface{}
		wantStatus int
		wantErr    string
	}{
		{
			name:       "missing email",
			body:       map[string]interface{}{"password": "Password123"},
			wantStatus: http.StatusBadRequest,
			wantErr:    "email and password are required",
		},
		{
			name:       "missing password",
			body:       map[string]interface{}{"email": "test@example.com"},
			wantStatus: http.StatusBadRequest,
			wantErr:    "email and password are required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, _ := json.Marshal(tt.body)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.wantStatus, w.Code)
			var resp ErrorResponse
			err := json.Unmarshal(w.Body.Bytes(), &resp)
			require.NoError(t, err)
			assert.Contains(t, resp.Error, tt.wantErr)
		})
	}
}

func TestLogin_UserNotFound(t *testing.T) {
	handler, _, _, _ := newTestHandler()
	router := chi.NewMux()
	handler.RegisterRoutes(router)

	body := map[string]interface{}{
		"email":    "nonexistent@example.com",
		"password": "Password123",
	}
	bodyBytes, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	var resp ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, "invalid credentials", resp.Error)
}

func TestLogin_Success(t *testing.T) {
	handler, userRepo, tenantRepo, jwtService := newTestHandler()
	router := chi.NewMux()
	handler.RegisterRoutes(router)

	// Create test user first
	tenant := repository.NewTenant("test")
	_ = tenantRepo.Create(tenant)
	passwordHash, _ := service.HashPassword("SecurePass123", 4)
	user := repository.NewUser("test@example.com", passwordHash, tenant.ID)
	user.Status = models.UserStatusActive
	_ = userRepo.Create(user)

	body := map[string]interface{}{
		"email":    "test@example.com",
		"password": "SecurePass123",
	}
	bodyBytes, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp AuthResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.NotEmpty(t, resp.Token)

	// Verify token is valid
	claims, err := jwtService.ValidateToken(resp.Token)
	require.NoError(t, err)
	assert.Equal(t, user.ID, claims.UserID)
	assert.Equal(t, user.Email, claims.Email)
}

func TestLogin_InvalidPassword(t *testing.T) {
	handler, userRepo, tenantRepo, _ := newTestHandler()
	router := chi.NewMux()
	handler.RegisterRoutes(router)

	// Create test user
	tenant := repository.NewTenant("test2")
	_ = tenantRepo.Create(tenant)
	passwordHash, _ := service.HashPassword("CorrectPass123", 4)
	user := repository.NewUser("wrongpass@example.com", passwordHash, tenant.ID)
	user.Status = models.UserStatusActive
	_ = userRepo.Create(user)

	body := map[string]interface{}{
		"email":    "wrongpass@example.com",
		"password": "WrongPassword456",
	}
	bodyBytes, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	var resp ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, "invalid credentials", resp.Error)
}

func TestMe_NoToken(t *testing.T) {
	handler, _, _, _ := newTestHandler()
	router := chi.NewMux()
	handler.RegisterRoutes(router)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	var resp ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, "no token provided", resp.Error)
}

func TestMe_InvalidToken(t *testing.T) {
	handler, _, _, _ := newTestHandler()
	router := chi.NewMux()
	handler.RegisterRoutes(router)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.Header.Set("Authorization", "Bearer invalid-token")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestMe_Success(t *testing.T) {
	handler, userRepo, tenantRepo, _ := newTestHandler()
	router := chi.NewMux()
	handler.RegisterRoutes(router)

	// Create test user and token
	tenant := repository.NewTenant("me-test")
	_ = tenantRepo.Create(tenant)
	passwordHash, _ := service.HashPassword("Password123", 4)
	user := repository.NewUser("me@example.com", passwordHash, tenant.ID)
	user.Status = models.UserStatusActive
	_ = userRepo.Create(user)

	token, _ := handler.jwtService.GenerateToken(user.ID, user.TenantID, user.Email)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, user.ID, resp["id"])
	assert.Equal(t, user.Email, resp["email"])
	assert.Equal(t, user.Name, resp["name"])
	assert.Equal(t, user.PreferredCurrency, resp["preferred_currency"])
	assert.Equal(t, string(user.Status), resp["status"])
}

func TestUpdateProfile_Success(t *testing.T) {
	handler, userRepo, tenantRepo, _ := newTestHandler()
	router := chi.NewMux()
	handler.RegisterRoutes(router)

	tenant := repository.NewTenant("profile-test")
	_ = tenantRepo.Create(tenant)
	passwordHash, _ := service.HashPassword("Password123", 4)
	user := repository.NewUser("profile@example.com", passwordHash, tenant.ID)
	user.Status = models.UserStatusActive
	_ = userRepo.Create(user)

	token, _ := handler.jwtService.GenerateToken(user.ID, user.TenantID, user.Email)
	body := map[string]interface{}{
		"email":              "profile@example.com",
		"name":               "Alice",
		"preferred_currency": "usd",
	}
	bodyBytes, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPut, "/api/v1/auth/profile", bytes.NewReader(bodyBytes))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, "Alice", resp["name"])
	assert.Equal(t, "USD", resp["preferred_currency"])
}

func TestUpdateProfile_InvalidCurrency(t *testing.T) {
	handler, userRepo, tenantRepo, _ := newTestHandler()
	router := chi.NewMux()
	handler.RegisterRoutes(router)

	tenant := repository.NewTenant("profile-test-invalid")
	_ = tenantRepo.Create(tenant)
	passwordHash, _ := service.HashPassword("Password123", 4)
	user := repository.NewUser("profile-invalid@example.com", passwordHash, tenant.ID)
	user.Status = models.UserStatusActive
	_ = userRepo.Create(user)

	token, _ := handler.jwtService.GenerateToken(user.ID, user.TenantID, user.Email)
	body := map[string]interface{}{
		"email":              "profile-invalid@example.com",
		"name":               "Alice",
		"preferred_currency": "US",
	}
	bodyBytes, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPut, "/api/v1/auth/profile", bytes.NewReader(bodyBytes))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	var resp ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, "preferred_currency must be a 3-letter uppercase code", resp.Error)
}

func TestValidateToken_Invalid(t *testing.T) {
	handler, _, _, _ := newTestHandler()
	router := chi.NewMux()
	handler.RegisterRoutes(router)

	body := map[string]interface{}{"token": "invalid-token"}
	bodyBytes, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/validate", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, false, resp["valid"])
}

func TestValidateToken_Valid(t *testing.T) {
	handler, userRepo, tenantRepo, _ := newTestHandler()
	router := chi.NewMux()
	handler.RegisterRoutes(router)

	// Create test user and token
	tenant := repository.NewTenant("validate-test")
	_ = tenantRepo.Create(tenant)
	passwordHash, _ := service.HashPassword("Password123", 4)
	user := repository.NewUser("validate@example.com", passwordHash, tenant.ID)
	user.Status = models.UserStatusActive
	_ = userRepo.Create(user)

	token, _ := handler.jwtService.GenerateToken(user.ID, user.TenantID, user.Email)

	body := map[string]interface{}{"token": token}
	bodyBytes, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/validate", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, true, resp["valid"])
}

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name    string
		pwd     string
		wantErr bool
	}{
		{"valid password", "SecurePass123", false},
		{"too short", "Short1", true},
		{"no uppercase", "lowercase123", true},
		{"no lowercase", "UPPERCASE123", true},
		{"no digit", "NoDigitsHere", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validatePassword(tt.pwd)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
