package models

import (
	"time"

	"github.com/google/uuid"
)

// TenantStatus represents the status of a tenant
type TenantStatus string

const (
	TenantStatusActive    TenantStatus = "ACTIVE"
	TenantStatusInactive  TenantStatus = "INACTIVE"
	TenantStatusSuspended TenantStatus = "SUSPENDED"
)

// TenantPlan represents the subscription plan of a tenant
type TenantPlan string

const (
	TenantPlanFree       TenantPlan = "free"
	TenantPlanBasic      TenantPlan = "basic"
	TenantPlanPremium    TenantPlan = "premium"
	TenantPlanEnterprise TenantPlan = "enterprise"
)

// Tenant represents a tenant/organization
type Tenant struct {
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Plan      TenantPlan     `json:"plan"`
	Status    TenantStatus   `json:"status"`
	Settings  TenantSettings `json:"settings"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

// TenantSettings represents the settings for a tenant
type TenantSettings struct {
	MaxUsers          int             `json:"max_users"`
	MaxStorage        int64           `json:"max_storage_bytes"`
	AllowCustomDomain bool            `json:"allow_custom_domain"`
	FeatureFlags      map[string]bool `json:"feature_flags"`
}

// NewTenant creates a new Tenant with generated UUID
func NewTenant(name string, plan TenantPlan) *Tenant {
	now := time.Now().UTC()
	return &Tenant{
		ID:        uuid.New().String(),
		Name:      name,
		Plan:      plan,
		Status:    TenantStatusActive,
		Settings:  GetDefaultSettings(plan),
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func GetDefaultSettings(plan TenantPlan) TenantSettings {
	settings := TenantSettings{
		MaxUsers:          5,
		MaxStorage:        1024 * 1024 * 1024, // 1GB
		AllowCustomDomain: false,
		FeatureFlags:      make(map[string]bool),
	}

	switch plan {
	case TenantPlanBasic:
		settings.MaxUsers = 25
		settings.MaxStorage = 10 * 1024 * 1024 * 1024 // 10GB
	case TenantPlanPremium:
		settings.MaxUsers = 100
		settings.MaxStorage = 100 * 1024 * 1024 * 1024 // 100GB
		settings.AllowCustomDomain = true
	case TenantPlanEnterprise:
		settings.MaxUsers = -1   // unlimited
		settings.MaxStorage = -1 // unlimited
		settings.AllowCustomDomain = true
	}

	return settings
}
