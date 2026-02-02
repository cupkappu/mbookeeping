package repository

import (
	"testing"
	"time"

	"admin_service/internal/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMockRoleRepository_Create(t *testing.T) {
	repo := NewMockRoleRepository()

	role := &models.Role{
		ID:        "test-role-1",
		Code:      "admin",
		Name:      "Administrator",
		TenantID:  "tenant-1",
		Status:    models.RoleStatusActive,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err := repo.Create(role)
	require.NoError(t, err)

	retrieved, err := repo.GetByID("test-role-1")
	require.NoError(t, err)
	assert.Equal(t, "admin", retrieved.Code)
	assert.Equal(t, "Administrator", retrieved.Name)
}

func TestMockRoleRepository_GetByID_NotFound(t *testing.T) {
	repo := NewMockRoleRepository()

	_, err := repo.GetByID("non-existent")
	assert.ErrorIs(t, err, ErrRoleNotFound)
}

func TestMockRoleRepository_GetByCode(t *testing.T) {
	repo := NewMockRoleRepository()

	role := &models.Role{
		ID:        "test-role-1",
		Code:      "admin",
		Name:      "Administrator",
		TenantID:  "tenant-1",
		Status:    models.RoleStatusActive,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	err := repo.Create(role)
	require.NoError(t, err)

	retrieved, err := repo.GetByCode("admin", "tenant-1")
	require.NoError(t, err)
	assert.Equal(t, "test-role-1", retrieved.ID)
}

func TestMockRoleRepository_ListByTenant(t *testing.T) {
	repo := NewMockRoleRepository()

	for i := 0; i < 3; i++ {
		role := &models.Role{
			ID:        "role-tenant1-" + string(rune('1'+i)),
			Code:      "role-" + string(rune('a'+i)),
			Name:      "Role " + string(rune('A'+i)),
			TenantID:  "tenant-1",
			Status:    models.RoleStatusActive,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		err := repo.Create(role)
		require.NoError(t, err)
	}

	for i := 0; i < 2; i++ {
		role := &models.Role{
			ID:        "role-tenant2-" + string(rune('1'+i)),
			Code:      "role2-" + string(rune('a'+i)),
			Name:      "Role2 " + string(rune('A'+i)),
			TenantID:  "tenant-2",
			Status:    models.RoleStatusActive,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		err := repo.Create(role)
		require.NoError(t, err)
	}

	roles, err := repo.ListByTenant("tenant-1")
	require.NoError(t, err)
	assert.Len(t, roles, 3)

	roles, err = repo.ListByTenant("tenant-2")
	require.NoError(t, err)
	assert.Len(t, roles, 2)
}

func TestMockRoleRepository_Update(t *testing.T) {
	repo := NewMockRoleRepository()

	role := &models.Role{
		ID:        "test-role-1",
		Code:      "admin",
		Name:      "Administrator",
		TenantID:  "tenant-1",
		Status:    models.RoleStatusActive,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	err := repo.Create(role)
	require.NoError(t, err)

	role.Name = "Super Admin"
	err = repo.Update(role)
	require.NoError(t, err)

	retrieved, err := repo.GetByID("test-role-1")
	require.NoError(t, err)
	assert.Equal(t, "Super Admin", retrieved.Name)
}

func TestMockRoleRepository_Delete(t *testing.T) {
	repo := NewMockRoleRepository()

	role := &models.Role{
		ID:        "test-role-1",
		Code:      "admin",
		Name:      "Administrator",
		TenantID:  "tenant-1",
		Status:    models.RoleStatusActive,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	err := repo.Create(role)
	require.NoError(t, err)

	err = repo.Delete("test-role-1")
	require.NoError(t, err)

	_, err = repo.GetByID("test-role-1")
	assert.ErrorIs(t, err, ErrRoleNotFound)
}

func TestMockRoleRepository_AddPermission(t *testing.T) {
	repo := NewMockRoleRepository()

	role := &models.Role{
		ID:          "test-role-1",
		Code:        "admin",
		Name:        "Administrator",
		TenantID:    "tenant-1",
		Status:      models.RoleStatusActive,
		Permissions: []string{},
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	err := repo.Create(role)
	require.NoError(t, err)

	err = repo.AddPermission("test-role-1", "users:read")
	require.NoError(t, err)
	err = repo.AddPermission("test-role-1", "users:write")
	require.NoError(t, err)

	retrieved, err := repo.GetByID("test-role-1")
	require.NoError(t, err)
	assert.Len(t, retrieved.Permissions, 2)
	assert.Contains(t, retrieved.Permissions, "users:read")
	assert.Contains(t, retrieved.Permissions, "users:write")
}

func TestMockRoleRepository_SetPermissions(t *testing.T) {
	repo := NewMockRoleRepository()

	role := &models.Role{
		ID:          "test-role-1",
		Code:        "admin",
		Name:        "Administrator",
		TenantID:    "tenant-1",
		Status:      models.RoleStatusActive,
		Permissions: []string{"old:permission"},
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	err := repo.Create(role)
	require.NoError(t, err)

	newPerms := []string{"users:read", "users:write", "roles:manage"}
	err = repo.SetPermissions("test-role-1", newPerms)
	require.NoError(t, err)

	retrieved, err := repo.GetByID("test-role-1")
	require.NoError(t, err)
	assert.Len(t, retrieved.Permissions, 3)
	assert.Equal(t, newPerms, retrieved.Permissions)
}
