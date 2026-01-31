package service

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/mbookeeping/category_service/internal/models"
	"github.com/mbookeeping/category_service/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func newTestCategoryService() (*CategoryService, *repository.MockCategoryRepository) {
	logger := zap.NewNop()
	repo := repository.NewMockCategoryRepository()
	svc := NewCategoryService(repo, logger)
	return svc, repo
}

func TestCreateCategory(t *testing.T) {
	svc, _ := newTestCategoryService()
	ctx := context.Background()
	tenantID := uuid.New()
	userID := uuid.New()

	t.Run("create expense category", func(t *testing.T) {
		category, err := svc.Create(ctx, tenantID, userID, CreateCategoryInput{
			Name: "餐饮",
			Type: models.CategoryTypeExpense,
			Icon: "🍔",
		})
		require.NoError(t, err)
		assert.NotNil(t, category)
		assert.NotEmpty(t, category.ID)
		assert.Equal(t, "餐饮", category.Name)
		assert.Equal(t, models.CategoryTypeExpense, category.Type)
		assert.Equal(t, "🍔", category.Icon)
		assert.False(t, category.IsSystem)
	})

	t.Run("create income category", func(t *testing.T) {
		category, err := svc.Create(ctx, tenantID, userID, CreateCategoryInput{
			Name: "工资",
			Type: models.CategoryTypeIncome,
			Icon: "💰",
		})
		require.NoError(t, err)
		assert.Equal(t, models.CategoryTypeIncome, category.Type)
	})

	t.Run("create category with parent", func(t *testing.T) {
		parentID := uuid.New()
		category, err := svc.Create(ctx, tenantID, userID, CreateCategoryInput{
			Name:     "午餐",
			Type:     models.CategoryTypeExpense,
			ParentID: &parentID,
		})
		require.NoError(t, err)
		assert.NotNil(t, category.ParentID)
		assert.Equal(t, parentID, *category.ParentID)
	})

	t.Run("create category without name fails", func(t *testing.T) {
		_, err := svc.Create(ctx, tenantID, userID, CreateCategoryInput{
			Name: "",
			Type: models.CategoryTypeExpense,
		})
		assert.ErrorIs(t, err, ErrInvalidCategory)
		assert.Contains(t, err.Error(), "name is required")
	})

	t.Run("create category without type fails", func(t *testing.T) {
		_, err := svc.Create(ctx, tenantID, userID, CreateCategoryInput{
			Name: "测试",
			Type: "",
		})
		assert.ErrorIs(t, err, ErrInvalidCategory)
		assert.Contains(t, err.Error(), "type is required")
	})
}

func TestGetByID(t *testing.T) {
	svc, _ := newTestCategoryService()
	ctx := context.Background()
	tenantID := uuid.New()
	userID := uuid.New()

	t.Run("category not found", func(t *testing.T) {
		randomID := uuid.New()
		category, err := svc.GetByID(ctx, tenantID, randomID)
		assert.ErrorIs(t, err, ErrCategoryNotFound)
		assert.Nil(t, category)
	})

	t.Run("get existing category", func(t *testing.T) {
		created, err := svc.Create(ctx, tenantID, userID, CreateCategoryInput{
			Name: "购物",
			Type: models.CategoryTypeExpense,
		})
		require.NoError(t, err)

		category, err := svc.GetByID(ctx, tenantID, created.ID)
		require.NoError(t, err)
		assert.NotNil(t, category)
		assert.Equal(t, created.ID, category.ID)
		assert.Equal(t, "购物", category.Name)
	})
}

func TestListCategories(t *testing.T) {
	svc, _ := newTestCategoryService()
	ctx := context.Background()
	tenantID := uuid.New()
	userID := uuid.New()

	t.Run("list all categories", func(t *testing.T) {
		// Create multiple categories
		_, err := svc.Create(ctx, tenantID, userID, CreateCategoryInput{Name: "餐饮", Type: models.CategoryTypeExpense})
		require.NoError(t, err)
		_, err = svc.Create(ctx, tenantID, userID, CreateCategoryInput{Name: "交通", Type: models.CategoryTypeExpense})
		require.NoError(t, err)
		_, err = svc.Create(ctx, tenantID, userID, CreateCategoryInput{Name: "工资", Type: models.CategoryTypeIncome})
		require.NoError(t, err)

		categories, err := svc.List(ctx, tenantID, nil)
		require.NoError(t, err)
		assert.Len(t, categories, 3)
	})

	t.Run("filter by type", func(t *testing.T) {
		categoryType := models.CategoryTypeExpense
		categories, err := svc.List(ctx, tenantID, &categoryType)
		require.NoError(t, err)
		assert.Len(t, categories, 2)
		for _, c := range categories {
			assert.Equal(t, models.CategoryTypeExpense, c.Type)
		}
	})

	t.Run("empty list for non-existent tenant", func(t *testing.T) {
		newTenantID := uuid.New()
		categories, err := svc.List(ctx, newTenantID, nil)
		require.NoError(t, err)
		assert.Len(t, categories, 0)
	})
}

