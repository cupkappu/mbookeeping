package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type Account struct {
	ID        string          `json:"id" ch:"id"`
	TenantID  string          `json:"tenantId" ch:"tenant_id"`
	Code      string          `json:"code" ch:"code"`
	Name      string          `json:"name" ch:"name"`
	Type      AccountType     `json:"type" ch:"type"`
	Currency  string          `json:"currency" ch:"currency"`
	Balance   decimal.Decimal `json:"balance" ch:"balance"`
	Status    AccountStatus   `json:"status" ch:"status"`
	CreatedAt time.Time       `json:"createdAt" ch:"created_at"`
	UpdatedAt time.Time       `json:"updatedAt" ch:"updated_at"`
}
