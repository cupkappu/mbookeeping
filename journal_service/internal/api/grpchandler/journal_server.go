package grpchandler

import (
	"context"
	"errors"
	"time"

	"github.com/mbookeeping/journal_service/api/proto/journal"
	"github.com/mbookeeping/journal_service/internal/models"
	"github.com/mbookeeping/journal_service/internal/repository"
	"github.com/mbookeeping/journal_service/internal/service"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var (
	ErrJournalNotFound   = errors.New("journal entry not found")
	ErrJournalNotBalanced = errors.New("journal entry is not balanced")
)

// JournalServer implements the journal gRPC service
type JournalServer struct {
	journal.UnimplementedJournalServiceServer
	entryService *service.JournalEntryService
	logger       *zap.Logger
}

// NewJournalServer creates a new journal gRPC server
func NewJournalServer(
	entryService *service.JournalEntryService,
	logger *zap.Logger,
) *JournalServer {
	return &JournalServer{
		entryService: entryService,
		logger:       logger,
	}
}

// CreateJournalEntry creates a new journal entry
func (s *JournalServer) CreateJournalEntry(ctx context.Context, req *journal.CreateJournalEntryRequest) (*journal.CreateJournalEntryResponse, error) {
	// Convert proto lines to service input
	lines := make([]service.CreateJournalLineInput, len(req.Lines))
	for i, line := range req.Lines {
		amount, err := decimal.NewFromString(line.Amount)
		if err != nil {
			return &journal.CreateJournalEntryResponse{
				ErrorMessage: "invalid amount format",
			}, nil
		}

		direction := models.LineDirectionDebit
		if line.Direction == "CREDIT" {
			direction = models.LineDirectionCredit
		}

		lines[i] = service.CreateJournalLineInput{
			AccountID: line.AccountId,
			Direction: direction,
			Amount:    amount,
			Currency:  line.Currency,
		}
	}

	desc := req.Description
	input := service.CreateJournalEntryInput{
		Date:        req.Date.AsTime(),
		Description: &desc,
		Lines:       lines,
	}

	entry, err := s.entryService.Create(ctx, req.TenantId, input)
	if err != nil {
		s.logger.Error("failed to create journal entry", zap.Error(err))
		return &journal.CreateJournalEntryResponse{
			ErrorMessage: err.Error(),
		}, nil
	}

	return &journal.CreateJournalEntryResponse{
		Entry: entryToProto(entry),
	}, nil
}

// GetJournalEntry retrieves a journal entry by ID
func (s *JournalServer) GetJournalEntry(ctx context.Context, req *journal.GetJournalEntryRequest) (*journal.GetJournalEntryResponse, error) {
	entry, err := s.entryService.GetByID(ctx, req.TenantId, req.EntryId)
	if err != nil {
		if errors.Is(err, service.ErrEntryNotFound) {
			return &journal.GetJournalEntryResponse{
				Entry:  nil,
				Found:  false,
				ErrorMessage: "",
			}, nil
		}
		s.logger.Error("failed to get journal entry", zap.Error(err))
		return &journal.GetJournalEntryResponse{
			ErrorMessage: err.Error(),
		}, nil
	}

	return &journal.GetJournalEntryResponse{
		Entry:  entryToProto(entry),
		Found:  true,
		ErrorMessage: "",
	}, nil
}

// ListJournalEntries lists journal entries with optional filters
func (s *JournalServer) ListJournalEntries(ctx context.Context, req *journal.ListJournalEntriesRequest) (*journal.ListJournalEntriesResponse, error) {
	filter := repository.JournalEntryFilter{
		From:      req.StartDate.AsTime(),
		To:        req.EndDate.AsTime(),
		AccountID: "", // Could add account filter if needed
	}

	entries, err := s.entryService.List(ctx, req.TenantId, filter)
	if err != nil {
		s.logger.Error("failed to list journal entries", zap.Error(err))
		return &journal.ListJournalEntriesResponse{
			Entries:   nil,
			TotalCount: 0,
		}, err
	}

	protos := make([]*journal.JournalEntryProto, len(entries))
	for i, entry := range entries {
		protos[i] = entryToProto(entry)
	}

	return &journal.ListJournalEntriesResponse{
		Entries:   protos,
		TotalCount: int32(len(entries)),
	}, nil
}

// PostJournalEntry posts a draft journal entry
func (s *JournalServer) PostJournalEntry(ctx context.Context, req *journal.PostJournalEntryRequest) (*journal.PostJournalEntryResponse, error) {
	entry, err := s.entryService.Post(ctx, req.TenantId, req.EntryId)
	if err != nil {
		s.logger.Error("failed to post journal entry", zap.Error(err))
		return &journal.PostJournalEntryResponse{
			Entry:  nil,
			ErrorMessage: err.Error(),
		}, nil
	}

	return &journal.PostJournalEntryResponse{
		Entry: entryToProto(entry),
	}, nil
}

// GetTrialBalance returns the trial balance for a tenant
func (s *JournalServer) GetTrialBalance(ctx context.Context, req *journal.GetTrialBalanceRequest) (*journal.GetTrialBalanceResponse, error) {
	var date time.Time
	if !req.AsOfDate.AsTime().IsZero() {
		date = req.AsOfDate.AsTime()
	}

	items, err := s.entryService.GetTrialBalance(ctx, req.TenantId, date)
	if err != nil {
		s.logger.Error("failed to get trial balance", zap.Error(err))
		return &journal.GetTrialBalanceResponse{
			Items:        nil,
			ErrorMessage: err.Error(),
		}, nil
	}

	protos := make([]*journal.TrialBalanceItemProto, len(items))
	for i, item := range items {
		protos[i] = &journal.TrialBalanceItemProto{
			AccountId:   item.AccountID,
			AccountCode: item.AccountCode,
			AccountName: item.AccountName,
			AccountType: string(item.AccountType),
			DrBalance:   item.DrBalance.String(),
			CrBalance:   item.CrBalance.String(),
			NetBalance:  item.NetBalance.String(),
		}
	}

	return &journal.GetTrialBalanceResponse{
		Items: protos,
	}, nil
}

// entryToProto converts a JournalEntry model to proto message
func entryToProto(entry *models.JournalEntry) *journal.JournalEntryProto {
	lines := make([]*journal.JournalLineProto, len(entry.Lines))
	for i, line := range entry.Lines {
		lines[i] = &journal.JournalLineProto{
			Id:        line.ID,
			EntryId:   line.EntryID,
			AccountId: line.AccountID,
			Direction: string(line.Direction),
			Amount:    line.Amount.String(),
			Currency:  line.Currency,
			CreatedAt: timestamppb.New(line.CreatedAt),
		}
	}

	return &journal.JournalEntryProto{
		Id:          entry.ID,
		TenantId:    entry.TenantID,
		Date:        timestamppb.New(entry.Date),
		Description: entry.Description,
		Status:      string(entry.Status),
		Lines:       lines,
		DrTotal:     entry.DrTotal.String(),
		CrTotal:     entry.CrTotal.String(),
		CreatedAt:   timestamppb.New(entry.CreatedAt),
		UpdatedAt:   timestamppb.New(entry.UpdatedAt),
	}
}
