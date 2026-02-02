package service

import (
	"testing"
	"time"

	"admin_service/internal/models"
	"admin_service/internal/repository"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func newTestLogger() *zap.Logger {
	return zap.NewNop()
}

func TestRBACService_CreateRole(t *testing.T) {
	logger := newTestLogger()
	mockRoleRepo := repository.NewMockRoleRepository()
	rbacService := NewRBACService(mockRoleRepo, repository.PermissionRepositoryInterface(nil), logger)

	role, err := rbacService.CreateRole("admin", "Administrator", "Super admin role", "tenant-1")
	require.NoError(t, err)
	assert.NotEmpty(t, role.ID)
	assert.Equal(t, "admin", role.Code)
	assert.Equal(t, "Administrator", role.Name)
	assert.Equal(t, "tenant-1", role.TenantID)
	assert.Equal(t, models.RoleStatusActive, role.Status)
}

func TestRBACService_CreateRole_DuplicateCode(t *testing.T) {
	logger := newTestLogger()
	mockRoleRepo := repository.NewMockRoleRepository()
	rbacService := NewRBACService(mockRoleRepo, repository.PermissionRepositoryInterface(nil), logger)

	_, err := rbacService.CreateRole("admin", "Administrator", "", "tenant-1")
	require.NoError(t, err)

	_, err = rbacService.CreateRole("admin", "Another Admin", "", "tenant-1")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "already exists")
}

func TestRBACService_GetRole(t *testing.T) {
	logger := newTestLogger()
	mockRoleRepo := repository.NewMockRoleRepository()
	rbacService := NewRBACService(mockRoleRepo, repository.PermissionRepositoryInterface(nil), logger)

	created, err := rbacService.CreateRole("admin", "Administrator", "", "tenant-1")
	require.NoError(t, err)

	retrieved, err := rbacService.GetRole(created.ID)
	require.NoError(t, err)
	assert.Equal(t, created.ID, retrieved.ID)
	assert.Equal(t, "admin", retrieved.Code)
}

func TestRBACService_GetRole_NotFound(t *testing.T) {
	logger := newTestLogger()
	mockRoleRepo := repository.NewMockRoleRepository()
	rbacService := NewRBACService(mockRoleRepo, repository.PermissionRepositoryInterface(nil), logger)

	_, err := rbacService.GetRole("non-existent")
	assert.ErrorIs(t, err, repository.ErrRoleNotFound)
}

func TestRBACService_ListRoles(t *testing.T) {
	logger := newTestLogger()
	mockRoleRepo := repository.NewMockRoleRepository()
	rbacService := NewRBACService(mockRoleRepo, repository.PermissionRepositoryInterface(nil), logger)

	_, err := rbacService.CreateRole("admin", "Administrator", "", "tenant-1")
	require.NoError(t, err)
	_, err = rbacService.CreateRole("user", "User", "", "tenant-1")
	require.NoError(t, err)
	_, err = rbacService.CreateRole("viewer", "Viewer", "", "tenant-2")
	require.NoError(t, err)

	roles, err := rbacService.ListRoles("tenant-1")
	require.NoError(t, err)
	assert.Len(t, roles, 2)
}

func TestRBACService_UpdateRole(t *testing.T) {
	logger := newTestLogger()
	mockRoleRepo := repository.NewMockRoleRepository()
	rbacService := NewRBACService(mockRoleRepo, repository.PermissionRepositoryInterface(nil), logger)

	created, err := rbacService.CreateRole("admin", "Administrator", "", "tenant-1")
	require.NoError(t, err)

	err = rbacService.UpdateRole(created.ID, "Super Admin", "Updated description")
	require.NoError(t, err)

	retrieved, err := rbacService.GetRole(created.ID)
	require.NoError(t, err)
	assert.Equal(t, "Super Admin", retrieved.Name)
	assert.Equal(t, "Updated description", retrieved.Description)
}

func TestRBACService_DeleteRole(t *testing.T) {
	logger := newTestLogger()
	mockRoleRepo := repository.NewMockRoleRepository()
	rbacService := NewRBACService(mockRoleRepo, repository.PermissionRepositoryInterface(nil), logger)

	created, err := rbacService.CreateRole("admin", "Administrator", "", "tenant-1")
	require.NoError(t, err)

	err = rbacService.DeleteRole(created.ID)
	require.NoError(t, err)

	_, err = rbacService.GetRole(created.ID)
	assert.ErrorIs(t, err, repository.ErrRoleNotFound)
}

func TestRBACService_AssignPermissions(t *testing.T) {
	logger := newTestLogger()
	mockRoleRepo := repository.NewMockRoleRepository()
	rbacService := NewRBACService(mockRoleRepo, repository.PermissionRepositoryInterface(nil), logger)

	created, err := rbacService.CreateRole("admin", "Administrator", "", "tenant-1")
	require.NoError(t, err)

	perms := []string{"users:read", "users:write", "roles:manage"}
	err = rbacService.AssignPermissions(created.ID, perms)
	require.NoError(t, err)

	retrieved, err := rbacService.GetRole(created.ID)
	require.NoError(t, err)
	assert.Equal(t, perms, retrieved.Permissions)
}

