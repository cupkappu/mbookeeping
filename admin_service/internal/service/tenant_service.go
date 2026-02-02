package service

import (
	"admin_service/internal/models"
	"admin_service/internal/repository"
	"errors"

	"go.uber.org/zap"
)

// TenantService handles tenant management operations
type TenantService struct {
	tenantRepo repository.TenantRepositoryInterface
	logger     *zap.Logger
}

// NewTenantService creates a new tenant service
func NewTenantService(
	tenantRepo repository.TenantRepositoryInterface,
	logger *zap.Logger,
) *TenantService {
	return &TenantService{
		tenantRepo: tenantRepo,
		logger:     logger,
	}
}

// CreateTenant creates a new tenant
func (s *TenantService) Create(name string, plan models.TenantPlan) (*models.Tenant, error) {
	tenant := models.NewTenant(name, plan)

	if err := s.tenantRepo.Create(tenant); err != nil {
		s.logger.Error("failed to create tenant", zap.Error(err))
		return nil, err
	}

	s.logger.Info("tenant created",
		zap.String("tenant_id", tenant.ID),
		zap.String("name", name),
		zap.String("plan", string(plan)),
	)

	return tenant, nil
}

// GetTenant returns a tenant by ID
func (s *TenantService) GetTenant(tenantID string) (*models.Tenant, error) {
	return s.tenantRepo.GetByID(tenantID)
}

// ListTenants returns all tenants
func (s *TenantService) ListTenants() ([]*models.Tenant, error) {
	return s.tenantRepo.List()
}

// UpdateTenant updates a tenant's basic information
func (s *TenantService) UpdateTenant(tenantID, name string) error {
	tenant, err := s.tenantRepo.GetByID(tenantID)
	if err != nil {
		return err
	}

	tenant.Name = name

	if err := s.tenantRepo.Update(tenant); err != nil {
		s.logger.Error("failed to update tenant", zap.Error(err))
		return err
	}

	s.logger.Info("tenant updated", zap.String("tenant_id", tenantID))
	return nil
}

// ChangeTenantStatus changes a tenant's status
func (s *TenantService) ChangeTenantStatus(tenantID string, status models.TenantStatus) error {
	tenant, err := s.tenantRepo.GetByID(tenantID)
	if err != nil {
		return err
	}

	tenant.Status = status

	if err := s.tenantRepo.Update(tenant); err != nil {
		s.logger.Error("failed to change tenant status", zap.Error(err))
		return err
	}

	s.logger.Info("tenant status changed",
		zap.String("tenant_id", tenantID),
		zap.String("status", string(status)),
	)

	return nil
}

// ChangeTenantPlan changes a tenant's subscription plan
func (s *TenantService) ChangeTenantPlan(tenantID string, plan models.TenantPlan) error {
	tenant, err := s.tenantRepo.GetByID(tenantID)
	if err != nil {
		return err
	}

	tenant.Plan = plan
	tenant.Settings = models.GetDefaultSettings(plan)

	if err := s.tenantRepo.Update(tenant); err != nil {
		s.logger.Error("failed to change tenant plan", zap.Error(err))
		return err
	}

	s.logger.Info("tenant plan changed",
		zap.String("tenant_id", tenantID),
		zap.String("plan", string(plan)),
	)

	return nil
}

// UpdateTenantSettings updates a tenant's settings
func (s *TenantService) UpdateTenantSettings(tenantID string, settings models.TenantSettings) error {
	tenant, err := s.tenantRepo.GetByID(tenantID)
	if err != nil {
		return err
	}

	tenant.Settings = settings

	if err := s.tenantRepo.Update(tenant); err != nil {
		s.logger.Error("failed to update tenant settings", zap.Error(err))
		return err
	}

	s.logger.Info("tenant settings updated", zap.String("tenant_id", tenantID))
	return nil
}

// DeleteTenant soft-deletes a tenant by changing status to inactive
func (s *TenantService) DeleteTenant(tenantID string) error {
	return s.ChangeTenantStatus(tenantID, models.TenantStatusInactive)
}

// GetTenantByName returns a tenant by name (helper method)
func (s *TenantService) GetTenantByName(name string) (*models.Tenant, error) {
	tenants, err := s.tenantRepo.List()
	if err != nil {
		return nil, err
	}

	for _, t := range tenants {
		if t.Name == name {
			return t, nil
		}
	}

	return nil, errors.New("tenant not found")
}
