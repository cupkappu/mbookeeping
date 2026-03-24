package models

import (
	"time"

	"github.com/google/uuid"
)

// UserStatus represents the status of a user account
type UserStatus string

const (
	UserStatusActive   UserStatus = "ACTIVE"
	UserStatusInactive UserStatus = "INACTIVE"
	UserStatusDeleted  UserStatus = "DELETED"
)

// User represents a user in the identity service
type User struct {
	ID                string     `json:"id"`
	TenantID          string     `json:"tenant_id"`
	Email             string     `json:"email"`
	Name              string     `json:"name"`
	PreferredCurrency string     `json:"preferred_currency"`
	PasswordHash      string     `json:"-"`
	Status            UserStatus `json:"status"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

// NewUser creates a new User with generated UUID
func NewUser(email, passwordHash, tenantID string) *User {
	now := time.Now().UTC()
	return &User{
		ID:                uuid.New().String(),
		TenantID:          tenantID,
		Email:             email,
		Name:              "",
		PreferredCurrency: "HKD",
		PasswordHash:      passwordHash,
		Status:            UserStatusActive,
		CreatedAt:         now,
		UpdatedAt:         now,
	}
}

// Tenant represents a tenant/organization
type Tenant struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// NewTenant creates a new Tenant with generated UUID
func NewTenant(name string) *Tenant {
	now := time.Now().UTC()
	return &Tenant{
		ID:        uuid.New().String(),
		Name:      name,
		CreatedAt: now,
		UpdatedAt: now,
	}
}