func TestRBACService_HasPermission(t *testing.T) {
	logger := newTestLogger()
	mockRoleRepo := repository.NewMockRoleRepository()
	rbacService := NewRBACService(mockRoleRepo, repository.PermissionRepositoryInterface(nil), logger)

	created, err := rbacService.CreateRole("admin", "Administrator", "", "tenant-1")
	require.NoError(t, err)
	err = rbacService.AssignPermissions(created.ID, []string{"users:read", "users:write"})
	require.NoError(t, err)

	hasRead, err := rbacService.HasPermission(created.ID, "users", "read")
	require.NoError(t, err)
	assert.True(t, hasRead)

	hasWrite, err := rbacService.HasPermission(created.ID, "users", "write")
	require.NoError(t, err)
	assert.True(t, hasWrite)

	hasDelete, err := rbacService.HasPermission(created.ID, "users", "delete")
	require.NoError(t, err)
	assert.False(t, hasDelete)
}

func TestTenantService_Create(t *testing.T) {
	logger := newTestLogger()
	mockTenantRepo := repository.NewMockTenantRepository()
	tenantService := NewTenantService(mockTenantRepo, logger)

	tenant, err := tenantService.Create("Test Company", models.TenantPlanBasic)
	require.NoError(t, err)
	assert.NotEmpty(t, tenant.ID)
	assert.Equal(t, "Test Company", tenant.Name)
	assert.Equal(t, models.TenantPlanBasic, tenant.Plan)
	assert.Equal(t, models.TenantStatusActive, tenant.Status)
	assert.Equal(t, 25, tenant.Settings.MaxUsers)
}

func TestTenantService_GetTenant(t *testing.T) {
	logger := newTestLogger()
	mockTenantRepo := repository.NewMockTenantRepository()
	tenantService := NewTenantService(mockTenantRepo, logger)

	created, err := tenantService.Create("Test Company", models.TenantPlanBasic)
	require.NoError(t, err)

	retrieved, err := tenantService.GetTenant(created.ID)
	require.NoError(t, err)
	assert.Equal(t, created.ID, retrieved.ID)
	assert.Equal(t, "Test Company", retrieved.Name)
}

func TestTenantService_UpdateTenant(t *testing.T) {
	logger := newTestLogger()
	mockTenantRepo := repository.NewMockTenantRepository()
	tenantService := NewTenantService(mockTenantRepo, logger)

	created, err := tenantService.Create("Test Company", models.TenantPlanBasic)
	require.NoError(t, err)

	err = tenantService.UpdateTenant(created.ID, "Updated Company")
	require.NoError(t, err)

	retrieved, err := tenantService.GetTenant(created.ID)
	require.NoError(t, err)
	assert.Equal(t, "Updated Company", retrieved.Name)
}

func TestTenantService_ChangeTenantStatus(t *testing.T) {
	logger := newTestLogger()
	mockTenantRepo := repository.NewMockTenantRepository()
	tenantService := NewTenantService(mockTenantRepo, logger)

	created, err := tenantService.Create("Test Company", models.TenantPlanBasic)
	require.NoError(t, err)
	assert.Equal(t, models.TenantStatusActive, created.Status)

	err = tenantService.ChangeTenantStatus(created.ID, models.TenantStatusSuspended)
	require.NoError(t, err)

	retrieved, err := tenantService.GetTenant(created.ID)
	require.NoError(t, err)
	assert.Equal(t, models.TenantStatusSuspended, retrieved.Status)
}

func TestTenantService_ChangeTenantPlan(t *testing.T) {
	logger := newTestLogger()
	mockTenantRepo := repository.NewMockTenantRepository()
	tenantService := NewTenantService(mockTenantRepo, logger)

	created, err := tenantService.Create("Test Company", models.TenantPlanBasic)
	require.NoError(t, err)
	assert.Equal(t, models.TenantPlanBasic, created.Plan)
	assert.Equal(t, 25, created.Settings.MaxUsers)

	err = tenantService.ChangeTenantPlan(created.ID, models.TenantPlanPremium)
	require.NoError(t, err)

	retrieved, err := tenantService.GetTenant(created.ID)
	require.NoError(t, err)
	assert.Equal(t, models.TenantPlanPremium, retrieved.Plan)
	assert.Equal(t, 100, retrieved.Settings.MaxUsers)
}

func TestAuditService_Log(t *testing.T) {
	logger := newTestLogger()
	mockAuditRepo := repository.NewMockAuditLogRepository()
	auditService := NewAuditService(mockAuditRepo, logger)

	entry := &models.AuditLog{
		ID:         "log-1",
		UserID:     "user-1",
		TenantID:   "tenant-1",
		Action:     models.AuditActionCreate,
		Resource:   "role",
		ResourceID: "role-1",
		Timestamp:  time.Now(),
	}

	err := auditService.Log(entry)
	require.NoError(t, err)
}

func TestAuditService_LogAction(t *testing.T) {
	logger := newTestLogger()
	mockAuditRepo := repository.NewMockAuditLogRepository()
	auditService := NewAuditService(mockAuditRepo, logger)

	err := auditService.LogAction("user-1", "tenant-1", models.AuditActionUpdate, "role", "role-1")
	require.NoError(t, err)
}

func TestAuditService_GetAuditLogs(t *testing.T) {
	logger := newTestLogger()
	mockAuditRepo := repository.NewMockAuditLogRepository()
	auditService := NewAuditService(mockAuditRepo, logger)

	for i := 0; i < 5; i++ {
		err := auditService.LogAction("user-1", "tenant-1", models.AuditActionRead, "resource", "")
		require.NoError(t, err)
	}

	logs, err := auditService.GetAuditLogs("tenant-1", 10, 0)
	require.NoError(t, err)
	assert.Len(t, logs, 5)
}
