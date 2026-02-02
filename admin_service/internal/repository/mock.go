package repository

import (
	"errors"
	"sync"
	"time"

	"admin_service/internal/models"
)

// Mock errors
var (
	ErrRoleNotFound       = errors.New("role not found")
	ErrPermissionNotFound = errors.New("permission not found")
	ErrTenantNotFound     = errors.New("tenant not found")
	ErrAuditLogNotFound   = errors.New("audit log not found")
)

// MockRoleRepository is a mock implementation of RoleRepositoryInterface for testing
type MockRoleRepository struct {
	mu       sync.RWMutex
	roles    map[string]*models.Role
	byTenant map[string][]string
}

// NewMockRoleRepository creates a new mock role repository
func NewMockRoleRepository() *MockRoleRepository {
	return &MockRoleRepository{
		roles:    make(map[string]*models.Role),
		byTenant: make(map[string][]string),
	}
}

func (r *MockRoleRepository) Create(role *models.Role) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.roles[role.ID] = role
	r.byTenant[role.TenantID] = append(r.byTenant[role.TenantID], role.ID)
	return nil
}

func (r *MockRoleRepository) GetByID(id string) (*models.Role, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if role, ok := r.roles[id]; ok {
		return role, nil
	}
	return nil, ErrRoleNotFound
}

func (r *MockRoleRepository) GetByCode(code, tenantID string) (*models.Role, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, role := range r.roles {
		if role.Code == code && role.TenantID == tenantID {
			return role, nil
		}
	}
	return nil, ErrRoleNotFound
}

func (r *MockRoleRepository) ListByTenant(tenantID string) ([]*models.Role, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var roles []*models.Role
	for _, id := range r.byTenant[tenantID] {
		if role, ok := r.roles[id]; ok {
			roles = append(roles, role)
		}
	}
	return roles, nil
}

func (r *MockRoleRepository) Update(role *models.Role) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	role.UpdatedAt = time.Now()
	if _, ok := r.roles[role.ID]; ok {
		r.roles[role.ID] = role
		return nil
	}
	return ErrRoleNotFound
}

func (r *MockRoleRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.roles[id]; ok {
		delete(r.roles, id)
		return nil
	}
	return ErrRoleNotFound
}

func (r *MockRoleRepository) AddPermission(roleID, permission string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if role, ok := r.roles[roleID]; ok {
		role.Permissions = append(role.Permissions, permission)
		role.UpdatedAt = time.Now()
		return nil
	}
	return ErrRoleNotFound
}

func (r *MockRoleRepository) RemovePermission(roleID, permission string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if role, ok := r.roles[roleID]; ok {
		for i, p := range role.Permissions {
			if p == permission {
				role.Permissions = append(role.Permissions[:i], role.Permissions[i+1:]...)
				role.UpdatedAt = time.Now()
				return nil
			}
		}
	}
	return ErrRoleNotFound
}

func (r *MockRoleRepository) SetPermissions(roleID string, permissions []string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if role, ok := r.roles[roleID]; ok {
		role.Permissions = permissions
		role.UpdatedAt = time.Now()
		return nil
	}
	return ErrRoleNotFound
}

// MockTenantRepository is a mock implementation of TenantRepositoryInterface for testing
type MockTenantRepository struct {
	mu      sync.RWMutex
	tenants map[string]*models.Tenant
	byName  map[string]string
}

// NewMockTenantRepository creates a new mock tenant repository
func NewMockTenantRepository() *MockTenantRepository {
	return &MockTenantRepository{
		tenants: make(map[string]*models.Tenant),
		byName:  make(map[string]string),
	}
}

func (r *MockTenantRepository) Create(tenant *models.Tenant) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tenants[tenant.ID] = tenant
	r.byName[tenant.Name] = tenant.ID
	return nil
}

func (r *MockTenantRepository) GetByID(id string) (*models.Tenant, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if tenant, ok := r.tenants[id]; ok {
		return tenant, nil
	}
	return nil, ErrTenantNotFound
}

func (r *MockTenantRepository) Update(tenant *models.Tenant) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	tenant.UpdatedAt = time.Now()
	if _, ok := r.tenants[tenant.ID]; ok {
		r.tenants[tenant.ID] = tenant
		return nil
	}
	return ErrTenantNotFound
}

func (r *MockTenantRepository) List() ([]*models.Tenant, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	tenants := make([]*models.Tenant, 0, len(r.tenants))
	for _, tenant := range r.tenants {
		tenants = append(tenants, tenant)
	}
	return tenants, nil
}

func (r *MockTenantRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if tenant, ok := r.tenants[id]; ok {
		delete(r.tenants, id)
		delete(r.byName, tenant.Name)
		return nil
	}
	return ErrTenantNotFound
}

// MockAuditLogRepository is a mock implementation of AuditLogRepositoryInterface for testing
type MockAuditLogRepository struct {
	mu    sync.RWMutex
	logs  map[string]*models.AuditLog
	order []string
}

// NewMockAuditLogRepository creates a new mock audit log repository
func NewMockAuditLogRepository() *MockAuditLogRepository {
	return &MockAuditLogRepository{
		logs:  make(map[string]*models.AuditLog),
		order: make([]string, 0),
	}
}

func (r *MockAuditLogRepository) Create(log *models.AuditLog) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.logs[log.ID] = log
	r.order = append(r.order, log.ID)
	return nil
}

func (r *MockAuditLogRepository) GetByID(id string) (*models.AuditLog, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if log, ok := r.logs[id]; ok {
		return log, nil
	}
	return nil, ErrAuditLogNotFound
}

func (r *MockAuditLogRepository) ListByTenant(tenantID string, limit, offset int) ([]*models.AuditLog, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var logs []*models.AuditLog
	for i := len(r.order) - 1; i >= 0 && len(logs) < limit+offset; i-- {
		if log, ok := r.logs[r.order[i]]; ok && log.TenantID == tenantID {
			logs = append(logs, log)
		}
	}
	if offset > 0 && len(logs) > offset {
		logs = logs[offset:]
	}
	if len(logs) > limit {
		logs = logs[:limit]
	}
	return logs, nil
}

func (r *MockAuditLogRepository) ListByUser(userID string, limit, offset int) ([]*models.AuditLog, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var logs []*models.AuditLog
	for i := len(r.order) - 1; i >= 0 && len(logs) < limit+offset; i-- {
		if log, ok := r.logs[r.order[i]]; ok && log.UserID == userID {
			logs = append(logs, log)
		}
	}
	if offset > 0 && len(logs) > offset {
		logs = logs[offset:]
	}
	if len(logs) > limit {
		logs = logs[:limit]
	}
	return logs, nil
}

func (r *MockAuditLogRepository) List(limit, offset int) ([]*models.AuditLog, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var logs []*models.AuditLog
	for i := len(r.order) - 1; i >= 0 && len(logs) < limit+offset; i-- {
		if log, ok := r.logs[r.order[i]]; ok {
			logs = append(logs, log)
		}
	}
	if offset > 0 && len(logs) > offset {
		logs = logs[offset:]
	}
	if len(logs) > limit {
		logs = logs[:limit]
	}
	return logs, nil
}

func (r *MockAuditLogRepository) DeleteOlderThan(before time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for id, log := range r.logs {
		if log.Timestamp.Before(before) {
			delete(r.logs, id)
		}
	}
	return nil
}
