package service

import (
	"encoding/json"
	"net/http"
	"time"

	"admin_service/internal/models"
	"admin_service/internal/repository"

	"go.uber.org/zap"
)

// AuditService handles audit logging operations
type AuditService struct {
	auditRepo repository.AuditLogRepositoryInterface
	logger    *zap.Logger
}

// NewAuditService creates a new audit service
func NewAuditService(
	auditRepo repository.AuditLogRepositoryInterface,
	logger *zap.Logger,
) *AuditService {
	return &AuditService{
		auditRepo: auditRepo,
		logger:    logger,
	}
}

// Log creates a new audit log entry
func (s *AuditService) Log(entry *models.AuditLog) error {
	if err := s.auditRepo.Create(entry); err != nil {
		s.logger.Error("failed to create audit log", zap.Error(err))
		return err
	}

	s.logger.Info("audit log created",
		zap.String("log_id", entry.ID),
		zap.String("user_id", entry.UserID),
		zap.String("action", string(entry.Action)),
		zap.String("resource", entry.Resource),
	)

	return nil
}

// LogAction is a convenience function to create and log an audit entry
func (s *AuditService) LogAction(userID, tenantID string, action models.AuditAction, resource, resourceID string) error {
	entry := models.NewAuditLog(userID, tenantID, action, resource, resourceID)
	return s.Log(entry)
}

// LogWithDetails creates an audit log with old and new values
func (s *AuditService) LogWithDetails(
	userID, tenantID string,
	action models.AuditAction,
	resource, resourceID string,
	oldValue, newValue interface{},
) error {
	oldJSON, newJSON := "", ""
	if oldValue != nil {
		if b, err := json.Marshal(oldValue); err == nil {
			oldJSON = string(b)
		}
	}
	if newValue != nil {
		if b, err := json.Marshal(newValue); err == nil {
			newJSON = string(b)
		}
	}

	entry := models.NewAuditLog(userID, tenantID, action, resource, resourceID)
	entry.OldValue = oldJSON
	entry.NewValue = newJSON

	return s.Log(entry)
}

// GetAuditLogs returns audit logs for a tenant
func (s *AuditService) GetAuditLogs(tenantID string, limit, offset int) ([]*models.AuditLog, error) {
	return s.auditRepo.ListByTenant(tenantID, limit, offset)
}

// GetAuditLogsByUser returns audit logs for a specific user
func (s *AuditService) GetAuditLogsByUser(userID string, limit, offset int) ([]*models.AuditLog, error) {
	return s.auditRepo.ListByUser(userID, limit, offset)
}

// GetAuditLog returns a specific audit log by ID
func (s *AuditService) GetAuditLog(logID string) (*models.AuditLog, error) {
	return s.auditRepo.GetByID(logID)
}

// CleanupOldLogs removes audit logs older than the specified duration
func (s *AuditService) CleanupOldLogs(olderThan time.Duration) error {
	before := time.Now().UTC().Add(-olderThan)
	if err := s.auditRepo.DeleteOlderThan(before); err != nil {
		s.logger.Error("failed to cleanup old audit logs", zap.Error(err))
		return err
	}

	s.logger.Info("old audit logs cleaned up", zap.Time("before", before))
	return nil
}

// CreateAuditMiddleware returns a middleware that logs requests
func (s *AuditService) CreateAuditMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			next.ServeHTTP(w, r)
			duration := time.Since(start)

			// Log the request as an audit entry
			s.LogAction(
				r.Context().Value("user_id").(string),
				r.Context().Value("tenant_id").(string),
				models.AuditActionRead,
				r.URL.Path,
				"",
			)

			s.logger.Info("request processed",
				zap.String("method", r.Method),
				zap.String("path", r.URL.Path),
				zap.Duration("duration", duration),
				zap.String("ip", r.RemoteAddr),
			)
		})
	}
}