func TestListTree(t *testing.T) {
	svc, _ := newTestCategoryService()
	ctx := context.Background()
	tenantID := uuid.New()
	userID := uuid.New()

	t.Run("list category tree", func(t *testing.T) {
		// Create parent category
		parent, err := svc.Create(ctx, tenantID, userID, CreateCategoryInput{
			Name: "餐饮",
			Type: models.CategoryTypeExpense,
		})
		require.NoError(t, err)

		// Create child categories
		_, err = svc.Create(ctx, tenantID, userID, CreateCategoryInput{
			Name:     "午餐",
			Type:     models.CategoryTypeExpense,
			ParentID: &parent.ID,
		})
		require.NoError(t, err)
		_, err = svc.Create(ctx, tenantID, userID, CreateCategoryInput{
			Name:     "晚餐",
			Type:     models.CategoryTypeExpense,
			ParentID: &parent.ID,
		})
		require.NoError(t, err)

		categories, err := svc.ListTree(ctx, tenantID)
		require.NoError(t, err)
		assert.Len(t, categories, 3)
	})
}

func TestUpdateCategory(t *testing.T) {
	svc, _ := newTestCategoryService()
	ctx := context.Background()
	tenantID := uuid.New()
	userID := uuid.New()

	t.Run("update category name", func(t *testing.T) {
		created, err := svc.Create(ctx, tenantID, userID, CreateCategoryInput{
			Name: "旧名称",
			Type: models.CategoryTypeExpense,
		})
		require.NoError(t, err)

		updated, err := svc.Update(ctx, tenantID, created.ID, CreateCategoryInput{
			Name: "新名称",
		})
		require.NoError(t, err)
		assert.Equal(t, "新名称", updated.Name)
	})

	t.Run("update category icon", func(t *testing.T) {
		created, err := svc.Create(ctx, tenantID, userID, CreateCategoryInput{
			Name: "购物",
			Type: models.CategoryTypeExpense,
			Icon: "🛍️",
		})
		require.NoError(t, err)

		updated, err := svc.Update(ctx, tenantID, created.ID, CreateCategoryInput{
			Icon: "🛒",
		})
		require.NoError(t, err)
		assert.Equal(t, "🛒", updated.Icon)
	})

	t.Run("update non-existent category fails", func(t *testing.T) {
		randomID := uuid.New()
		_, err := svc.Update(ctx, tenantID, randomID, CreateCategoryInput{
			Name: "测试",
		})
		assert.ErrorIs(t, err, ErrCategoryNotFound)
	})
}

func TestDeleteCategory(t *testing.T) {
	svc, _ := newTestCategoryService()
	ctx := context.Background()
	tenantID := uuid.New()
	userID := uuid.New()

	t.Run("delete category", func(t *testing.T) {
		created, err := svc.Create(ctx, tenantID, userID, CreateCategoryInput{
			Name: "待删除",
			Type: models.CategoryTypeExpense,
		})
		require.NoError(t, err)

		err = svc.Delete(ctx, tenantID, created.ID)
		require.NoError(t, err)

		// Verify deletion
		_, err = svc.GetByID(ctx, tenantID, created.ID)
		assert.ErrorIs(t, err, ErrCategoryNotFound)
	})

	t.Run("delete non-existent category fails", func(t *testing.T) {
		randomID := uuid.New()
		err := svc.Delete(ctx, tenantID, randomID)
		assert.ErrorIs(t, err, ErrCategoryNotFound)
	})
}

