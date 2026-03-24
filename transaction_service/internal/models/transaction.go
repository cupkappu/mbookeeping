package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// TransactionType represents the type of transaction
type TransactionType string

const (
	TransactionTypeExpense   TransactionType = "EXPENSE"   // 普通消费
	TransactionTypeIncome    TransactionType = "INCOME"    // 普通收入
	TransactionTypeTransfer  TransactionType = "TRANSFER"  // 用户间转账
	TransactionTypeAASplit   TransactionType = "AA_SPLIT"  // AA 分摊
	TransactionTypeExchange  TransactionType = "EXCHANGE"  // 跨资产兑换
	TransactionTypeRepayment TransactionType = "REPAYMENT" // 还款
)

// TransactionStatus represents the status of a transaction
type TransactionStatus string

const (
	TransactionStatusPending   TransactionStatus = "PENDING"
	TransactionStatusCompleted TransactionStatus = "COMPLETED"
	TransactionStatusCancelled TransactionStatus = "CANCELLED"
)

// Direction represents the direction of a leg
type Direction string

const (
	DirectionExpense    Direction = "EXPENSE"    // 支出
	DirectionIncome     Direction = "INCOME"     // 收入
	DirectionReceivable Direction = "RECEIVABLE" // 应收
	DirectionPayable    Direction = "PAYABLE"    // 应付
	DirectionWaive      Direction = "WAIVE"      // 权责放弃
)

// PartyType represents the type of party
type PartyType string

const (
	PartyTypeUser     PartyType = "USER"     // 用户
	PartyTypeExternal PartyType = "EXTERNAL" // 外部
)

// Party represents a participant in a transaction
type Party struct {
	Type   PartyType  `json:"type" db:"type"`
	UserID *uuid.UUID `json:"user_id,omitempty" db:"user_id"`
	Name   string     `json:"name,omitempty" db:"name"`
}

// Transaction represents a financial transaction
type Transaction struct {
	ID                   uuid.UUID         `json:"id" db:"id"`
	TenantID             uuid.UUID         `json:"tenant_id" db:"tenant_id"`
	UserID               uuid.UUID         `json:"user_id" db:"user_id"`
	Type                 TransactionType   `json:"type" db:"type"`
	Description          string            `json:"description" db:"description"`
	Status               TransactionStatus `json:"status" db:"status"`
	CategoryID           *uuid.UUID        `json:"category_id,omitempty" db:"category_id"`
	SourceAccountID      *string           `json:"source_account_id,omitempty" db:"source_account_id"`
	DestinationAccountID *string           `json:"destination_account_id,omitempty" db:"destination_account_id"`
	JournalEntryID       *string           `json:"journal_entry_id,omitempty" db:"journal_entry_id"`
	OccurredAt           time.Time         `json:"occurred_at" db:"occurred_at"`
	CompletedAt          *time.Time        `json:"completed_at,omitempty" db:"completed_at"`
	Metadata             *string           `json:"metadata,omitempty" db:"metadata"`
	CreatedAt            time.Time         `json:"created_at" db:"created_at"`
	UpdatedAt            time.Time         `json:"updated_at" db:"updated_at"`
	Legs                 []*Leg            `json:"legs,omitempty"`
}

// Leg represents a single leg of a transaction
type Leg struct {
	ID            uuid.UUID         `json:"id" db:"id"`
	TransactionID uuid.UUID         `json:"transaction_id" db:"transaction_id"`
	FromParty     Party             `json:"from_party" db:"from_party"`
	ToParty       Party             `json:"to_party" db:"to_party"`
	Amount        decimal.Decimal   `json:"amount" db:"amount"`
	Currency      string            `json:"currency" db:"currency"`
	Direction     Direction         `json:"direction" db:"direction"`
	Status        TransactionStatus `json:"status" db:"status"`
	CreatedAt     time.Time         `json:"created_at" db:"created_at"`
}

// JournalEntryInput represents input for creating a journal entry from a transaction
type JournalEntryInput struct {
	Date        time.Time
	Description string
	Lines       []JournalLineInput
}

// TransactionEffectInput represents a semantic accounting event to be posted by journal_service.
type TransactionEffectInput struct {
	TransactionID        string
	TransactionType      string
	Description          string
	Currency             string
	OccurredAt           time.Time
	SourceAccountID      string
	DestinationAccountID string
	DestinationAmount    *decimal.Decimal
	DestinationCurrency  string
	Legs                 []TransactionEffectLegInput
}

type TransactionEffectLegInput struct {
	FromPartyType string
	ToPartyType   string
	Direction     string
	Amount        decimal.Decimal
}

type TransactionEffectResult struct {
	EntryID string
	Skipped bool
}

// JournalLineInput represents a line in a journal entry
type JournalLineInput struct {
	AccountID string
	Direction string // DEBIT or CREDIT
	Amount    decimal.Decimal
	Currency  string
}

// AccountType represents the type of account
type AccountType string

const (
	AccountTypeAsset     AccountType = "ASSET"
	AccountTypeLiability AccountType = "LIABILITY"
	AccountTypeEquity    AccountType = "EQUITY"
	AccountTypeIncome    AccountType = "INCOME"
	AccountTypeExpense   AccountType = "EXPENSE"
)

// TrialBalanceItem represents an item in the trial balance
type TrialBalanceItem struct {
	AccountID   string
	AccountCode string
	AccountName string
	AccountType AccountType
	DrBalance   decimal.Decimal
	CrBalance   decimal.Decimal
	NetBalance  decimal.Decimal
}
