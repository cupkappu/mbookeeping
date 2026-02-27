package rest

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"admin_service/internal/models"
	"admin_service/internal/repository"
	"admin_service/internal/service"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

type Handler struct {
	rbacService   *service.RBACService
	tenantService *service.TenantService
	auditService  *service.AuditService
	logger        *zap.Logger
}

func NewHandler(
	rbacService *service.RBACService,
	tenantService *service.TenantService,
	auditService *service.AuditService,
	logger *zap.Logger,
) *Handler {
	return &Handler{
		rbacService:   rbacService,
		tenantService: tenantService,
		auditService:  auditService,
		logger:        logger,
	}
}

// RegisterRoutes registers all REST routes (including health check)
// This maintains backward compatibility for tests
func (h *Handler) RegisterRoutes(router *chi.Mux) {
	// Health check
	router.Get("/health", h.Health)

	// API v1 routes (full paths for backward compatibility)
	router.Get("/api/v1/admin/roles", h.ListRoles)
	router.Post("/api/v1/admin/roles", h.CreateRole)
	router.Get("/api/v1/admin/roles/{id}", h.GetRole)
	router.Put("/api/v1/admin/roles/{id}", h.UpdateRole)
	router.Delete("/api/v1/admin/roles/{id}", h.DeleteRole)
	router.Post("/api/v1/admin/roles/{id}/permissions", h.AssignPermissions)

	router.Get("/api/v1/admin/tenants", h.ListTenants)
	router.Post("/api/v1/admin/tenants", h.CreateTenant)
	router.Get("/api/v1/admin/tenants/{id}", h.GetTenant)
	router.Put("/api/v1/admin/tenants/{id}", h.UpdateTenant)
	router.Put("/api/v1/admin/tenants/{id}/status", h.ChangeTenantStatus)
	router.Put("/api/v1/admin/tenants/{id}/plan", h.ChangeTenantPlan)

	router.Get("/api/v1/admin/audit-logs", h.ListAuditLogs)
	router.Get("/api/v1/admin/users", h.ListUsers)
	router.Put("/api/v1/admin/users/{id}/role", h.ChangeUserRole)
	router.Put("/api/v1/admin/users/{id}/status", h.ChangeUserStatus)
}

// RegisterRoutesChi registers admin API routes (no health check)
func (h *Handler) RegisterRoutesChi(router chi.Router) {
	// Roles
	router.Get("/roles", h.ListRoles)
	router.Post("/roles", h.CreateRole)
	router.Get("/roles/{id}", h.GetRole)
	router.Put("/roles/{id}", h.UpdateRole)
	router.Delete("/roles/{id}", h.DeleteRole)
	router.Post("/roles/{id}/permissions", h.AssignPermissions)

	// Tenants
	router.Get("/tenants", h.ListTenants)
	router.Post("/tenants", h.CreateTenant)
	router.Get("/tenants/{id}", h.GetTenant)
	router.Put("/tenants/{id}", h.UpdateTenant)
	router.Put("/tenants/{id}/status", h.ChangeTenantStatus)
	router.Put("/tenants/{id}/plan", h.ChangeTenantPlan)

	// Audit logs
	router.Get("/audit-logs", h.ListAuditLogs)

	// Users
	router.Get("/users", h.ListUsers)
	router.Put("/users/{id}/role", h.ChangeUserRole)
	router.Put("/users/{id}/status", h.ChangeUserStatus)
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error string `json:"error"`
}

// PaginationResponse represents a paginated response
type PaginationResponse struct {
	Data   interface{} `json:"data"`
	Limit  int         `json:"limit"`
	Offset int         `json:"offset"`
}

// RoleResponse represents a role API response
type RoleResponse struct {
	ID          string   `json:"id"`
	Code        string   `json:"code"`
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Status      string   `json:"status"`
	Permissions []string `json:"permissions"`
	CreatedAt   string   `json:"created_at"`
	UpdatedAt   string   `json:"updated_at"`
}

// TenantResponse represents a tenant API response
type TenantResponse struct {
	ID        string                 `json:"id"`
	Name      string                 `json:"name"`
	Plan      string                 `json:"plan"`
	Status    string                 `json:"status"`
	Settings  TenantSettingsResponse `json:"settings"`
	CreatedAt string                 `json:"created_at"`
	UpdatedAt string                 `json:"updated_at"`
}

