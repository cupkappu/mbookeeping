package models

type AccountType string

const (
	AccountTypeAsset     AccountType = "ASSET"
	AccountTypeLiability AccountType = "LIABILITY"
	AccountTypeEquity    AccountType = "EQUITY"
	AccountTypeIncome    AccountType = "INCOME"
	AccountTypeExpense   AccountType = "EXPENSE"
)

func (t AccountType) IsValid() bool {
	switch t {
	case AccountTypeAsset, AccountTypeLiability, AccountTypeEquity,
		AccountTypeIncome, AccountTypeExpense:
		return true
	}
	return false
}

type AccountStatus string

const (
	AccountStatusActive   AccountStatus = "ACTIVE"
	AccountStatusInactive AccountStatus = "INACTIVE"
	AccountStatusClosed   AccountStatus = "CLOSED"
)

type EntryStatus string

const (
	EntryStatusDraft   EntryStatus = "DRAFT"
	EntryStatusPosted  EntryStatus = "POSTED"
	EntryStatusVoided  EntryStatus = "VOIDED"
)

type LineDirection string

const (
	LineDirectionDebit  LineDirection = "DEBIT"
	LineDirectionCredit LineDirection = "CREDIT"
)
