package models

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewUser(t *testing.T) {
	email := "test@example.com"
	passwordHash := "hashed-password"
	tenantID := "tenant-123"

	user := NewUser(email, passwordHash, tenantID)

	require.NotNil(t, user)
	assert.NotEmpty(t, user.ID)
	assert.Equal(t, tenantID, user.TenantID)
	assert.Equal(t, email, user.Email)
	assert.Equal(t, "", user.Name)
	assert.Equal(t, "HKD", user.PreferredCurrency)
	assert.Equal(t, passwordHash, user.PasswordHash)
	assert.Equal(t, UserStatusActive, user.Status)
	assert.False(t, user.CreatedAt.IsZero())
	assert.False(t, user.UpdatedAt.IsZero())
}

func TestNewTenant(t *testing.T) {
	name := "Test Tenant"

	tenant := NewTenant(name)

	require.NotNil(t, tenant)
	assert.NotEmpty(t, tenant.ID)
	assert.Equal(t, name, tenant.Name)
	assert.False(t, tenant.CreatedAt.IsZero())
	assert.False(t, tenant.UpdatedAt.IsZero())
}

func TestUser_IDIsUUID(t *testing.T) {
	user1 := NewUser("test1@example.com", "hash", "tenant")
	user2 := NewUser("test2@example.com", "hash", "tenant")

	assert.NotEqual(t, user1.ID, user2.ID)
	assert.Len(t, user1.ID, 36) // UUID format
}

func TestTenant_IDIsUUID(t *testing.T) {
	tenant1 := NewTenant("Tenant 1")
	tenant2 := NewTenant("Tenant 2")

	assert.NotEqual(t, tenant1.ID, tenant2.ID)
	assert.Len(t, tenant1.ID, 36) // UUID format
}

func TestUser_Timestamps(t *testing.T) {
	before := time.Now().UTC().Add(-time.Second)
	user := NewUser("test@example.com", "hash", "tenant")
	after := time.Now().UTC().Add(time.Second)

	assert.True(t, user.CreatedAt.After(before))
	assert.True(t, user.CreatedAt.Before(after))
	assert.True(t, user.UpdatedAt.After(before))
	assert.True(t, user.UpdatedAt.Before(after))
}
