package models

import (
	"time"

	"github.com/google/uuid"
)

// RoleStatus represents the status of a role
type RoleStatus string

const (
	RoleStatusActive   RoleStatus = "ACTIVE"
	RoleStatusInactive RoleStatus = "INACTIVE"
	RoleStatusDeleted  RoleStatus = "DELETED"
)

// Role represents a role in the RBAC system
type Role struct {
	ID          string     `json:"id"`
	Code        string     `json:"code"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	TenantID    string     `json:"tenant_id"`
	Status      RoleStatus `json:"status"`
	Permissions []string   `json:"permissions,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// NewRole creates a new Role with generated UUID
func NewRole(code, name, tenantID string) *Role {
	now := time.Now().UTC()
	return &Role{
		ID:        uuid.New().String(),
		Code:      code,
		Name:      name,
		TenantID:  tenantID,
		Status:    RoleStatusActive,
		CreatedAt: now,
		UpdatedAt: now,
	}
}
