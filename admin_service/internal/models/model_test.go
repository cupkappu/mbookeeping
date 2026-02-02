package models

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestRole_NewRole(t *testing.T) {
	tenantID := uuid.New().String()
	role := NewRole("admin", "Administrator", tenantID)
	assert.NotEmpty(t, role.ID)
	assert.Equal(t, "admin", role.Code)
	assert.Equal(t, "Administrator", role.Name)
	assert.Equal(t, tenantID, role.TenantID)
	assert.Equal(t, RoleStatusActive, role.Status)
	assert.NotZero(t, role.CreatedAt)
	assert.NotZero(t, role.UpdatedAt)
}

func TestRole_HasPermission(t *testing.T) {
	role := &Role{
		Permissions: []string{"users:read", "users:write", "reports:*"},
	}

	assert.True(t, role.HasPermission("users", "read"))
	assert.True(t, role.HasPermission("users", "write"))
	assert.True(t, role.HasPermission("reports", "any"))
	assert.False(t, role.HasPermission("users", "delete"))
	assert.False(t, role.HasPermission("settings", "read"))
}

func TestRole_HasPermission_Wildcard(t *testing.T) {
	role := &Role{
		Permissions: []string{"*:*"},
	}

	assert.True(t, role.HasPermission("anything", "any"))
}

func TestPermission_NewPermission(t *testing.T) {
	perm := NewPermission("users.read", "Read Users", "Read user information", "users", "read")
	assert.NotEmpty(t, perm.ID)
	assert.Equal(t, "users.read", perm.Code)
	assert.Equal(t, "Read Users", perm.Name)
	assert.Equal(t, "Read user information", perm.Description)
	assert.Equal(t, "users", perm.Resource)
	assert.Equal(t, "read", perm.Action)
}

func TestTenant_NewTenant(t *testing.T) {
	tenant := NewTenant("Test Company", TenantPlanPremium)
	assert.NotEmpty(t, tenant.ID)
	assert.Equal(t, "Test Company", tenant.Name)
	assert.Equal(t, TenantPlanPremium, tenant.Plan)
	assert.Equal(t, TenantStatusActive, tenant.Status)
	assert.Equal(t, 100, tenant.Settings.MaxUsers)
	assert.True(t, tenant.Settings.AllowCustomDomain)
}

func TestTenant_DefaultSettings(t *testing.T) {
	tests := []struct {
		plan     TenantPlan
		maxUsers int
	}{
		{TenantPlanFree, 5},
		{TenantPlanBasic, 25},
		{TenantPlanPremium, 100},
	}

	for _, tt := range tests {
		tenant := NewTenant("Test", tt.plan)
		assert.Equal(t, tt.maxUsers, tenant.Settings.MaxUsers)
	}
}

func TestAuditLog_NewAuditLog(t *testing.T) {
	log := NewAuditLog("user-123", "tenant-456", AuditActionCreate, "users", "new-user-789")
	assert.NotEmpty(t, log.ID)
	assert.Equal(t, "user-123", log.UserID)
	assert.Equal(t, "tenant-456", log.TenantID)
	assert.Equal(t, AuditActionCreate, log.Action)
	assert.Equal(t, "users", log.Resource)
	assert.Equal(t, "new-user-789", log.ResourceID)
	assert.NotZero(t, log.Timestamp)
}
