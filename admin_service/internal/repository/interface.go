package repository

import (
	"admin_service/internal/models"
	"time"
)

// RoleRepositoryInterface defines the interface for role data operations
type RoleRepositoryInterface interface {
	Create(role *models.Role) error
	GetByID(id string) (*models.Role, error)
	GetByCode(code, tenantID string) (*models.Role, error)
	ListByTenant(tenantID string) ([]*models.Role, error)
	Update(role *models.Role) error
	Delete(id string) error
	AddPermission(roleID, permission string) error
	RemovePermission(roleID, permission string) error
	SetPermissions(roleID string, permissions []string) error
}

// PermissionRepositoryInterface defines the interface for permission data operations
type PermissionRepositoryInterface interface {
	Create(permission *models.Permission) error
	GetByID(id string) (*models.Permission, error)
	GetByCode(code string) (*models.Permission, error)
	ListAll() ([]*models.Permission, error)
	ListByResource(resource string) ([]*models.Permission, error)
}

// TenantRepositoryInterface defines the interface for tenant data operations
type TenantRepositoryInterface interface {
	Create(tenant *models.Tenant) error
	GetByID(id string) (*models.Tenant, error)
	Update(tenant *models.Tenant) error
	List() ([]*models.Tenant, error)
	Delete(id string) error
}

// AuditLogRepositoryInterface defines the interface for audit log data operations
type AuditLogRepositoryInterface interface {
	Create(log *models.AuditLog) error
	GetByID(id string) (*models.AuditLog, error)
	ListByTenant(tenantID string, limit, offset int) ([]*models.AuditLog, error)
	ListByUser(userID string, limit, offset int) ([]*models.AuditLog, error)
	List(limit, offset int) ([]*models.AuditLog, error)
	DeleteOlderThan(before time.Time) error
}
