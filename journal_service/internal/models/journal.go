package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type JournalEntry struct {
	ID          string        `json:"id" ch:"id"`
	TenantID    string        `json:"tenantId" ch:"tenant_id"`
	Date        time.Time     `json:"date" ch:"date"`
	Description string        `json:"description" ch:"description"`
	Status      EntryStatus   `json:"status" ch:"status"`
	Lines       []*JournalLine `json:"lines" ch:"-"`
	DrTotal     decimal.Decimal `json:"drTotal" ch:"dr_total"`
	CrTotal     decimal.Decimal `json:"crTotal" ch:"cr_total"`
	CreatedAt   time.Time     `json:"createdAt" ch:"created_at"`
	UpdatedAt   time.Time     `json:"updatedAt" ch:"updated_at"`
}

type JournalLine struct {
	ID        string        `json:"id" ch:"id"`
	EntryID   string        `json:"entryId" ch:"entry_id"`
	AccountID string        `json:"accountId" ch:"account_id"`
	Direction LineDirection `json:"direction" ch:"direction"`
	Amount    decimal.Decimal `json:"amount" ch:"amount"`
	Currency  string        `json:"currency" ch:"currency"`
	CreatedAt time.Time     `json:"createdAt" ch:"created_at"`
}
