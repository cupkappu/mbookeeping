package service

import (
	"admin_service/internal/models"
	"admin_service/internal/repository"
	"errors"

	"go.uber.org/zap"
)

// RBACService handles role-based access control operations
type RBACService struct {
	roleRepo       repository.RoleRepositoryInterface
	permissionRepo repository.PermissionRepositoryInterface
	logger         *zap.Logger
}

// NewRBACService creates a new RBAC service
func NewRBACService(
	roleRepo repository.RoleRepositoryInterface,
	permissionRepo repository.PermissionRepositoryInterface,
	logger *zap.Logger,
) *RBACService {
	return &RBACService{
		roleRepo:       roleRepo,
		permissionRepo: permissionRepo,
		logger:         logger,
	}
}

// CheckPermission checks if a role has the specified permission
func (s *RBACService) HasPermission(roleID, resource, action string) (bool, error) {
	role, err := s.roleRepo.GetByID(roleID)
	if err != nil {
		return false, err
	}

	for _, p := range role.Permissions {
		if p == resource+":"+action || p == resource+":*" || p == "*:*" {
			return true, nil
		}
	}

	s.logger.Debug("permission denied",
		zap.String("role_id", roleID),
		zap.String("resource", resource),
		zap.String("action", action),
	)

	return false, nil
}

// CreateRole creates a new role
func (s *RBACService) CreateRole(code, name, description, tenantID string) (*models.Role, error) {
	// Check if role with same code exists
	_, err := s.roleRepo.GetByCode(code, tenantID)
	if err == nil {
		return nil, errors.New("role with this code already exists")
	}
	if !errors.Is(err, repository.ErrRoleNotFound) {
		return nil, err
	}

	role := models.NewRole(code, name, tenantID)
	role.Description = description

	if err := s.roleRepo.Create(role); err != nil {
		s.logger.Error("failed to create role", zap.Error(err))
		return nil, err
	}

	s.logger.Info("role created",
		zap.String("role_id", role.ID),
		zap.String("code", code),
		zap.String("tenant_id", tenantID),
	)

	return role, nil
}

// GetRole returns a role by ID
func (s *RBACService) GetRole(roleID string) (*models.Role, error) {
	return s.roleRepo.GetByID(roleID)
}

// ListRoles returns all roles for a tenant
func (s *RBACService) ListRoles(tenantID string) ([]*models.Role, error) {
	return s.roleRepo.ListByTenant(tenantID)
}

// UpdateRole updates a role
func (s *RBACService) UpdateRole(roleID, name, description string) error {
	role, err := s.roleRepo.GetByID(roleID)
	if err != nil {
		return err
	}

	role.Name = name
	role.Description = description

	if err := s.roleRepo.Update(role); err != nil {
		s.logger.Error("failed to update role", zap.Error(err))
		return err
	}

	s.logger.Info("role updated", zap.String("role_id", roleID))
	return nil
}

// DeleteRole deletes a role
func (s *RBACService) DeleteRole(roleID string) error {
	if err := s.roleRepo.Delete(roleID); err != nil {
		return err
	}

	s.logger.Info("role deleted", zap.String("role_id", roleID))
	return nil
}

// AssignPermissions assigns permissions to a role
func (s *RBACService) AssignPermissions(roleID string, permissions []string) error {
	if err := s.roleRepo.SetPermissions(roleID, permissions); err != nil {
		s.logger.Error("failed to assign permissions", zap.Error(err))
		return err
	}

	s.logger.Info("permissions assigned to role",
		zap.String("role_id", roleID),
		zap.Int("permission_count", len(permissions)),
	)

	return nil
}

// AddPermission adds a single permission to a role
func (s *RBACService) AddPermission(roleID, permission string) error {
	return s.roleRepo.AddPermission(roleID, permission)
}

// RemovePermission removes a permission from a role
func (s *RBACService) RemovePermission(roleID, permission string) error {
	return s.roleRepo.RemovePermission(roleID, permission)
}
