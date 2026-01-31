package repository

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/mbookeeping/category_service/internal/models"
)

// CategoryRepositoryInterface defines the interface for category data access
type CategoryRepositoryInterface interface {
	Create(ctx context.Context, c *models.Category) error
	GetByID(ctx context.Context, tenantID, id uuid.UUID) (*models.Category, error)
	List(ctx context.Context, tenantID uuid.UUID, categoryType *models.CategoryType) ([]*models.Category, error)
	ListTree(ctx context.Context, tenantID uuid.UUID) ([]*models.Category, error)
	Update(ctx context.Context, c *models.Category) error
	Delete(ctx context.Context, tenantID, id uuid.UUID) error
}

// MockCategoryRepository is a mock implementation for testing
type MockCategoryRepository struct {
	mu         sync.RWMutex
	categories map[uuid.UUID]*models.Category
	tenantID   string
}

// NewMockCategoryRepository creates a new mock category repository
func NewMockCategoryRepository() *MockCategoryRepository {
	return &MockCategoryRepository{
		categories: make(map[uuid.UUID]*models.Category),
		tenantID:   "11111111-1111-1111-1111-111111111111",
	}
}

func (m *MockCategoryRepository) SetTenantID(tenantID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tenantID = tenantID
}

func (m *MockCategoryRepository) Create(ctx context.Context, c *models.Category) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	c.CreatedAt = time.Now()
	c.UpdatedAt = time.Now()
	m.categories[c.ID] = c
	return nil
}

func (m *MockCategoryRepository) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*models.Category, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if c, ok := m.categories[id]; ok && c.TenantID == tenantID {
		return c, nil
	}
	return nil, nil
}

func (m *MockCategoryRepository) List(ctx context.Context, tenantID uuid.UUID, categoryType *models.CategoryType) ([]*models.Category, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var result []*models.Category
	for _, c := range m.categories {
		if c.TenantID == tenantID {
			if categoryType == nil || c.Type == *categoryType {
				result = append(result, c)
			}
		}
	}
	return result, nil
}

func (m *MockCategoryRepository) ListTree(ctx context.Context, tenantID uuid.UUID) ([]*models.Category, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var result []*models.Category
	for _, c := range m.categories {
		if c.TenantID == tenantID {
			result = append(result, c)
		}
	}
	return result, nil
}

func (m *MockCategoryRepository) Update(ctx context.Context, c *models.Category) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if existing, ok := m.categories[c.ID]; ok && existing.TenantID == c.TenantID {
		c.UpdatedAt = time.Now()
		m.categories[c.ID] = c
	}
	return nil
}

func (m *MockCategoryRepository) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if c, ok := m.categories[id]; ok && c.TenantID == tenantID {
		delete(m.categories, id)
	}
	return nil
}

func (m *MockCategoryRepository) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.categories = make(map[uuid.UUID]*models.Category)
}

// Helper functions for creating test data
func CreateTestCategory(id, name string, categoryType models.CategoryType, parentID *uuid.UUID) *models.Category {
	return &models.Category{
		ID:       uuid.MustParse(id),
		TenantID: uuid.MustParse("11111111-1111-1111-1111-111111111111"),
		Name:     name,
		Type:     categoryType,
		ParentID: parentID,
		Sort:     0,
		Icon:     "",
		IsSystem: false,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}
