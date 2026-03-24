package repository

import (
	"sync"
	"time"

	"github.com/google/uuid"
	"identity_service/internal/models"
)

// MockUserRepository is a mock implementation for testing
type MockUserRepository struct {
	mu    sync.RWMutex
	users map[string]*models.User
}

// NewMockUserRepository creates a new mock user repository
func NewMockUserRepository() *MockUserRepository {
	return &MockUserRepository{
		users: make(map[string]*models.User),
	}
}

// Create creates a new user (implements UserRepositoryInterface)
func (r *MockUserRepository) Create(user *models.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.users[user.ID] = user
	return nil
}

// GetByID retrieves a user by ID (implements UserRepositoryInterface)
func (r *MockUserRepository) GetByID(id string) (*models.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if user, ok := r.users[id]; ok {
		return user, nil
	}
	return nil, ErrUserNotFound
}

// GetByEmail retrieves a user by email
func (r *MockUserRepository) GetByEmail(email string) (*models.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, user := range r.users {
		if user.Email == email {
			return user, nil
		}
	}
	return nil, ErrUserNotFound
}

// Update updates an existing user (implements UserRepositoryInterface)
func (r *MockUserRepository) Update(user *models.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.users[user.ID]; !ok {
		return ErrUserNotFound
	}
	r.users[user.ID] = user
	return nil
}

// MockTenantRepository is a mock implementation for testing
type MockTenantRepository struct {
	mu      sync.RWMutex
	tenants map[string]*models.Tenant
}

// NewMockTenantRepository creates a new mock tenant repository
func NewMockTenantRepository() *MockTenantRepository {
	return &MockTenantRepository{
		tenants: make(map[string]*models.Tenant),
	}
}

// Create creates a new tenant (implements TenantRepositoryInterface)
func (r *MockTenantRepository) Create(tenant *models.Tenant) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tenants[tenant.ID] = tenant
	return nil
}

// GetByID retrieves a tenant by ID (implements TenantRepositoryInterface)
func (r *MockTenantRepository) GetByID(id string) (*models.Tenant, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if tenant, ok := r.tenants[id]; ok {
		return tenant, nil
	}
	return nil, ErrTenantNotFound
}

// GetByName retrieves a tenant by name
func (r *MockTenantRepository) GetByName(name string) (*models.Tenant, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, tenant := range r.tenants {
		if tenant.Name == name {
			return tenant, nil
		}
	}
	return nil, ErrTenantNotFound
}

// MockUser returns a new user for testing
func MockUser(email, passwordHash, tenantID string) *models.User {
	return &models.User{
		ID:                uuid.New().String(),
		TenantID:          tenantID,
		Email:             email,
		Name:              "",
		PreferredCurrency: "HKD",
		PasswordHash:      passwordHash,
		Status:            models.UserStatusActive,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}
}

// MockTenant returns a new tenant for testing
func MockTenant(name string) *models.Tenant {
	return &models.Tenant{
		ID:        uuid.New().String(),
		Name:      name,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}
