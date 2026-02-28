package repository

import (
	"identity_service/internal/models"
)

// UserRepositoryInterface defines the interface for user data operations
type UserRepositoryInterface interface {
	Create(user *models.User) error
	GetByID(id string) (*models.User, error)
	GetByEmail(email string) (*models.User, error)
	Update(user *models.User) error
}

// TenantRepositoryInterface defines the interface for tenant data operations
type TenantRepositoryInterface interface {
	Create(tenant *models.Tenant) error
	GetByID(id string) (*models.Tenant, error)
}
