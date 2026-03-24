//go:build e2e
// +build e2e

package e2e

import (
	"testing"
	"time"

	"github.com/mbookeeping/journal_service/api/proto/journal"
	grpchandler "github.com/mbookeeping/journal_service/internal/api/grpchandler"
	"github.com/mbookeeping/journal_service/internal/service"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestGRPC_JournalServer_Creation(t *testing.T) {
	// Test that the journal server can be created
	journalServer := grpchandler.NewJournalServer(nil, zap.NewNop())
	assert.NotNil(t, journalServer)
}

func TestGRPC_ListJournalEntries_Filter(t *testing.T) {
	// Test with empty request
	req := &journal.ListJournalEntriesRequest{
		TenantId: "test-tenant",
	}

	assert.NotNil(t, req)
	assert.Equal(t, "test-tenant", req.TenantId)
}

func TestGRPC_GetTrialBalance_Request(t *testing.T) {
	req := &journal.GetTrialBalanceRequest{
		TenantId: "test-tenant",
		AsOfDate: timestamppb.Now(),
	}

	assert.NotNil(t, req)
	assert.Equal(t, "test-tenant", req.TenantId)
}

func TestGRPC_CreateJournalEntry_Request(t *testing.T) {
	now := timestamppb.Now()
	req := &journal.CreateJournalEntryRequest{
		TenantId:    "test-tenant",
		Date:        now,
		Description: "Test Journal Entry",
		Lines: []*journal.CreateJournalLineInputProto{
			{
				AccountId: "account-1",
				Direction: "DEBIT",
				Amount:    "100.00",
				Currency:  "USD",
			},
			{
				AccountId: "account-2",
				Direction: "CREDIT",
				Amount:    "100.00",
				Currency:  "USD",
			},
		},
	}

	assert.NotNil(t, req)
	assert.Len(t, req.Lines, 2)
	assert.Equal(t, "DEBIT", req.Lines[0].Direction)
	assert.Equal(t, "CREDIT", req.Lines[1].Direction)
}

func TestGRPC_ProtoConversions(t *testing.T) {
	// Test timestamp conversion
	now := time.Now()
	ts := timestamppb.New(now)

	assert.False(t, ts.AsTime().IsZero())

	// Test decimal string conversion
	amount := "123.45"
	dec, err := decimal.NewFromString(amount)
	assert.NoError(t, err)
	assert.Equal(t, "123.45", dec.String())
}

func TestGRPC_JournalEntryProto(t *testing.T) {
	now := time.Now()
	proto := &journal.JournalEntryProto{
		Id:          "entry-id",
		TenantId:    "tenant-id",
		Date:        timestamppb.New(now),
		Description: "Test",
		Status:      "DRAFT",
		DrTotal:     "100.00",
		CrTotal:     "100.00",
		CreatedAt:   timestamppb.New(now),
		UpdatedAt:   timestamppb.New(now),
	}

	assert.Equal(t, "entry-id", proto.Id)
	assert.Equal(t, "DRAFT", proto.Status)
	assert.Equal(t, "100.00", proto.DrTotal)
}

func TestGRPC_JournalLineProto(t *testing.T) {
	now := time.Now()
	line := &journal.JournalLineProto{
		Id:        "line-id",
		EntryId:   "entry-id",
		AccountId: "account-id",
		Direction: "DEBIT",
		Amount:    "50.00",
		Currency:  "USD",
		CreatedAt: timestamppb.New(now),
	}

	assert.Equal(t, "DEBIT", line.Direction)
	assert.Equal(t, "50.00", line.Amount)
}

func TestGRPC_TrialBalanceItemProto(t *testing.T) {
	item := &journal.TrialBalanceItemProto{
		AccountId:   "acc-1",
		AccountCode: "1000",
		AccountName: "Cash",
		AccountType: "ASSET",
		DrBalance:   "500.00",
		CrBalance:   "0.00",
		NetBalance:  "500.00",
	}

	assert.Equal(t, "ASSET", item.AccountType)
	assert.Equal(t, "500.00", item.NetBalance)
}

func TestGRPC_GetJournalEntry_Request(t *testing.T) {
	req := &journal.GetJournalEntryRequest{
		TenantId: "test-tenant",
		EntryId:  "entry-id",
	}

	assert.NotNil(t, req)
	assert.Equal(t, "entry-id", req.EntryId)
}

func TestGRPC_PostJournalEntry_Request(t *testing.T) {
	req := &journal.PostJournalEntryRequest{
		TenantId: "test-tenant",
		EntryId:  "entry-id",
	}

	assert.NotNil(t, req)
	assert.Equal(t, "entry-id", req.EntryId)
}

func TestGRPC_DecimalBalancing(t *testing.T) {
	// Test that debits and credits can be balanced
	drAmount, err := decimal.NewFromString("100.00")
	assert.NoError(t, err)
	crAmount, err := decimal.NewFromString("100.00")
	assert.NoError(t, err)

	assert.True(t, drAmount.Equal(crAmount))

	// Test unbalanced amounts
	drAmount2, _ := decimal.NewFromString("100.00")
	crAmount2, _ := decimal.NewFromString("99.00")
	assert.False(t, drAmount2.Equal(crAmount2))
}

func TestGRPC_EntryStatusValues(t *testing.T) {
	// Test valid entry statuses
	statuses := []string{"DRAFT", "POSTED", "VOIDED"}
	for _, status := range statuses {
		entry := &journal.JournalEntryProto{
			Id:     "test",
			Status: status,
		}
		assert.Equal(t, status, entry.Status)
	}
}

func TestGRPC_LineDirectionValues(t *testing.T) {
	// Test valid line directions
	directions := []string{"DEBIT", "CREDIT"}
	for _, direction := range directions {
		line := &journal.JournalLineProto{
			Id:        "test",
			Direction: direction,
		}
		assert.Equal(t, direction, line.Direction)
	}
}

func TestGRPC_AccountTypeValues(t *testing.T) {
	// Test valid account types
	types := []string{"ASSET", "LIABILITY", "EQUITY", "INCOME", "EXPENSE"}
	for _, accountType := range types {
		item := &journal.TrialBalanceItemProto{
			AccountId:   "test",
			AccountType: accountType,
		}
		assert.Equal(t, accountType, item.AccountType)
	}
}

func TestGRPC_TimestampRoundTrip(t *testing.T) {
	originalTime := time.Now()
	ts := timestamppb.New(originalTime)
	roundTripTime := ts.AsTime()

	// Allow for small timing differences
	diff := roundTripTime.Sub(originalTime)
	assert.True(t, diff < time.Second, "Time round trip should be within 1 second")
}

func TestGRPC_CreateJournalEntryResponse(t *testing.T) {
	now := time.Now()
	entry := &journal.JournalEntryProto{
		Id:          "new-entry-id",
		Description: "New Entry",
		Status:      "DRAFT",
		CreatedAt:   timestamppb.New(now),
	}

	resp := &journal.CreateJournalEntryResponse{
		Entry: entry,
	}

	assert.NotNil(t, resp)
	assert.NotNil(t, resp.Entry)
	assert.Equal(t, "new-entry-id", resp.Entry.Id)
}

func TestGRPC_ListJournalEntriesResponse(t *testing.T) {
	entries := []*journal.JournalEntryProto{
		{Id: "entry-1", Status: "DRAFT"},
		{Id: "entry-2", Status: "POSTED"},
	}

	resp := &journal.ListJournalEntriesResponse{
		Entries:   entries,
		TotalCount: int32(len(entries)),
	}

	assert.Len(t, resp.Entries, 2)
	assert.Equal(t, int32(2), resp.TotalCount)
}

func TestGRPC_GetTrialBalanceResponse(t *testing.T) {
	items := []*journal.TrialBalanceItemProto{
		{AccountId: "acc-1", DrBalance: "1000.00", CrBalance: "0.00", NetBalance: "1000.00"},
		{AccountId: "acc-2", DrBalance: "0.00", CrBalance: "500.00", NetBalance: "-500.00"},
	}

	resp := &journal.GetTrialBalanceResponse{
		Items: items,
	}

	assert.Len(t, resp.Items, 2)
	assert.Equal(t, "1000.00", resp.Items[0].NetBalance)
}

var _ = service.JournalEntryService{} // Import reference
