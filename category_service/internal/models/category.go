package models

import (
	"time"

	"github.com/google/uuid"
)

// CategoryType represents the type of category
type CategoryType string

const (
	CategoryTypeExpense  CategoryType = "EXPENSE"
	CategoryTypeIncome   CategoryType = "INCOME"
	CategoryTypeTransfer CategoryType = "TRANSFER"
)

// Category represents a transaction category
type Category struct {
	ID        uuid.UUID   `json:"id" db:"id"`
	TenantID  uuid.UUID   `json:"tenant_id" db:"tenant_id"`
	ParentID  *uuid.UUID  `json:"parent_id,omitempty" db:"parent_id"`
	Name      string      `json:"name" db:"name"`
	Type      CategoryType `json:"type" db:"type"`
	Sort      int         `json:"sort" db:"sort"`
	Icon      string      `json:"icon" db:"icon"`
	IsSystem  bool        `json:"is_system" db:"is_system"`
	CreatedAt time.Time   `json:"created_at" db:"created_at"`
	UpdatedAt time.Time   `json:"updated_at" db:"updated_at"`
}

// CategoryStatus represents the status of a category
type CategoryStatus string

const (
	CategoryStatusActive   CategoryStatus = "ACTIVE"
	CategoryStatusInactive CategoryStatus = "INACTIVE"
	CategoryStatusDeleted  CategoryStatus = "DELETED"
)