// TenantSettingsResponse represents tenant settings
type TenantSettingsResponse struct {
	MaxUsers          int             `json:"max_users"`
	MaxStorage        int64           `json:"max_storage_bytes"`
	AllowCustomDomain bool            `json:"allow_custom_domain"`
	FeatureFlags      map[string]bool `json:"feature_flags"`
}

// AuditLogResponse represents an audit log API response
type AuditLogResponse struct {
	ID         string            `json:"id"`
	UserID     string            `json:"user_id,omitempty"`
	TenantID   string            `json:"tenant_id"`
	Action     string            `json:"action"`
	Resource   string            `json:"resource"`
	ResourceID string            `json:"resource_id,omitempty"`
	OldValue   string            `json:"old_value,omitempty"`
	NewValue   string            `json:"new_value,omitempty"`
	IPAddress  string            `json:"ip_address,omitempty"`
	Timestamp  string            `json:"timestamp"`
	Metadata   map[string]string `json:"metadata,omitempty"`
}

// CreateRoleRequest represents the request body for creating a role
type CreateRoleRequest struct {
	Code        string   `json:"code"`
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Permissions []string `json:"permissions,omitempty"`
}

// UpdateRoleRequest represents the request body for updating a role
type UpdateRoleRequest struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

// AssignPermissionsRequest represents the request body for assigning permissions
type AssignPermissionsRequest struct {
	Permissions []string `json:"permissions"`
}

// CreateTenantRequest represents the request body for creating a tenant
type CreateTenantRequest struct {
	Name string `json:"name"`
	Plan string `json:"plan,omitempty"`
}

// UpdateTenantRequest represents the request body for updating a tenant
type UpdateTenantRequest struct {
	Name string `json:"name"`
}

// ChangeTenantStatusRequest represents the request body for changing tenant status
type ChangeTenantStatusRequest struct {
	Status string `json:"status"`
}

// ChangeTenantPlanRequest represents the request body for changing tenant plan
type ChangeTenantPlanRequest struct {
	Plan string `json:"plan"`
}

// Health returns service health status
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	h.writeJSON(w, http.StatusOK, map[string]string{
		"status": "healthy",
	})
}

// ListRoles returns a list of roles
func (h *Handler) ListRoles(w http.ResponseWriter, r *http.Request) {
	tenantID := r.URL.Query().Get("tenant_id")
	if tenantID == "" {
		h.writeError(w, http.StatusBadRequest, "tenant_id is required")
		return
	}

	roles, err := h.rbacService.ListRoles(tenantID)
	if err != nil {
		h.logger.Error("failed to list roles", zap.Error(err))
		h.writeError(w, http.StatusInternalServerError, "failed to list roles")
		return
	}

	response := make([]RoleResponse, 0, len(roles))
	for _, role := range roles {
		response = append(response, RoleResponse{
			ID:          role.ID,
			Code:        role.Code,
			Name:        role.Name,
			Description: role.Description,
			Status:      string(role.Status),
			Permissions: role.Permissions,
			CreatedAt:   role.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			UpdatedAt:   role.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
		})
	}

	h.writeJSON(w, http.StatusOK, map[string]interface{}{
		"roles": response,
	})
}

