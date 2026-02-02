package e2e

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"admin_service/internal/api/rest"
	"admin_service/internal/repository"
	"admin_service/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func newTestHandler() *rest.Handler {
	logger := zap.NewNop()

	// Create mock repositories
	mockRoleRepo := repository.NewMockRoleRepository()
	mockTenantRepo := repository.NewMockTenantRepository()
	mockAuditRepo := repository.NewMockAuditLogRepository()

	// Create services with mock repositories
	rbacService := service.NewRBACService(mockRoleRepo, nil, logger)
	tenantService := service.NewTenantService(mockTenantRepo, logger)
	auditService := service.NewAuditService(mockAuditRepo, logger)

	return rest.NewHandler(rbacService, tenantService, auditService, logger)
}

func TestHealthEndpoint(t *testing.T) {
	handler := newTestHandler()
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

func TestListRolesEndpoint(t *testing.T) {
	handler := newTestHandler()
	router := chi.NewMux()
	handler.RegisterRoutes(router)

	// The mock repository returns empty list for non-existent tenant
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/roles?tenant_id=test", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Should return empty roles array, not error
	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.NotNil(t, resp["roles"])
}

func TestCreateTenantEndpoint(t *testing.T) {
	handler := newTestHandler()
	router := chi.NewMux()
	handler.RegisterRoutes(router)

	body := map[string]interface{}{
		"name": "Test Company",
		"plan": "premium",
	}
	bodyBytes, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/tenants", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestAuditLogsEndpoint(t *testing.T) {
	handler := newTestHandler()
	router := chi.NewMux()
	handler.RegisterRoutes(router)

	// Audit logs require tenant_id
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/audit-logs?tenant_id=test", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestListUsersEndpoint(t *testing.T) {
	handler := newTestHandler()
	router := chi.NewMux()
	handler.RegisterRoutes(router)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/users", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.NotNil(t, resp)
}
