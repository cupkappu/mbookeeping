package models

import (
	"time"

	"github.com/google/uuid"
)

// Permission represents a permission in the RBAC system
type Permission struct {
	ID          string    `json:"id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Resource    string    `json:"resource"`
	Action      string    `json:"action"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// NewPermission creates a new Permission with generated UUID
func NewPermission(code, name, description, resource, action string) *Permission {
	now := time.Now().UTC()
	return &Permission{
		ID:          uuid.New().String(),
		Code:        code,
		Name:        name,
		Description: description,
		Resource:    resource,
		Action:      action,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

// HasPermission checks if the role has the specified permission
func (r *Role) HasPermission(resource, action string) bool {
	for _, p := range r.Permissions {
		if p == resource+":"+action || p == resource+":*" || p == "*:*" {
			return true
		}
	}
	return false
}
