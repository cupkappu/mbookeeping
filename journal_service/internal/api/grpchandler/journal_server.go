package grpchandler

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/mbookeeping/journal_service/api/proto/journal"
	"github.com/mbookeeping/journal_service/internal/models"
	"github.com/mbookeeping/journal_service/internal/repository"
	"github.com/mbookeeping/journal_service/internal/service"
	"github.com/mbookeeping/pkg/security"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var (
	ErrJournalNotFound    = errors.New("journal entry not found")
	ErrJournalNotBalanced = errors.New("journal entry is not balanced")
)

// JournalServer implements the journal gRPC service
type JournalServer struct {
	journal.UnimplementedJournalServiceServer
	entryService *service.JournalEntryService
	tenantRepo   repository.TenantRepositoryInterface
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

func (s *JournalServer) WithTenantRepository(tenantRepo repository.TenantRepositoryInterface) *JournalServer {
	s.tenantRepo = tenantRepo
	return s
}

// CreateJournalEntry creates a new journal entry
func (s *JournalServer) CreateJournalEntry(ctx context.Context, req *journal.CreateJournalEntryRequest) (*journal.CreateJournalEntryResponse, error) {
	tenantID, err := resolveTenantID(ctx, req.TenantId)
	if err != nil {
		return &journal.CreateJournalEntryResponse{
			ErrorMessage: err.Error(),
		}, nil
	}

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

	entry, err := s.entryService.Create(ctx, tenantID, input)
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
	tenantID, err := resolveTenantID(ctx, req.TenantId)
	if err != nil {
		return &journal.GetJournalEntryResponse{
			ErrorMessage: err.Error(),
		}, nil
	}

	entry, err := s.entryService.GetByID(ctx, tenantID, req.EntryId)
	if err != nil {
		if errors.Is(err, service.ErrEntryNotFound) {
			return &journal.GetJournalEntryResponse{
				Entry:        nil,
				Found:        false,
				ErrorMessage: "",
			}, nil
		}
		s.logger.Error("failed to get journal entry", zap.Error(err))
		return &journal.GetJournalEntryResponse{
			ErrorMessage: err.Error(),
		}, nil
	}

	return &journal.GetJournalEntryResponse{
		Entry:        entryToProto(entry),
		Found:        true,
		ErrorMessage: "",
	}, nil
}

// ListJournalEntries lists journal entries with optional filters
func (s *JournalServer) ListJournalEntries(ctx context.Context, req *journal.ListJournalEntriesRequest) (*journal.ListJournalEntriesResponse, error) {
	tenantID, err := resolveTenantID(ctx, req.TenantId)
	if err != nil {
		return &journal.ListJournalEntriesResponse{}, nil
	}

	filter := repository.JournalEntryFilter{
		From:      req.StartDate.AsTime(),
		To:        req.EndDate.AsTime(),
		AccountID: "", // Could add account filter if needed
	}

	entries, err := s.entryService.List(ctx, tenantID, filter)
	if err != nil {
		s.logger.Error("failed to list journal entries", zap.Error(err))
		return &journal.ListJournalEntriesResponse{
			Entries:    nil,
			TotalCount: 0,
		}, err
	}

	protos := make([]*journal.JournalEntryProto, len(entries))
	for i, entry := range entries {
		protos[i] = entryToProto(entry)
	}

	return &journal.ListJournalEntriesResponse{
		Entries:    protos,
		TotalCount: int32(len(entries)),
	}, nil
}

// PostJournalEntry posts a draft journal entry
func (s *JournalServer) PostJournalEntry(ctx context.Context, req *journal.PostJournalEntryRequest) (*journal.PostJournalEntryResponse, error) {
	tenantID, err := resolveTenantID(ctx, req.TenantId)
	if err != nil {
		return &journal.PostJournalEntryResponse{
			ErrorMessage: err.Error(),
		}, nil
	}

	entry, err := s.entryService.Post(ctx, tenantID, req.EntryId)
	if err != nil {
		s.logger.Error("failed to post journal entry", zap.Error(err))
		return &journal.PostJournalEntryResponse{
			Entry:        nil,
			ErrorMessage: err.Error(),
		}, nil
	}

	return &journal.PostJournalEntryResponse{
		Entry: entryToProto(entry),
	}, nil
}

// PostTransactionEffect derives and posts a transaction's accounting impact.
func (s *JournalServer) PostTransactionEffect(ctx context.Context, req *journal.PostTransactionEffectRequest) (*journal.PostTransactionEffectResponse, error) {
	tenantID, err := resolveTenantID(ctx, req.TenantId)
	if err != nil {
		return &journal.PostTransactionEffectResponse{
			ErrorMessage: err.Error(),
		}, nil
	}

	if err := s.ensureTenantReady(ctx, tenantID); err != nil {
		return &journal.PostTransactionEffectResponse{
			ErrorMessage: err.Error(),
		}, nil
	}

	var occurredAt time.Time
	if req.OccurredAt != nil {
		occurredAt = req.OccurredAt.AsTime()
	}

	legs := make([]service.TransactionEffectLegInput, len(req.Legs))
	for i, leg := range req.Legs {
		amount, err := decimal.NewFromString(leg.Amount)
		if err != nil {
			return &journal.PostTransactionEffectResponse{
				ErrorMessage: "invalid amount format",
			}, nil
		}

		legs[i] = service.TransactionEffectLegInput{
			FromPartyType: leg.FromPartyType,
			ToPartyType:   leg.ToPartyType,
			Direction:     leg.Direction,
			Amount:        amount,
		}
	}
	postingContext, err := postingSelectionFromContext(ctx)
	if err != nil {
		return &journal.PostTransactionEffectResponse{
			ErrorMessage: err.Error(),
		}, nil
	}

	entry, skipped, err := s.entryService.PostTransactionEffect(ctx, tenantID, service.PostTransactionEffectInput{
		TransactionID:        req.TransactionId,
		TransactionType:      req.TransactionType,
		Date:                 occurredAt,
		Description:          req.Description,
		Currency:             req.Currency,
		SourceAccountID:      postingContext.SourceAccountID,
		DestinationAccountID: postingContext.DestinationAccountID,
		DestinationAmount:    postingContext.DestinationAmount,
		DestinationCurrency:  postingContext.DestinationCurrency,
		Legs:                 legs,
	})
	if err != nil {
		s.logger.Error("failed to post transaction effect", zap.Error(err))
		return &journal.PostTransactionEffectResponse{
			ErrorMessage: err.Error(),
		}, nil
	}

	resp := &journal.PostTransactionEffectResponse{
		Skipped: skipped,
	}
	if entry != nil {
		resp.Entry = entryToProto(entry)
	}

	return resp, nil
}

// GetTrialBalance returns the trial balance for a tenant
func (s *JournalServer) GetTrialBalance(ctx context.Context, req *journal.GetTrialBalanceRequest) (*journal.GetTrialBalanceResponse, error) {
	tenantID, err := resolveTenantID(ctx, req.TenantId)
	if err != nil {
		return &journal.GetTrialBalanceResponse{
			ErrorMessage: err.Error(),
		}, nil
	}

	var date time.Time
	if !req.AsOfDate.AsTime().IsZero() {
		date = req.AsOfDate.AsTime()
	}

	items, err := s.entryService.GetTrialBalance(ctx, tenantID, date)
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

func (s *JournalServer) ensureTenantReady(ctx context.Context, tenantID string) error {
	if s.tenantRepo == nil || tenantID == "" {
		return nil
	}

	existing, err := s.tenantRepo.GetByID(ctx, tenantID)
	if err != nil {
		return fmt.Errorf("failed to load tenant %s: %w", tenantID, err)
	}
	if existing != nil {
		return nil
	}

	return s.tenantRepo.Create(ctx, &models.Tenant{
		ID:   tenantID,
		Name: fmt.Sprintf("Tenant %s", tenantID),
	})
}

func resolveTenantID(ctx context.Context, requested string) (string, error) {
	authTenantID, err := security.GetTenantID(ctx)
	if err != nil || authTenantID == "" {
		return "", errors.New("authenticated tenant is required")
	}

	if requested != "" && requested != authTenantID {
		return "", errors.New("tenant id does not match authenticated tenant")
	}

	return authTenantID, nil
}

type postingSelection struct {
	SourceAccountID      string
	DestinationAccountID string
	DestinationAmount    *decimal.Decimal
	DestinationCurrency  string
}

func postingSelectionFromContext(ctx context.Context) (postingSelection, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return postingSelection{}, nil
	}

	selection := postingSelection{
		SourceAccountID:      firstMetadataValue(md.Get("x-source-account-id"), md.Get("x-from-account-id")),
		DestinationAccountID: firstMetadataValue(md.Get("x-destination-account-id"), md.Get("x-to-account-id")),
	}

	if rawAmount := firstMetadataValue(md.Get("x-destination-amount")); rawAmount != "" {
		parsed, err := decimal.NewFromString(rawAmount)
		if err != nil {
			return postingSelection{}, fmt.Errorf("invalid destination amount metadata: %w", err)
		}
		selection.DestinationAmount = &parsed
	}
	selection.DestinationCurrency = firstMetadataValue(md.Get("x-destination-currency"))
	if selection.DestinationCurrency != "" {
		selection.DestinationCurrency = strings.ToUpper(strings.TrimSpace(selection.DestinationCurrency))
	}

	return selection, nil
}

func firstMetadataValue(groups ...[]string) string {
	for _, values := range groups {
		for _, value := range values {
			trimmed := strings.TrimSpace(value)
			if trimmed != "" {
				return trimmed
			}
		}
	}
	return ""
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
