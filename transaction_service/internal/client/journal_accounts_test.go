package client

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSelectAccountsByCodePrefersMatchingCurrencyAndActive(t *testing.T) {
	accounts := []journalAccount{
		{
			ID:       "cash-usd",
			Code:     journalAccountCash,
			Type:     accountTypeAsset,
			Currency: "USD",
			Status:   accountStatusActive,
		},
		{
			ID:       "cash-hkd-inactive",
			Code:     journalAccountCash,
			Type:     accountTypeAsset,
			Currency: "HKD",
			Status:   "INACTIVE",
		},
		{
			ID:       "cash-hkd-active",
			Code:     journalAccountCash,
			Type:     accountTypeAsset,
			Currency: "HKD",
			Status:   accountStatusActive,
		},
		{
			ID:       "income-hkd",
			Code:     journalAccountIncome,
			Type:     accountTypeIncome,
			Currency: "HKD",
			Status:   accountStatusActive,
		},
	}

	selected := selectAccountsByCode(accounts, "HKD")

	require.Contains(t, selected, journalAccountCash)
	require.Contains(t, selected, journalAccountIncome)
	assert.Equal(t, "cash-hkd-active", selected[journalAccountCash].ID)
	assert.Equal(t, "income-hkd", selected[journalAccountIncome].ID)
}

func TestPreferJournalAccountPrefersActiveWhenCurrencyMatches(t *testing.T) {
	current := journalAccount{
		ID:       "cash-inactive",
		Code:     journalAccountCash,
		Currency: "HKD",
		Status:   "INACTIVE",
	}
	candidate := journalAccount{
		ID:       "cash-active",
		Code:     journalAccountCash,
		Currency: "HKD",
		Status:   accountStatusActive,
	}

	assert.True(t, preferJournalAccount(current, candidate, "HKD"))
	assert.False(t, preferJournalAccount(candidate, current, "HKD"))
}
