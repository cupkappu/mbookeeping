package repository

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"admin_service/internal/models"

	_ "github.com/lib/pq"
)

// AuditLogRepository handles audit log database operations
type AuditLogRepository struct {
	db *sql.DB
}

// NewAuditLogRepository creates a new audit log repository
func NewAuditLogRepository(db *sql.DB) *AuditLogRepository {
	return &AuditLogRepository{db: db}
}

// Create creates a new audit log entry
func (r *AuditLogRepository) Create(log *models.AuditLog) error {
	var metadataJSON []byte
	var err error
	if log.Metadata != nil {
		metadataJSON, err = json.Marshal(log.Metadata)
		if err != nil {
			return fmt.Errorf("marshal metadata: %w", err)
		}
	}

	query := `
		INSERT INTO audit_logs (id, user_id, tenant_id, action, resource, resource_id, old_value, new_value, ip_address, user_agent, metadata, timestamp)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`
	_, err = r.db.Exec(query,
		log.ID,
		log.UserID,
		log.TenantID,
		log.Action,
		log.Resource,
		log.ResourceID,
		log.OldValue,
		log.NewValue,
		log.IPAddress,
		log.UserAgent,
		metadataJSON,
		log.Timestamp,
	)
	if err != nil {
		return fmt.Errorf("create audit log: %w", err)
	}
	return nil
}

// GetByID retrieves an audit log by ID
func (r *AuditLogRepository) GetByID(id string) (*models.AuditLog, error) {
	query := `
		SELECT id, user_id, tenant_id, action, resource, resource_id, old_value, new_value, ip_address, user_agent, metadata, timestamp
		FROM audit_logs WHERE id = $1
	`
	var log models.AuditLog
	var metadataJSON []byte
	err := r.db.QueryRow(query, id).Scan(
		&log.ID,
		&log.UserID,
		&log.TenantID,
		&log.Action,
		&log.Resource,
		&log.ResourceID,
		&log.OldValue,
		&log.NewValue,
		&log.IPAddress,
		&log.UserAgent,
		&metadataJSON,
		&log.Timestamp,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrAuditLogNotFound
		}
		return nil, fmt.Errorf("get audit log by id: %w", err)
	}

	if metadataJSON != nil {
		if err := json.Unmarshal(metadataJSON, &log.Metadata); err != nil {
			return nil, fmt.Errorf("unmarshal metadata: %w", err)
		}
	}

	return &log, nil
}

// ListByTenant retrieves audit logs for a specific tenant
func (r *AuditLogRepository) ListByTenant(tenantID string, limit, offset int) ([]*models.AuditLog, error) {
	query := `
		SELECT id, user_id, tenant_id, action, resource, resource_id, old_value, new_value, ip_address, user_agent, metadata, timestamp
		FROM audit_logs WHERE tenant_id = $1 ORDER BY timestamp DESC LIMIT $2 OFFSET $3
	`
	return r.queryAuditLogs(query, tenantID, limit, offset)
}

// ListByUser retrieves audit logs for a specific user
func (r *AuditLogRepository) ListByUser(userID string, limit, offset int) ([]*models.AuditLog, error) {
	query := `
		SELECT id, user_id, tenant_id, action, resource, resource_id, old_value, new_value, ip_address, user_agent, metadata, timestamp
		FROM audit_logs WHERE user_id = $1 ORDER BY timestamp DESC LIMIT $2 OFFSET $3
	`
	return r.queryAuditLogs(query, userID, limit, offset)
}

// List retrieves all audit logs with optional filters
func (r *AuditLogRepository) List(limit, offset int) ([]*models.AuditLog, error) {
	query := `
		SELECT id, user_id, tenant_id, action, resource, resource_id, old_value, new_value, ip_address, user_agent, metadata, timestamp
		FROM audit_logs ORDER BY timestamp DESC LIMIT $1 OFFSET $2
	`
	return r.queryAuditLogs(query, limit, offset)
}

// DeleteOlderThan removes audit logs older than the specified time
func (r *AuditLogRepository) DeleteOlderThan(before time.Time) error {
	query := `DELETE FROM audit_logs WHERE timestamp < $1`
	_, err := r.db.Exec(query, before)
	if err != nil {
		return fmt.Errorf("delete old audit logs: %w", err)
	}
	return nil
}

// queryAuditLogs is a helper to scan audit log rows
func (r *AuditLogRepository) queryAuditLogs(query string, args ...interface{}) ([]*models.AuditLog, error) {
	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("query audit logs: %w", err)
	}
	defer rows.Close()

	var logs []*models.AuditLog
	for rows.Next() {
		var log models.AuditLog
		var metadataJSON []byte
		if err := rows.Scan(
			&log.ID,
			&log.UserID,
			&log.TenantID,
			&log.Action,
			&log.Resource,
			&log.ResourceID,
			&log.OldValue,
			&log.NewValue,
			&log.IPAddress,
			&log.UserAgent,
			&metadataJSON,
			&log.Timestamp,
		); err != nil {
			return nil, fmt.Errorf("scan audit log: %w", err)
		}

		if metadataJSON != nil {
			if err := json.Unmarshal(metadataJSON, &log.Metadata); err != nil {
				return nil, fmt.Errorf("unmarshal metadata: %w", err)
			}
		}
		logs = append(logs, &log)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return logs, nil
}