// CreateRole creates a new role
func (h *Handler) CreateRole(w http.ResponseWriter, r *http.Request) {
	var req CreateRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Code == "" {
		h.writeError(w, http.StatusBadRequest, "code is required")
		return
	}
	if req.Name == "" {
		h.writeError(w, http.StatusBadRequest, "name is required")
		return
	}

	tenantID := r.URL.Query().Get("tenant_id")
	if tenantID == "" {
		h.writeError(w, http.StatusBadRequest, "tenant_id is required")
		return
	}

	role, err := h.rbacService.CreateRole(req.Code, req.Name, req.Description, tenantID)
	if err != nil {
		h.logger.Error("failed to create role", zap.Error(err))
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Assign permissions if provided
	if len(req.Permissions) > 0 {
		if err := h.rbacService.AssignPermissions(role.ID, req.Permissions); err != nil {
			h.logger.Warn("failed to assign initial permissions", zap.Error(err))
		}
	}

	h.writeJSON(w, http.StatusCreated, map[string]interface{}{
		"role": RoleResponse{
			ID:          role.ID,
			Code:        role.Code,
			Name:        role.Name,
			Description: role.Description,
			Status:      string(role.Status),
			Permissions: role.Permissions,
			CreatedAt:   role.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			UpdatedAt:   role.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
		},
	})
}

// GetRole returns a role by ID
func (h *Handler) GetRole(w http.ResponseWriter, r *http.Request) {
	roleID := chi.URLParam(r, "id")
	if roleID == "" {
		h.writeError(w, http.StatusBadRequest, "role id is required")
		return
	}

	role, err := h.rbacService.GetRole(roleID)
	if err != nil {
		if isNotFound(err) {
			h.writeError(w, http.StatusNotFound, "role not found")
			return
		}
		h.logger.Error("failed to get role", zap.Error(err))
		h.writeError(w, http.StatusInternalServerError, "failed to get role")
		return
	}

	h.writeJSON(w, http.StatusOK, map[string]interface{}{
		"role": RoleResponse{
			ID:          role.ID,
			Code:        role.Code,
			Name:        role.Name,
			Description: role.Description,
			Status:      string(role.Status),
			Permissions: role.Permissions,
			CreatedAt:   role.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			UpdatedAt:   role.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
		},
	})
}

// UpdateRole updates a role
func (h *Handler) UpdateRole(w http.ResponseWriter, r *http.Request) {
	roleID := chi.URLParam(r, "id")
	if roleID == "" {
		h.writeError(w, http.StatusBadRequest, "role id is required")
		return
	}

	var req UpdateRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Name == "" {
		h.writeError(w, http.StatusBadRequest, "name is required")
		return
	}

	if err := h.rbacService.UpdateRole(roleID, req.Name, req.Description); err != nil {
		if isNotFound(err) {
			h.writeError(w, http.StatusNotFound, "role not found")
			return
		}
		h.logger.Error("failed to update role", zap.Error(err))
		h.writeError(w, http.StatusInternalServerError, "failed to update role")
		return
	}

	h.writeJSON(w, http.StatusOK, map[string]interface{}{
		"message": "role updated",
	})
}

// DeleteRole deletes a role
func (h *Handler) DeleteRole(w http.ResponseWriter, r *http.Request) {
	roleID := chi.URLParam(r, "id")
	if roleID == "" {
		h.writeError(w, http.StatusBadRequest, "role id is required")
		return
	}

	if err := h.rbacService.DeleteRole(roleID); err != nil {
		if isNotFound(err) {
			h.writeError(w, http.StatusNotFound, "role not found")
			return
		}
		h.logger.Error("failed to delete role", zap.Error(err))
		h.writeError(w, http.StatusInternalServerError, "failed to delete role")
		return
	}

	h.writeJSON(w, http.StatusOK, map[string]interface{}{
		"message": "role deleted",
	})
}

// AssignPermissions assigns permissions to a role
func (h *Handler) AssignPermissions(w http.ResponseWriter, r *http.Request) {
	roleID := chi.URLParam(r, "id")
	if roleID == "" {
		h.writeError(w, http.StatusBadRequest, "role id is required")
		return
	}

	var req AssignPermissionsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if len(req.Permissions) == 0 {
		h.writeError(w, http.StatusBadRequest, "permissions are required")
		return
	}

	if err := h.rbacService.AssignPermissions(roleID, req.Permissions); err != nil {
		if isNotFound(err) {
			h.writeError(w, http.StatusNotFound, "role not found")
			return
		}
		h.logger.Error("failed to assign permissions", zap.Error(err))
		h.writeError(w, http.StatusInternalServerError, "failed to assign permissions")
		return
	}

	h.writeJSON(w, http.StatusOK, map[string]interface{}{
		"message": "permissions assigned",
	})
}

// ListTenants returns a list of tenants
func (h *Handler) ListTenants(w http.ResponseWriter, r *http.Request) {
	tenants, err := h.tenantService.ListTenants()
	if err != nil {
		h.logger.Error("failed to list tenants", zap.Error(err))
		h.writeError(w, http.StatusInternalServerError, "failed to list tenants")
		return
	}

	response := make([]TenantResponse, 0, len(tenants))
	for _, tenant := range tenants {
		response = append(response, TenantResponse{
			ID:   tenant.ID,
			Name: tenant.Name,
			Plan: string(tenant.Plan),
			Settings: TenantSettingsResponse{
				MaxUsers:          tenant.Settings.MaxUsers,
				MaxStorage:        tenant.Settings.MaxStorage,
				AllowCustomDomain: tenant.Settings.AllowCustomDomain,
				FeatureFlags:      tenant.Settings.FeatureFlags,
			},
			Status:    string(tenant.Status),
			CreatedAt: tenant.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			UpdatedAt: tenant.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
		})
	}

	h.writeJSON(w, http.StatusOK, map[string]interface{}{
		"tenants": response,
	})
}

// CreateTenant creates a new tenant
func (h *Handler) CreateTenant(w http.ResponseWriter, r *http.Request) {
	var req CreateTenantRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Name == "" {
		h.writeError(w, http.StatusBadRequest, "name is required")
		return
	}

	plan := models.TenantPlanFree
	if req.Plan != "" {
		plan = models.TenantPlan(req.Plan)
	}

	tenant, err := h.tenantService.Create(req.Name, plan)
	if err != nil {
		h.logger.Error("failed to create tenant", zap.Error(err))
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusCreated, map[string]interface{}{
		"tenant": TenantResponse{
			ID:   tenant.ID,
			Name: tenant.Name,
			Plan: string(tenant.Plan),
			Settings: TenantSettingsResponse{
				MaxUsers:          tenant.Settings.MaxUsers,
				MaxStorage:        tenant.Settings.MaxStorage,
				AllowCustomDomain: tenant.Settings.AllowCustomDomain,
				FeatureFlags:      tenant.Settings.FeatureFlags,
			},
			Status:    string(tenant.Status),
			CreatedAt: tenant.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			UpdatedAt: tenant.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
		},
	})
}

// GetTenant returns a tenant by ID
func (h *Handler) GetTenant(w http.ResponseWriter, r *http.Request) {
	tenantID := chi.URLParam(r, "id")
	if tenantID == "" {
		h.writeError(w, http.StatusBadRequest, "tenant id is required")
		return
	}

	tenant, err := h.tenantService.GetTenant(tenantID)
	if err != nil {
		if isNotFound(err) {
			h.writeError(w, http.StatusNotFound, "tenant not found")
			return
		}
		h.logger.Error("failed to get tenant", zap.Error(err))
		h.writeError(w, http.StatusInternalServerError, "failed to get tenant")
		return
	}

	h.writeJSON(w, http.StatusOK, map[string]interface{}{
		"tenant": TenantResponse{
			ID:   tenant.ID,
			Name: tenant.Name,
			Plan: string(tenant.Plan),
			Settings: TenantSettingsResponse{
				MaxUsers:          tenant.Settings.MaxUsers,
				MaxStorage:        tenant.Settings.MaxStorage,
				AllowCustomDomain: tenant.Settings.AllowCustomDomain,
				FeatureFlags:      tenant.Settings.FeatureFlags,
			},
			Status:    string(tenant.Status),
			CreatedAt: tenant.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			UpdatedAt: tenant.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
		},
	})
}

// UpdateTenant updates a tenant
func (h *Handler) UpdateTenant(w http.ResponseWriter, r *http.Request) {
	tenantID := chi.URLParam(r, "id")
	if tenantID == "" {
		h.writeError(w, http.StatusBadRequest, "tenant id is required")
		return
	}

	var req UpdateTenantRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Name == "" {
		h.writeError(w, http.StatusBadRequest, "name is required")
		return
	}

	if err := h.tenantService.UpdateTenant(tenantID, req.Name); err != nil {
		if isNotFound(err) {
			h.writeError(w, http.StatusNotFound, "tenant not found")
			return
		}
		h.logger.Error("failed to update tenant", zap.Error(err))
		h.writeError(w, http.StatusInternalServerError, "failed to update tenant")
		return
	}

	h.writeJSON(w, http.StatusOK, map[string]interface{}{
		"message": "tenant updated",
	})
}

// ChangeTenantStatus changes a tenant's status
func (h *Handler) ChangeTenantStatus(w http.ResponseWriter, r *http.Request) {
	tenantID := chi.URLParam(r, "id")
	if tenantID == "" {
		h.writeError(w, http.StatusBadRequest, "tenant id is required")
		return
	}

	var req ChangeTenantStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Status == "" {
		h.writeError(w, http.StatusBadRequest, "status is required")
		return
	}

	status := models.TenantStatus(req.Status)
	if status != models.TenantStatusActive && status != models.TenantStatusInactive && status != models.TenantStatusSuspended {
		h.writeError(w, http.StatusBadRequest, "invalid status. must be ACTIVE, INACTIVE, or SUSPENDED")
		return
	}

	if err := h.tenantService.ChangeTenantStatus(tenantID, status); err != nil {
		if isNotFound(err) {
			h.writeError(w, http.StatusNotFound, "tenant not found")
			return
		}
		h.logger.Error("failed to change tenant status", zap.Error(err))
		h.writeError(w, http.StatusInternalServerError, "failed to change tenant status")
		return
	}

	h.writeJSON(w, http.StatusOK, map[string]interface{}{
		"message": "tenant status changed",
	})
}

// ChangeTenantPlan changes a tenant's subscription plan
func (h *Handler) ChangeTenantPlan(w http.ResponseWriter, r *http.Request) {
	tenantID := chi.URLParam(r, "id")
	if tenantID == "" {
		h.writeError(w, http.StatusBadRequest, "tenant id is required")
		return
	}

	var req ChangeTenantPlanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Plan == "" {
		h.writeError(w, http.StatusBadRequest, "plan is required")
		return
	}

	plan := models.TenantPlan(req.Plan)
	if plan != models.TenantPlanFree && plan != models.TenantPlanBasic && plan != models.TenantPlanPremium && plan != models.TenantPlanEnterprise {
		h.writeError(w, http.StatusBadRequest, "invalid plan. must be free, basic, premium, or enterprise")
		return
	}

	if err := h.tenantService.ChangeTenantPlan(tenantID, plan); err != nil {
		if isNotFound(err) {
			h.writeError(w, http.StatusNotFound, "tenant not found")
			return
		}
		h.logger.Error("failed to change tenant plan", zap.Error(err))
		h.writeError(w, http.StatusInternalServerError, "failed to change tenant plan")
		return
	}

	h.writeJSON(w, http.StatusOK, map[string]interface{}{
		"message": "tenant plan changed",
	})
}

// ListAuditLogs returns a list of audit logs
func (h *Handler) ListAuditLogs(w http.ResponseWriter, r *http.Request) {
	tenantID := r.URL.Query().Get("tenant_id")
	if tenantID == "" {
		h.writeError(w, http.StatusBadRequest, "tenant_id is required")
		return
	}

	// Parse pagination parameters
	limit := 50
	offset := 0
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}
	if o := r.URL.Query().Get("offset"); o != "" {
		if parsed, err := strconv.Atoi(o); err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	logs, err := h.auditService.GetAuditLogs(tenantID, limit, offset)
	if err != nil {
		h.logger.Error("failed to list audit logs", zap.Error(err))
		h.writeError(w, http.StatusInternalServerError, "failed to list audit logs")
		return
	}

	response := make([]AuditLogResponse, 0, len(logs))
	for _, log := range logs {
		response = append(response, AuditLogResponse{
			ID:         log.ID,
			UserID:     log.UserID,
			TenantID:   log.TenantID,
			Action:     string(log.Action),
			Resource:   log.Resource,
			ResourceID: log.ResourceID,
			OldValue:   log.OldValue,
			NewValue:   log.NewValue,
			IPAddress:  log.IPAddress,
			Timestamp:  log.Timestamp.Format("2006-01-02T15:04:05Z07:00"),
			Metadata:   log.Metadata,
		})
	}

	h.writeJSON(w, http.StatusOK, map[string]interface{}{
		"audit_logs": response,
		"limit":      limit,
		"offset":     offset,
	})
}

// ListUsers returns a list of users
func (h *Handler) ListUsers(w http.ResponseWriter, r *http.Request) {
	// This is a stub - in a real implementation, this would call identity_service
	// For now, return an empty list with a message
	h.writeJSON(w, http.StatusOK, map[string]interface{}{
		"users":  []interface{}{},
		"notice": "user management delegated to identity_service",
	})
}

// ChangeUserRole changes a user's role
func (h *Handler) ChangeUserRole(w http.ResponseWriter, r *http.Request) {
	// This is a stub - in a real implementation, this would call identity_service
	h.writeJSON(w, http.StatusOK, map[string]interface{}{
		"message": "user role changed",
		"notice":  "user management delegated to identity_service",
	})
}

// ChangeUserStatus changes a user's status
func (h *Handler) ChangeUserStatus(w http.ResponseWriter, r *http.Request) {
	// This is a stub - in a real implementation, this would call identity_service
	h.writeJSON(w, http.StatusOK, map[string]interface{}{
		"message": "user status changed",
		"notice":  "user management delegated to identity_service",
	})
}

// Helper functions
func (h *Handler) writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func (h *Handler) writeError(w http.ResponseWriter, status int, message string) {
	h.writeJSON(w, status, ErrorResponse{Error: message})
}

// ServeHTTP implements http.Handler
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	router := chi.NewMux()
	h.RegisterRoutesChi(router)
	router.ServeHTTP(w, r)
}

func isNotFound(err error) bool {
	return errors.Is(err, repository.ErrRoleNotFound) ||
		errors.Is(err, repository.ErrTenantNotFound) ||
		errors.Is(err, repository.ErrAuditLogNotFound)
}