func TestGetExpenseCategories(t *testing.T) {
	svc, _ := newTestCategoryService()
	ctx := context.Background()
	tenantID := uuid.New()
	userID := uuid.New()

	t.Run("get expense categories only", func(t *testing.T) {
		_, err := svc.Create(ctx, tenantID, userID, CreateCategoryInput{Name: "餐饮", Type: models.CategoryTypeExpense})
		require.NoError(t, err)
		_, err = svc.Create(ctx, tenantID, userID, CreateCategoryInput{Name: "工资", Type: models.CategoryTypeIncome})
		require.NoError(t, err)
		_, err = svc.Create(ctx, tenantID, userID, CreateCategoryInput{Name: "交通", Type: models.CategoryTypeExpense})
		require.NoError(t, err)

		categories, err := svc.GetExpenseCategories(ctx, tenantID)
		require.NoError(t, err)
		assert.Len(t, categories, 2)
		for _, c := range categories {
			assert.Equal(t, models.CategoryTypeExpense, c.Type)
		}
	})
}

func TestGetIncomeCategories(t *testing.T) {
	svc, _ := newTestCategoryService()
	ctx := context.Background()
	tenantID := uuid.New()
	userID := uuid.New()

	t.Run("get income categories only", func(t *testing.T) {
		_, err := svc.Create(ctx, tenantID, userID, CreateCategoryInput{Name: "工资", Type: models.CategoryTypeIncome})
		require.NoError(t, err)
		_, err = svc.Create(ctx, tenantID, userID, CreateCategoryInput{Name: "奖金", Type: models.CategoryTypeIncome})
		require.NoError(t, err)
		_, err = svc.Create(ctx, tenantID, userID, CreateCategoryInput{Name: "购物", Type: models.CategoryTypeExpense})
		require.NoError(t, err)

		categories, err := svc.GetIncomeCategories(ctx, tenantID)
		require.NoError(t, err)
		assert.Len(t, categories, 2)
		for _, c := range categories {
			assert.Equal(t, models.CategoryTypeIncome, c.Type)
		}
	})
}

func TestGetTransferCategories(t *testing.T) {
	svc, _ := newTestCategoryService()
	ctx := context.Background()
	tenantID := uuid.New()
	userID := uuid.New()

	t.Run("get transfer categories", func(t *testing.T) {
		_, err := svc.Create(ctx, tenantID, userID, CreateCategoryInput{Name: "储蓄", Type: models.CategoryTypeTransfer})
		require.NoError(t, err)
		_, err = svc.Create(ctx, tenantID, userID, CreateCategoryInput{Name: "信用卡还款", Type: models.CategoryTypeTransfer})
		require.NoError(t, err)

		categories, err := svc.GetTransferCategories(ctx, tenantID)
		require.NoError(t, err)
		assert.Len(t, categories, 2)
		for _, c := range categories {
			assert.Equal(t, models.CategoryTypeTransfer, c.Type)
		}
	})
}

func TestCategoryTimestamps(t *testing.T) {
	svc, _ := newTestCategoryService()
	ctx := context.Background()
	tenantID := uuid.New()
	userID := uuid.New()

	t.Run("category has valid timestamps", func(t *testing.T) {
		before := time.Now()
		category, err := svc.Create(ctx, tenantID, userID, CreateCategoryInput{
			Name: "测试类别",
			Type: models.CategoryTypeExpense,
		})
		require.NoError(t, err)
		after := time.Now()

		assert.True(t, category.CreatedAt.After(before) || category.CreatedAt.Equal(before))
		assert.True(t, category.CreatedAt.Before(after) || category.CreatedAt.Equal(after))
		// Allow small difference between CreatedAt and UpdatedAt (within 1 second)
		assert.WithinDuration(t, category.CreatedAt, category.UpdatedAt, time.Second)
	})
}

func TestCategoryTypeConstants(t *testing.T) {
	tests := []struct {
		categoryType models.CategoryType
		want         string
	}{
		{models.CategoryTypeExpense, "EXPENSE"},
		{models.CategoryTypeIncome, "INCOME"},
		{models.CategoryTypeTransfer, "TRANSFER"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			assert.Equal(t, tt.want, string(tt.categoryType))
		})
	}
}

func TestCategoryWithSystemFlag(t *testing.T) {
	svc, _ := newTestCategoryService()
	ctx := context.Background()
	tenantID := uuid.New()
	userID := uuid.New()

	t.Run("user created category is not system", func(t *testing.T) {
		category, err := svc.Create(ctx, tenantID, userID, CreateCategoryInput{
			Name: "个人类别",
			Type: models.CategoryTypeExpense,
		})
		require.NoError(t, err)
		assert.False(t, category.IsSystem)
	})
}
