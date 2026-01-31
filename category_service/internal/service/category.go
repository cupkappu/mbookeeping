package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/mbookeeping/category_service/internal/models"
	"github.com/mbookeeping/category_service/internal/repository"
	"go.uber.org/zap"
)

var (
	ErrCategoryNotFound = errors.New("category not found")
	ErrInvalidCategory  = errors.New("invalid category")
	ErrCategoryExists   = errors.New("category already exists")
)

// CategoryService handles category business logic
type CategoryService struct {
	repo   repository.CategoryRepositoryInterface
	logger *zap.Logger
}

// NewCategoryService creates a new category service
func NewCategoryService(repo repository.CategoryRepositoryInterface, logger *zap.Logger) *CategoryService {
	return &CategoryService{
		repo:   repo,
		logger: logger,
	}
}

// CreateCategoryInput represents input for creating a category
type CreateCategoryInput struct {
	Name     string
	Type     models.CategoryType
	ParentID *uuid.UUID
	Icon     string
}

// Create creates a new category
func (s *CategoryService) Create(ctx context.Context, tenantID, userID uuid.UUID, input CreateCategoryInput) (*models.Category, error) {
	// Validate input
	if input.Name == "" {
		return nil, fmt.Errorf("%w: name is required", ErrInvalidCategory)
	}
	if input.Type == "" {
		return nil, fmt.Errorf("%w: type is required", ErrInvalidCategory)
	}

	category := &models.Category{
		ID:       uuid.New(),
		TenantID: tenantID,
		Name:     input.Name,
		Type:     input.Type,
		ParentID: input.ParentID,
		Icon:     input.Icon,
		Sort:     0,
		IsSystem: false,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.repo.Create(ctx, category); err != nil {
		s.logger.Error("failed to create category", zap.Error(err))
		return nil, fmt.Errorf("failed to create category: %w", err)
	}

	return category, nil
}

// GetByID retrieves a category by ID
func (s *CategoryService) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*models.Category, error) {
	category, err := s.repo.GetByID(ctx, tenantID, id)
	if err != nil {
		s.logger.Error("failed to get category", zap.Error(err))
		return nil, fmt.Errorf("failed to get category: %w", err)
	}
	if category == nil {
		return nil, ErrCategoryNotFound
	}
	return category, nil
}

// List lists categories for a tenant
func (s *CategoryService) List(ctx context.Context, tenantID uuid.UUID, categoryType *models.CategoryType) ([]*models.Category, error) {
	categories, err := s.repo.List(ctx, tenantID, categoryType)
	if err != nil {
		s.logger.Error("failed to list categories", zap.Error(err))
		return nil, fmt.Errorf("failed to list categories: %w", err)
	}
	return categories, nil
}

// ListTree lists categories as a tree structure
func (s *CategoryService) ListTree(ctx context.Context, tenantID uuid.UUID) ([]*models.Category, error) {
	categories, err := s.repo.ListTree(ctx, tenantID)
	if err != nil {
		s.logger.Error("failed to list category tree", zap.Error(err))
		return nil, fmt.Errorf("failed to list category tree: %w", err)
	}
	return categories, nil
}

// Update updates a category
func (s *CategoryService) Update(ctx context.Context, tenantID, id uuid.UUID, input CreateCategoryInput) (*models.Category, error) {
	category, err := s.GetByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}

	if input.Name != "" {
		category.Name = input.Name
	}
	if input.Type != "" {
		category.Type = input.Type
	}
	if input.ParentID != nil {
		category.ParentID = input.ParentID
	}
	if input.Icon != "" {
		category.Icon = input.Icon
	}
	category.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, category); err != nil {
		s.logger.Error("failed to update category", zap.Error(err))
		return nil, fmt.Errorf("failed to update category: %w", err)
	}

	return category, nil
}

// Delete deletes a category
func (s *CategoryService) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
	_, err := s.GetByID(ctx, tenantID, id)
	if err != nil {
		return err
	}

	if err := s.repo.Delete(ctx, tenantID, id); err != nil {
		s.logger.Error("failed to delete category", zap.Error(err))
		return fmt.Errorf("failed to delete category: %w", err)
	}

	return nil
}

// GetExpenseCategories gets all expense categories
func (s *CategoryService) GetExpenseCategories(ctx context.Context, tenantID uuid.UUID) ([]*models.Category, error) {
	categoryType := models.CategoryTypeExpense
	return s.List(ctx, tenantID, &categoryType)
}

// GetIncomeCategories gets all income categories
func (s *CategoryService) GetIncomeCategories(ctx context.Context, tenantID uuid.UUID) ([]*models.Category, error) {
	categoryType := models.CategoryTypeIncome
	return s.List(ctx, tenantID, &categoryType)
}

// GetTransferCategories gets all transfer categories
func (s *CategoryService) GetTransferCategories(ctx context.Context, tenantID uuid.UUID) ([]*models.Category, error) {
	categoryType := models.CategoryTypeTransfer
	return s.List(ctx, tenantID, &categoryType)
}
