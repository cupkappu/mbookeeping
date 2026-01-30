package models

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func TestAccountType_IsValid(t *testing.T) {
	t.Run("returns true for valid account types", func(t *testing.T) {
		assert.True(t, AccountTypeAsset.IsValid())
		assert.True(t, AccountTypeLiability.IsValid())
		assert.True(t, AccountTypeEquity.IsValid())
		assert.True(t, AccountTypeIncome.IsValid())
		assert.True(t, AccountTypeExpense.IsValid())
	})

	t.Run("returns false for invalid account type", func(t *testing.T) {
		assert.False(t, AccountType("INVALID").IsValid())
		assert.False(t, AccountType("").IsValid())
		assert.False(t, AccountType("asset").IsValid()) // case sensitive
	})
}

func TestAccountStatus(t *testing.T) {
	t.Run("status constants have correct values", func(t *testing.T) {
		assert.Equal(t, AccountStatus("ACTIVE"), AccountStatusActive)
		assert.Equal(t, AccountStatus("INACTIVE"), AccountStatusInactive)
		assert.Equal(t, AccountStatus("CLOSED"), AccountStatusClosed)
	})
}

func TestEntryStatus(t *testing.T) {
	t.Run("entry status constants have correct values", func(t *testing.T) {
		assert.Equal(t, EntryStatus("DRAFT"), EntryStatusDraft)
		assert.Equal(t, EntryStatus("POSTED"), EntryStatusPosted)
		assert.Equal(t, EntryStatus("VOIDED"), EntryStatusVoided)
	})
}

func TestLineDirection(t *testing.T) {
	t.Run("line direction constants have correct values", func(t *testing.T) {
		assert.Equal(t, LineDirection("DEBIT"), LineDirectionDebit)
		assert.Equal(t, LineDirection("CREDIT"), LineDirectionCredit)
	})
}

func TestJournalEntry(t *testing.T) {
	t.Run("creates journal entry with defaults", func(t *testing.T) {
		entry := &JournalEntry{
			ID:          "test-id",
			TenantID:    "tenant-1",
			Date:        time.Now(),
			Description: "Test entry",
			Status:      EntryStatusDraft,
			DrTotal:     decimal.NewFromInt(100),
			CrTotal:     decimal.NewFromInt(100),
		}

		assert.Equal(t, "test-id", entry.ID)
		assert.Equal(t, "tenant-1", entry.TenantID)
		assert.Equal(t, "Test entry", entry.Description)
		assert.Equal(t, EntryStatusDraft, entry.Status)
		assert.True(t, entry.DrTotal.Equal(decimal.NewFromInt(100)))
		assert.True(t, entry.CrTotal.Equal(decimal.NewFromInt(100)))
	})
}

func TestJournalLine(t *testing.T) {
	t.Run("creates journal line with values", func(t *testing.T) {
		line := &JournalLine{
			ID:        "line-1",
			EntryID:   "entry-1",
			AccountID: "acc-1",
			Direction: LineDirectionDebit,
			Amount:    decimal.NewFromInt(500),
			Currency:  "USD",
		}

		assert.Equal(t, "line-1", line.ID)
		assert.Equal(t, "entry-1", line.EntryID)
		assert.Equal(t, "acc-1", line.AccountID)
		assert.Equal(t, LineDirectionDebit, line.Direction)
		assert.True(t, line.Amount.Equal(decimal.NewFromInt(500)))
		assert.Equal(t, "USD", line.Currency)
	})
}

func TestAccount(t *testing.T) {
	t.Run("creates account with values", func(t *testing.T) {
		account := &Account{
			ID:        "acc-1",
			TenantID:  "tenant-1",
			Code:      "1001",
			Name:      "Cash",
			Type:      AccountTypeAsset,
			Currency:  "USD",
			Balance:   decimal.NewFromInt(1000),
			Status:    AccountStatusActive,
		}

		assert.Equal(t, "acc-1", account.ID)
		assert.Equal(t, "tenant-1", account.TenantID)
		assert.Equal(t, "1001", account.Code)
		assert.Equal(t, "Cash", account.Name)
		assert.Equal(t, AccountTypeAsset, account.Type)
		assert.Equal(t, "USD", account.Currency)
		assert.True(t, account.Balance.Equal(decimal.NewFromInt(1000)))
		assert.Equal(t, AccountStatusActive, account.Status)
	})
}
