package client

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"os"
	"strings"
	"time"

	journalpb "github.com/mbookeeping/journal_service/api/proto/journal"
	"github.com/mbookeeping/transaction_service/internal/models"
	"github.com/mbookeeping/transaction_service/internal/service"
	"github.com/shopspring/decimal"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	defaultJournalGRPCPort = "50052"

	journalAccountCash   = "1000"
	journalAccountIncome = "4000"

	accountTypeAsset    = "ASSET"
	accountTypeIncome   = "INCOME"
	accountStatusActive = "ACTIVE"
)

type journalAccount struct {
	ID       string
	Code     string
	Type     string
	Currency string
	Status   string
}

type journalServiceAPI interface {
	PostTransactionEffect(ctx context.Context, in *journalpb.PostTransactionEffectRequest, opts ...grpc.CallOption) (*journalpb.PostTransactionEffectResponse, error)
}

// JournalClient implements service.JournalClient against journal_service gRPC.
type JournalClient struct {
	client journalServiceAPI
	conn   *grpc.ClientConn
}

func NewJournalClient(endpoint string) (service.JournalClient, error) {
	target, err := normalizeJournalTarget(endpoint)
	if err != nil {
		return nil, err
	}

	conn, err := grpc.NewClient(target, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to journal service: %w", err)
	}

	return &JournalClient{
		client: journalpb.NewJournalServiceClient(conn),
		conn:   conn,
	}, nil
}

// Close closes the underlying gRPC connection.
func (c *JournalClient) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

func (c *JournalClient) PostTransactionEffect(ctx context.Context, tenantID string, effect *models.TransactionEffectInput) (*models.TransactionEffectResult, error) {
	if effect == nil {
		return nil, fmt.Errorf("transaction effect is required")
	}

	legs := make([]*journalpb.TransactionEffectLegProto, len(effect.Legs))
	for i, leg := range effect.Legs {
		legs[i] = &journalpb.TransactionEffectLegProto{
			FromPartyType: leg.FromPartyType,
			ToPartyType:   leg.ToPartyType,
			Direction:     leg.Direction,
			Amount:        leg.Amount.String(),
		}
	}

	occurredAt := effect.OccurredAt.UTC()
	if occurredAt.IsZero() {
		occurredAt = time.Now().UTC()
	}

	requestCtx := withJournalAuthorization(ctx)
	requestCtx = withJournalAccountSelection(requestCtx, effect.SourceAccountID, effect.DestinationAccountID)
	requestCtx = withJournalTransferAmounts(requestCtx, effect.DestinationAmount, effect.DestinationCurrency)

	resp, err := c.client.PostTransactionEffect(requestCtx, &journalpb.PostTransactionEffectRequest{
		TenantId:        strings.TrimSpace(tenantID),
		TransactionId:   strings.TrimSpace(effect.TransactionID),
		TransactionType: strings.TrimSpace(effect.TransactionType),
		OccurredAt:      timestamppb.New(occurredAt),
		Description:     strings.TrimSpace(effect.Description),
		Currency:        normalizeCurrency(effect.Currency),
		Legs:            legs,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to post transaction effect: %w", err)
	}
	if resp == nil {
		return nil, fmt.Errorf("journal service returned an empty response")
	}
	if resp.ErrorMessage != "" {
		return nil, fmt.Errorf("journal service error: %s", resp.ErrorMessage)
	}

	result := &models.TransactionEffectResult{
		Skipped: resp.Skipped,
	}
	if resp.Entry != nil {
		result.EntryID = resp.Entry.Id
	}

	return result, nil
}

func normalizeJournalTarget(endpoint string) (string, error) {
	value := strings.TrimSpace(endpoint)
	if value == "" {
		return "", fmt.Errorf("journal endpoint is required")
	}

	if looksLikeLegacyJournalEndpoint(value) {
		if grpcAddr := strings.TrimSpace(os.Getenv("JOURNAL_GRPC_ADDR")); grpcAddr != "" {
			return grpcAddr, nil
		}

		parsed, err := parseLegacyJournalEndpoint(value)
		if err != nil {
			return "", err
		}
		return net.JoinHostPort(parsed, defaultJournalGRPCPort), nil
	}

	return value, nil
}

func looksLikeLegacyJournalEndpoint(value string) bool {
	trimmed := strings.TrimSpace(strings.ToLower(value))
	return strings.HasPrefix(trimmed, "http://") ||
		strings.HasPrefix(trimmed, "https://") ||
		strings.HasSuffix(trimmed, "/graphql")
}

func parseLegacyJournalEndpoint(value string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", fmt.Errorf("journal endpoint is required")
	}

	if !strings.Contains(trimmed, "://") {
		trimmed = "http://" + trimmed
	}

	parsed, err := url.Parse(trimmed)
	if err != nil {
		return "", fmt.Errorf("invalid journal endpoint %q: %w", value, err)
	}
	if parsed.Hostname() == "" {
		return "", fmt.Errorf("invalid journal endpoint %q: missing host", value)
	}

	return parsed.Hostname(), nil
}

