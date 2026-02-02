package models

import (
	"time"

	"github.com/google/uuid"
)

// AuditAction represents the type of action being audited
type AuditAction string

const (
	AuditActionCreate AuditAction = "create"
	AuditActionUpdate AuditAction = "update"
	AuditActionDelete AuditAction = "delete"
	AuditActionRead   AuditAction = "read"
	AuditActionLogin  AuditAction = "login"
	AuditActionLogout AuditAction = "logout"
	AuditActionOther  AuditAction = "other"
)

// AuditLog represents an audit log entry
type AuditLog struct {
	ID         string            `json:"id"`
	UserID     string            `json:"user_id"`
	TenantID   string            `json:"tenant_id"`
	Action     AuditAction       `json:"action"`
	Resource   string            `json:"resource"`
	ResourceID string            `json:"resource_id"`
	OldValue   string            `json:"old_value,omitempty"`
	NewValue   string            `json:"new_value,omitempty"`
	IPAddress  string            `json:"ip_address"`
	UserAgent  string            `json:"user_agent"`
	Timestamp  time.Time         `json:"timestamp"`
	Metadata   map[string]string `json:"metadata,omitempty"`
}

// NewAuditLog creates a new AuditLog with generated UUID
func NewAuditLog(userID, tenantID string, action AuditAction, resource, resourceID string) *AuditLog {
	return &AuditLog{
		ID:         uuid.New().String(),
		UserID:     userID,
		TenantID:   tenantID,
		Action:     action,
		Resource:   resource,
		ResourceID: resourceID,
		Timestamp:  time.Now().UTC(),
	}
}
