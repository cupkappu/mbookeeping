package security

import (
	"context"
	"net"
	"time"
)

// AuditAction represents types of audit actions
type AuditAction string

const (
	ActionLogin        AuditAction = "LOGIN"
	ActionLogout       AuditAction = "LOGOUT"
	ActionTokenRefresh AuditAction = "TOKEN_REFRESH"
	ActionTokenRevoke  AuditAction = "TOKEN_REVOKE"
	ActionAccessDenied AuditAction = "ACCESS_DENIED"
	ActionDataAccess   AuditAction = "DATA_ACCESS"
	ActionDataModify   AuditAction = "DATA_MODIFY"
	ActionConfigChange AuditAction = "CONFIG_CHANGE"
)

// AuditStatus represents the status of an audit action
type AuditStatus string

const (
	StatusSuccess AuditStatus = "SUCCESS"
	StatusFailure AuditStatus = "FAILURE"
)

// AuditLog represents a security audit log entry
type AuditLog struct {
	ID           string            `json:"id"`
	Timestamp    time.Time         `json:"timestamp"`
	UserID       string            `json:"user_id"`
	TenantID     string            `json:"tenant_id"`
	IPAddress    net.IP            `json:"ip_address"`
	UserAgent    string            `json:"user_agent"`
	Action       AuditAction       `json:"action"`
	Resource     string            `json:"resource"`
	ResourceID   string            `json:"resource_id"`
	Status       AuditStatus       `json:"status"`
	ErrorMessage string            `json:"error_message,omitempty"`
	Metadata     map[string]string `json:"metadata,omitempty"`
}

// AuditLogger defines the interface for audit logging
type AuditLogger interface {
	Log(ctx context.Context, log *AuditLog) error
}