func normalizeCurrency(value string) string {
	normalized := strings.ToUpper(strings.TrimSpace(value))
	if normalized == "" {
		return "USD"
	}
	return normalized
}

func selectAccountsByCode(accounts []journalAccount, currency string) map[string]journalAccount {
	selected := make(map[string]journalAccount, len(accounts))
	for _, account := range accounts {
		existing, ok := selected[account.Code]
		if !ok || preferJournalAccount(existing, account, currency) {
			selected[account.Code] = account
		}
	}
	return selected
}

func preferJournalAccount(current, candidate journalAccount, currency string) bool {
	currentCurrencyMatches := normalizeCurrency(current.Currency) == normalizeCurrency(currency)
	candidateCurrencyMatches := normalizeCurrency(candidate.Currency) == normalizeCurrency(currency)
	if currentCurrencyMatches != candidateCurrencyMatches {
		return candidateCurrencyMatches
	}

	currentActive := current.Status == accountStatusActive
	candidateActive := candidate.Status == accountStatusActive
	if currentActive != candidateActive {
		return candidateActive
	}

	if current.ID == "" {
		return true
	}
	if candidate.ID == "" {
		return false
	}
	return candidate.ID > current.ID
}

func withJournalAuthorization(ctx context.Context) context.Context {
	token, ok := ctx.Value("auth_token").(string)
	if !ok {
		return ctx
	}

	token = strings.TrimSpace(token)
	if token == "" {
		return ctx
	}

	return metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+token)
}

func withJournalAccountSelection(ctx context.Context, sourceAccountID, destinationAccountID string) context.Context {
	pairs := make([]string, 0, 4)

	if source := strings.TrimSpace(sourceAccountID); source != "" {
		pairs = append(pairs, "x-source-account-id", source)
		pairs = append(pairs, "x-from-account-id", source)
	}
	if destination := strings.TrimSpace(destinationAccountID); destination != "" {
		pairs = append(pairs, "x-destination-account-id", destination)
		pairs = append(pairs, "x-to-account-id", destination)
	}

	if len(pairs) == 0 {
		return ctx
	}

	return metadata.AppendToOutgoingContext(ctx, pairs...)
}

func withJournalTransferAmounts(ctx context.Context, destinationAmount *decimal.Decimal, destinationCurrency string) context.Context {
	pairs := make([]string, 0, 4)

	if destinationAmount != nil {
		pairs = append(pairs, "x-destination-amount", destinationAmount.String())
	}
	if currency := strings.TrimSpace(destinationCurrency); currency != "" {
		pairs = append(pairs, "x-destination-currency", normalizeCurrency(currency))
	}

	if len(pairs) == 0 {
		return ctx
	}

	return metadata.AppendToOutgoingContext(ctx, pairs...)
}

var _ service.JournalClient = (*JournalClient)(nil)
