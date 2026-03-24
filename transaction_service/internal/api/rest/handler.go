package rest

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/mbookeeping/transaction_service/internal/models"
	"github.com/mbookeeping/transaction_service/internal/service"
	"github.com/shopspring/decimal"
)

// Handler handles REST API requests.
type Handler struct {
	svc *service.TransactionService
}

// NewHandler creates a new REST handler.
func NewHandler(svc *service.TransactionService) *Handler {
	return &Handler{svc: svc}
}

// RegisterRoutes registers all REST routes.
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Get("/api/v1/transactions", h.ListTransactions)
	r.Get("/api/v1/transactions/", h.ListTransactions)
	r.Get("/api/v1/transactions/balance", h.GetBalance)
	r.Get("/api/v1/transactions/monthly-stats", h.GetMonthlyStats)
	r.Get("/api/v1/transactions/{id}", h.GetTransaction)
	r.Post("/api/v1/transactions", h.CreateTransaction)
	r.Post("/api/v1/transactions/", h.CreateTransaction)
	r.Put("/api/v1/transactions/{id}/complete", h.CompleteTransaction)
	r.Delete("/api/v1/transactions/{id}", h.DeleteTransaction)
}

// CreateTransactionRequest represents a request to create a transaction.
type CreateTransactionRequest struct {
	Type                 string             `json:"type"`
	Description          string             `json:"description"`
	Currency             string             `json:"currency"`
	Legs                 []CreateLegRequest `json:"legs"`
	Amount               *float64           `json:"amount,omitempty"`
	SourceAmount         *float64           `json:"source_amount,omitempty"`
	SourceCurrency       *string            `json:"source_currency,omitempty"`
	DestinationAmount    *float64           `json:"destination_amount,omitempty"`
	DestinationCurrency  *string            `json:"destination_currency,omitempty"`
	CategoryID           *string            `json:"category_id,omitempty"`
	OccurredAt           *string            `json:"occurred_at,omitempty"`
	Date                 *string            `json:"date,omitempty"`
	Metadata             *string            `json:"metadata,omitempty"`
	SourceAccountID      *string            `json:"source_account_id,omitempty"`
	DestinationAccountID *string            `json:"destination_account_id,omitempty"`
	FromAccountID        *string            `json:"from_account_id,omitempty"`
	ToAccountID          *string            `json:"to_account_id,omitempty"`
}

// CreateLegRequest represents a leg in the create request.
type CreateLegRequest struct {
	FromPartyType   string  `json:"from_party_type"`
	FromPartyUserID *string `json:"from_party_user_id,omitempty"`
	FromPartyName   string  `json:"from_party_name,omitempty"`
	ToPartyType     string  `json:"to_party_type"`
	ToPartyUserID   *string `json:"to_party_user_id,omitempty"`
	ToPartyName     string  `json:"to_party_name,omitempty"`
	Amount          string  `json:"amount"`
	Direction       string  `json:"direction"`
}

// TransactionResponse represents a transaction response.
type TransactionResponse struct {
	ID                   string        `json:"id"`
	TenantID             string        `json:"tenant_id"`
	UserID               string        `json:"user_id"`
	Type                 string        `json:"type"`
	Description          string        `json:"description"`
	Status               string        `json:"status"`
	Amount               float64       `json:"amount"`
	Currency             string        `json:"currency"`
	SourceAmount         *float64      `json:"source_amount,omitempty"`
	SourceCurrency       *string       `json:"source_currency,omitempty"`
	DestinationAmount    *float64      `json:"destination_amount,omitempty"`
	DestinationCurrency  *string       `json:"destination_currency,omitempty"`
	CategoryID           *string       `json:"category_id,omitempty"`
	JournalEntryID       *string       `json:"journal_entry_id,omitempty"`
	OccurredAt           time.Time     `json:"occurred_at"`
	CompletedAt          *time.Time    `json:"completed_at,omitempty"`
	Metadata             *string       `json:"metadata,omitempty"`
	SourceAccountID      *string       `json:"source_account_id,omitempty"`
	DestinationAccountID *string       `json:"destination_account_id,omitempty"`
	FromAccountID        *string       `json:"from_account_id,omitempty"`
	ToAccountID          *string       `json:"to_account_id,omitempty"`
	CreatedAt            time.Time     `json:"created_at"`
	UpdatedAt            time.Time     `json:"updated_at"`
	Legs                 []LegResponse `json:"legs,omitempty"`
}

// LegResponse represents a leg in the response.
type LegResponse struct {
	ID            string        `json:"id"`
	TransactionID string        `json:"transaction_id"`
	FromParty     PartyResponse `json:"from_party"`
	ToParty       PartyResponse `json:"to_party"`
	Amount        string        `json:"amount"`
	Currency      string        `json:"currency"`
	Direction     string        `json:"direction"`
	Status        string        `json:"status"`
	CreatedAt     time.Time     `json:"created_at"`
}

// PartyResponse represents a party in the response.
type PartyResponse struct {
	Type   string  `json:"type"`
	UserID *string `json:"user_id,omitempty"`
	Name   string  `json:"name,omitempty"`
}

// BalanceResponse represents a balance response with detailed breakdown.
type BalanceResponse struct {
	Total   string `json:"total"`
	Income  string `json:"income"`
	Expense string `json:"expense"`
	Pending string `json:"pending"`
}

// MonthlyStatsItem represents stats for a single month.
type MonthlyStatsItem struct {
	Month   string `json:"month"`
	Income  string `json:"income"`
	Expense string `json:"expense"`
	Net     string `json:"net"`
}

// MonthlyStatsResponse represents the monthly stats response.
type MonthlyStatsResponse struct {
	Stats []MonthlyStatsItem `json:"stats"`
}

// ListTransactions retrieves transactions for the authenticated tenant.
func (h *Handler) ListTransactions(w http.ResponseWriter, r *http.Request) {
	tenantID, err := tenantIDFromRequest(r)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusUnauthorized)
		return
	}

	transactions, err := h.svc.List(r.Context(), tenantID, nil, nil)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusInternalServerError)
		return
	}

	items := make([]*TransactionResponse, 0, len(transactions))
	for _, tx := range transactions {
		items = append(items, transactionToResponse(tx))
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"transactions": items,
		"total":        len(items),
	})
}

// CreateTransaction handles creating a new transaction.
func (h *Handler) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	tenantID, userID, err := authenticatedIDsFromRequest(r)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusUnauthorized)
		return
	}

	var req CreateTransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"invalid request: %s"}`, err.Error()), http.StatusBadRequest)
		return
	}

	input, err := buildCreateInput(req, userID)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusBadRequest)
		return
	}

	tx, err := h.svc.Create(r.Context(), tenantID, userID, input)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(transactionToResponse(tx))
}

// GetTransaction retrieves a transaction by ID.
func (h *Handler) GetTransaction(w http.ResponseWriter, r *http.Request) {
	tenantID, err := tenantIDFromRequest(r)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusUnauthorized)
		return
	}

	txIDStr := chi.URLParam(r, "id")
	txID, err := uuid.Parse(txIDStr)
	if err != nil {
		http.Error(w, `{"error":"invalid transaction id"}`, http.StatusBadRequest)
		return
	}

	tx, err := h.svc.GetByID(r.Context(), tenantID, txID)
	if err != nil {
		if err == service.ErrTransactionNotFound {
			http.Error(w, `{"error":"transaction not found"}`, http.StatusNotFound)
			return
		}
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(transactionToResponse(tx))
}

// GetBalance returns the balance breakdown for a user.
func (h *Handler) GetBalance(w http.ResponseWriter, r *http.Request) {
	tenantID, userID, err := authenticatedIDsFromRequest(r)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusUnauthorized)
		return
	}

	transactions, err := h.svc.List(r.Context(), tenantID, nil, nil)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusInternalServerError)
		return
	}

	var income, expense, pending decimal.Decimal

	for _, tx := range transactions {
		if !countsTowardOperatingSummary(tx.Type) {
			continue
		}

		for _, leg := range tx.Legs {
			isFromUser := leg.FromParty.UserID != nil && *leg.FromParty.UserID == userID
			isToUser := leg.ToParty.UserID != nil && *leg.ToParty.UserID == userID

			if !isFromUser && !isToUser {
				continue
			}

			switch leg.Direction {
			case models.DirectionIncome:
				if isToUser {
					if tx.Status == models.TransactionStatusPending {
						pending = pending.Add(leg.Amount)
					} else if tx.Status == models.TransactionStatusCompleted {
						income = income.Add(leg.Amount)
					}
				}
			case models.DirectionExpense:
				if isFromUser {
					if tx.Status == models.TransactionStatusPending {
						pending = pending.Sub(leg.Amount)
					} else if tx.Status == models.TransactionStatusCompleted {
						expense = expense.Add(leg.Amount)
					}
				}
			}
		}
	}

	total := income.Sub(expense)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(BalanceResponse{
		Total:   total.String(),
		Income:  income.String(),
		Expense: expense.String(),
		Pending: pending.String(),
	})
}

// GetMonthlyStats returns monthly aggregated income and expense stats.
func (h *Handler) GetMonthlyStats(w http.ResponseWriter, r *http.Request) {
	tenantID, userID, err := authenticatedIDsFromRequest(r)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusUnauthorized)
		return
	}

	transactions, err := h.svc.List(r.Context(), tenantID, nil, nil)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusInternalServerError)
		return
	}

	monthlyData := make(map[string]*MonthlyStatsItem)

	for _, tx := range transactions {
		if !countsTowardOperatingSummary(tx.Type) {
			continue
		}
		if tx.Status != models.TransactionStatusCompleted {
			continue
		}

		monthKey := transactionOccurredAt(tx).Format("2006-01")
		stats, ok := monthlyData[monthKey]
		if !ok {
			stats = &MonthlyStatsItem{Month: monthKey, Income: "0", Expense: "0", Net: "0"}
			monthlyData[monthKey] = stats
		}

		income, _ := decimal.NewFromString(stats.Income)
		expense, _ := decimal.NewFromString(stats.Expense)

		for _, leg := range tx.Legs {
			isFromUser := leg.FromParty.UserID != nil && *leg.FromParty.UserID == userID
			isToUser := leg.ToParty.UserID != nil && *leg.ToParty.UserID == userID

			switch leg.Direction {
			case models.DirectionIncome:
				if isToUser {
					income = income.Add(leg.Amount)
				}
			case models.DirectionExpense:
				if isFromUser {
					expense = expense.Add(leg.Amount)
				}
			}
		}

		stats.Income = income.String()
		stats.Expense = expense.String()
		stats.Net = income.Sub(expense).String()
	}

	items := make([]MonthlyStatsItem, 0, len(monthlyData))
	for _, item := range monthlyData {
		items = append(items, *item)
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].Month < items[j].Month
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(MonthlyStatsResponse{Stats: items})
}

func countsTowardOperatingSummary(txType models.TransactionType) bool {
	return txType != models.TransactionTypeTransfer
}

// CompleteTransaction marks a transaction as completed.
func (h *Handler) CompleteTransaction(w http.ResponseWriter, r *http.Request) {
	tenantID, err := tenantIDFromRequest(r)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusUnauthorized)
		return
	}

	txIDStr := chi.URLParam(r, "id")
	txID, err := uuid.Parse(txIDStr)
	if err != nil {
		http.Error(w, `{"error":"invalid transaction id"}`, http.StatusBadRequest)
		return
	}

	tx, err := h.svc.Complete(r.Context(), tenantID, txID)
	if err != nil {
		if errors.Is(err, service.ErrTransactionNotFound) {
			http.Error(w, `{"error":"transaction not found"}`, http.StatusNotFound)
			return
		}
		if errors.Is(err, service.ErrInvalidTransaction) {
			http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusConflict)
			return
		}
		if errors.Is(err, service.ErrJournalUnavailable) {
			http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusServiceUnavailable)
			return
		}
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(transactionToResponse(tx))
}

// DeleteTransaction cancels a transaction (with tenant ownership verification).
func (h *Handler) DeleteTransaction(w http.ResponseWriter, r *http.Request) {
	tenantID, err := tenantIDFromRequest(r)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusUnauthorized)
		return
	}

	txIDStr := chi.URLParam(r, "id")
	txID, err := uuid.Parse(txIDStr)
	if err != nil {
		http.Error(w, `{"error":"invalid transaction id"}`, http.StatusBadRequest)
		return
	}

	tx, err := h.svc.GetByID(r.Context(), tenantID, txID)
	if err != nil {
		if err == service.ErrTransactionNotFound {
			http.Error(w, `{"error":"transaction not found"}`, http.StatusNotFound)
			return
		}
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusInternalServerError)
		return
	}
	if tx.TenantID != tenantID {
		http.Error(w, `{"error":"transaction not found"}`, http.StatusNotFound)
		return
	}

	tx, err = h.svc.Cancel(r.Context(), tenantID, txID)
	if err != nil {
		if errors.Is(err, service.ErrInvalidTransaction) {
			http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusConflict)
			return
		}
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(transactionToResponse(tx))
}

func transactionToResponse(tx *models.Transaction) *TransactionResponse {
	legs := make([]LegResponse, len(tx.Legs))
	amount := 0.0
	currency := ""
	for i, leg := range tx.Legs {
		legs[i] = legToResponse(leg)
		if i == 0 {
			amount, _ = leg.Amount.Float64()
			currency = leg.Currency
		}
	}

	return &TransactionResponse{
		ID:                   tx.ID.String(),
		TenantID:             tx.TenantID.String(),
		UserID:               tx.UserID.String(),
		Type:                 string(tx.Type),
		Description:          tx.Description,
		Status:               string(tx.Status),
		Amount:               amount,
		Currency:             currency,
		SourceAmount:         transactionSourceAmount(tx, amount),
		SourceCurrency:       transactionSourceCurrency(tx, currency),
		DestinationAmount:    transactionDestinationAmount(tx, amount),
		DestinationCurrency:  transactionDestinationCurrency(tx, currency),
		CategoryID:           transactionCategoryID(tx),
		JournalEntryID:       transactionJournalEntryID(tx),
		OccurredAt:           transactionOccurredAt(tx),
		CompletedAt:          tx.CompletedAt,
		Metadata:             tx.Metadata,
		SourceAccountID:      transactionSourceAccountID(tx),
		DestinationAccountID: transactionDestinationAccountID(tx),
		FromAccountID:        transactionSourceAccountID(tx),
		ToAccountID:          transactionDestinationAccountID(tx),
		CreatedAt:            tx.CreatedAt,
		UpdatedAt:            tx.UpdatedAt,
		Legs:                 legs,
	}
}

func legToResponse(leg *models.Leg) LegResponse {
	var fromUserID, toUserID *string
	if leg.FromParty.UserID != nil {
		s := leg.FromParty.UserID.String()
		fromUserID = &s
	}
	if leg.ToParty.UserID != nil {
		s := leg.ToParty.UserID.String()
		toUserID = &s
	}

	return LegResponse{
		ID:            leg.ID.String(),
		TransactionID: leg.TransactionID.String(),
		FromParty: PartyResponse{
			Type:   string(leg.FromParty.Type),
			UserID: fromUserID,
			Name:   leg.FromParty.Name,
		},
		ToParty: PartyResponse{
			Type:   string(leg.ToParty.Type),
			UserID: toUserID,
			Name:   leg.ToParty.Name,
		},
		Amount:    leg.Amount.String(),
		Currency:  leg.Currency,
		Direction: string(leg.Direction),
		Status:    string(leg.Status),
		CreatedAt: leg.CreatedAt,
	}
}

func authenticatedIDsFromRequest(r *http.Request) (uuid.UUID, uuid.UUID, error) {
	tenantID, err := tenantIDFromRequest(r)
	if err != nil {
		return uuid.Nil, uuid.Nil, err
	}

	val := r.Context().Value("user_id")
	if val == nil {
		return uuid.Nil, uuid.Nil, errors.New("missing user id")
	}

	userID, ok := val.(uuid.UUID)
	if !ok || userID == uuid.Nil {
		return uuid.Nil, uuid.Nil, errors.New("invalid user id")
	}

	return tenantID, userID, nil
}

func tenantIDFromRequest(r *http.Request) (uuid.UUID, error) {
	val := r.Context().Value("tenant_id")
	if val == nil {
		return uuid.Nil, errors.New("missing tenant id")
	}

	tenantID, ok := val.(uuid.UUID)
	if !ok || tenantID == uuid.Nil {
		return uuid.Nil, errors.New("invalid tenant id")
	}

	return tenantID, nil
}

func buildCreateInput(req CreateTransactionRequest, userID uuid.UUID) (service.CreateTransactionInput, error) {
	currency := strings.ToUpper(strings.TrimSpace(req.Currency))
	if currency == "" {
		currency = "HKD"
	}
	txType := models.TransactionType(strings.ToUpper(strings.TrimSpace(req.Type)))
	occurredAt, err := parseTransactionOccurredAt(req.OccurredAt, req.Date, req.Metadata)
	if err != nil {
		return service.CreateTransactionInput{}, err
	}
	sourceAccountID := resolveAccountID(firstNonNilString(req.SourceAccountID, req.FromAccountID), req.Metadata, "source_account_id", "from_account_id")
	destinationAccountID := resolveAccountID(firstNonNilString(req.DestinationAccountID, req.ToAccountID), req.Metadata, "destination_account_id", "to_account_id")
	categoryID, err := resolveCategoryID(req.CategoryID, req.Metadata)
	if err != nil {
		return service.CreateTransactionInput{}, err
	}
	sourceAmount, err := resolveOptionalAmount(req.SourceAmount, req.Metadata, "source_amount")
	if err != nil {
		return service.CreateTransactionInput{}, err
	}
	sourceCurrency := resolveOptionalCurrency(firstNonNilString(req.SourceCurrency), req.Metadata, "source_currency")
	destinationAmount, err := resolveOptionalAmount(req.DestinationAmount, req.Metadata, "destination_amount")
	if err != nil {
		return service.CreateTransactionInput{}, err
	}
	destinationCurrency := resolveOptionalCurrency(firstNonNilString(req.DestinationCurrency), req.Metadata, "destination_currency")

	if (sourceAmount != nil) != (sourceCurrency != nil) {
		return service.CreateTransactionInput{}, errors.New("source_amount and source_currency must be provided together")
	}
	if (destinationAmount != nil) != (destinationCurrency != nil) {
		return service.CreateTransactionInput{}, errors.New("destination_amount and destination_currency must be provided together")
	}

	metadata, err := buildLegacyMetadata(
		req.Metadata,
		categoryID,
		occurredAt,
		sourceAccountID,
		destinationAccountID,
		sourceAmount,
		sourceCurrency,
		destinationAmount,
		destinationCurrency,
	)
	if err != nil {
		return service.CreateTransactionInput{}, err
	}

	if len(req.Legs) == 0 && req.Amount != nil {
		amount := decimal.NewFromFloat(*req.Amount)

		switch txType {
		case models.TransactionTypeExpense:
			return service.CreateTransactionInput{
				Type:                 txType,
				Description:          req.Description,
				Currency:             currency,
				CategoryID:           categoryID,
				Metadata:             metadata,
				OccurredAt:           occurredAt,
				SourceAccountID:      sourceAccountID,
				DestinationAccountID: destinationAccountID,
				Legs: []service.CreateLegInput{
					{
						FromPartyType:   models.PartyTypeUser,
						FromPartyUserID: &userID,
						ToPartyType:     models.PartyTypeExternal,
						ToPartyName:     "Merchant",
						Amount:          amount,
						Direction:       models.DirectionExpense,
					},
				},
			}, nil
		case models.TransactionTypeIncome:
			return service.CreateTransactionInput{
				Type:                 txType,
				Description:          req.Description,
				Currency:             currency,
				CategoryID:           categoryID,
				Metadata:             metadata,
				OccurredAt:           occurredAt,
				SourceAccountID:      sourceAccountID,
				DestinationAccountID: destinationAccountID,
				Legs: []service.CreateLegInput{
					{
						FromPartyType: models.PartyTypeExternal,
						FromPartyName: "Income Source",
						ToPartyType:   models.PartyTypeUser,
						ToPartyUserID: &userID,
						Amount:        amount,
						Direction:     models.DirectionIncome,
					},
				},
			}, nil
		case models.TransactionTypeTransfer:
			if destinationAmount != nil && destinationCurrency != nil && currency == *destinationCurrency && !amount.Equal(*destinationAmount) {
				return service.CreateTransactionInput{}, errors.New("same-currency transfers must use identical source and destination amounts")
			}

			return service.CreateTransactionInput{
				Type:                 txType,
				Description:          req.Description,
				Currency:             currency,
				CategoryID:           categoryID,
				Metadata:             metadata,
				OccurredAt:           occurredAt,
				SourceAccountID:      sourceAccountID,
				DestinationAccountID: destinationAccountID,
				Legs: []service.CreateLegInput{
					{
						FromPartyType:   models.PartyTypeUser,
						FromPartyUserID: &userID,
						ToPartyType:     models.PartyTypeUser,
						ToPartyUserID:   &userID,
						Amount:          amount,
						Direction:       models.DirectionExpense,
					},
				},
			}, nil
		default:
			return service.CreateTransactionInput{}, errors.New("simple transaction creation currently supports EXPENSE, INCOME, and TRANSFER only")
		}
	}

	legs := make([]service.CreateLegInput, len(req.Legs))
	for i, leg := range req.Legs {
		amount, err := decimal.NewFromString(leg.Amount)
		if err != nil {
			return service.CreateTransactionInput{}, fmt.Errorf("invalid amount: %w", err)
		}

		var fromUserID, toUserID *uuid.UUID
		if leg.FromPartyUserID != nil && *leg.FromPartyUserID != "" {
			uid, err := uuid.Parse(*leg.FromPartyUserID)
			if err != nil {
				return service.CreateTransactionInput{}, errors.New("invalid from_party_user_id")
			}
			fromUserID = &uid
		}
		if leg.ToPartyUserID != nil && *leg.ToPartyUserID != "" {
			uid, err := uuid.Parse(*leg.ToPartyUserID)
			if err != nil {
				return service.CreateTransactionInput{}, errors.New("invalid to_party_user_id")
			}
			toUserID = &uid
		}

		legs[i] = service.CreateLegInput{
			FromPartyType:   models.PartyType(strings.ToUpper(strings.TrimSpace(leg.FromPartyType))),
			FromPartyUserID: fromUserID,
			FromPartyName:   leg.FromPartyName,
			ToPartyType:     models.PartyType(strings.ToUpper(strings.TrimSpace(leg.ToPartyType))),
			ToPartyUserID:   toUserID,
			ToPartyName:     leg.ToPartyName,
			Amount:          amount,
			Direction:       models.Direction(strings.ToUpper(strings.TrimSpace(leg.Direction))),
		}
	}

	return service.CreateTransactionInput{
		Type:                 txType,
		Description:          req.Description,
		Currency:             currency,
		Legs:                 legs,
		CategoryID:           categoryID,
		Metadata:             metadata,
		OccurredAt:           occurredAt,
		SourceAccountID:      sourceAccountID,
		DestinationAccountID: destinationAccountID,
	}, nil
}

func parseTransactionOccurredAt(primary, legacyDate, metadata *string) (*time.Time, error) {
	if parsed, err := parseTimestamp(primary); err != nil {
		return nil, err
	} else if parsed != nil {
		return parsed, nil
	}

	if parsed, err := parseTimestamp(legacyDate); err != nil {
		return nil, err
	} else if parsed != nil {
		return parsed, nil
	}

	payload := parseMetadataPayload(metadata)
	if payload == nil {
		return nil, nil
	}
	if raw, ok := payload["date"]; ok && raw != "" {
		return parseTimestamp(&raw)
	}

	return nil, nil
}

func parseTimestamp(raw *string) (*time.Time, error) {
	if raw == nil {
		return nil, nil
	}

	value := strings.TrimSpace(*raw)
	if value == "" {
		return nil, nil
	}

	layouts := []string{time.RFC3339, "2006-01-02"}
	for _, layout := range layouts {
		parsed, err := time.Parse(layout, value)
		if err == nil {
			timestamp := parsed.UTC()
			return &timestamp, nil
		}
	}

	return nil, errors.New("invalid date format, expected RFC3339 or YYYY-MM-DD")
}

func resolveCategoryID(explicit, metadata *string) (*uuid.UUID, error) {
	if explicit != nil && strings.TrimSpace(*explicit) != "" {
		parsed, err := uuid.Parse(strings.TrimSpace(*explicit))
		if err != nil {
			return nil, errors.New("invalid category_id")
		}
		return &parsed, nil
	}

	payload := parseMetadataPayload(metadata)
	if payload == nil {
		return nil, nil
	}
	raw := strings.TrimSpace(payload["category_id"])
	if raw == "" {
		return nil, nil
	}
	parsed, err := uuid.Parse(raw)
	if err != nil {
		return nil, errors.New("invalid category_id in metadata")
	}
	return &parsed, nil
}

func buildLegacyMetadata(
	base *string,
	categoryID *uuid.UUID,
	occurredAt *time.Time,
	sourceAccountID, destinationAccountID *string,
	sourceAmount *decimal.Decimal,
	sourceCurrency *string,
	destinationAmount *decimal.Decimal,
	destinationCurrency *string,
) (*string, error) {
	payload := parseMetadataPayload(base)
	if payload == nil {
		payload = map[string]string{}
	}

	if categoryID != nil {
		payload["category_id"] = categoryID.String()
	}
	if occurredAt != nil {
		payload["date"] = occurredAt.UTC().Format("2006-01-02")
	}
	if sourceAccountID != nil {
		payload["source_account_id"] = *sourceAccountID
		payload["from_account_id"] = *sourceAccountID
	}
	if destinationAccountID != nil {
		payload["destination_account_id"] = *destinationAccountID
		payload["to_account_id"] = *destinationAccountID
	}
	if sourceAmount != nil {
		payload["source_amount"] = sourceAmount.String()
	}
	if sourceCurrency != nil {
		payload["source_currency"] = *sourceCurrency
	}
	if destinationAmount != nil {
		payload["destination_amount"] = destinationAmount.String()
	}
	if destinationCurrency != nil {
		payload["destination_currency"] = *destinationCurrency
	}

	if len(payload) == 0 {
		if base == nil || strings.TrimSpace(*base) == "" {
			return nil, nil
		}
		return base, nil
	}

	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to encode metadata: %w", err)
	}
	value := string(raw)
	return &value, nil
}

func parseMetadataPayload(metadata *string) map[string]string {
	if metadata == nil || strings.TrimSpace(*metadata) == "" {
		return nil
	}
	var payload map[string]string
	if err := json.Unmarshal([]byte(*metadata), &payload); err != nil {
		return nil
	}
	return payload
}

func transactionMetadataAmount(tx *models.Transaction, key string) *float64 {
	payload := parseMetadataPayload(tx.Metadata)
	if payload == nil {
		return nil
	}

	raw := strings.TrimSpace(payload[key])
	if raw == "" {
		return nil
	}

	parsed, err := decimal.NewFromString(raw)
	if err != nil {
		return nil
	}
	value, _ := parsed.Float64()
	return &value
}

func transactionMetadataCurrency(tx *models.Transaction, key string) *string {
	payload := parseMetadataPayload(tx.Metadata)
	if payload == nil {
		return nil
	}

	raw := strings.ToUpper(strings.TrimSpace(payload[key]))
	if raw == "" {
		return nil
	}
	return &raw
}

func transactionCategoryID(tx *models.Transaction) *string {
	if tx.CategoryID != nil {
		value := tx.CategoryID.String()
		return &value
	}
	payload := parseMetadataPayload(tx.Metadata)
	if payload == nil || strings.TrimSpace(payload["category_id"]) == "" {
		return nil
	}
	value := strings.TrimSpace(payload["category_id"])
	return &value
}

func transactionSourceAccountID(tx *models.Transaction) *string {
	if tx.SourceAccountID != nil && strings.TrimSpace(*tx.SourceAccountID) != "" {
		value := strings.TrimSpace(*tx.SourceAccountID)
		return &value
	}
	payload := parseMetadataPayload(tx.Metadata)
	if payload == nil {
		return nil
	}
	value := strings.TrimSpace(payload["source_account_id"])
	if value == "" {
		value = strings.TrimSpace(payload["from_account_id"])
	}
	if value == "" {
		return nil
	}
	return &value
}

func transactionDestinationAccountID(tx *models.Transaction) *string {
	if tx.DestinationAccountID != nil && strings.TrimSpace(*tx.DestinationAccountID) != "" {
		value := strings.TrimSpace(*tx.DestinationAccountID)
		return &value
	}
	payload := parseMetadataPayload(tx.Metadata)
	if payload == nil {
		return nil
	}
	value := strings.TrimSpace(payload["destination_account_id"])
	if value == "" {
		value = strings.TrimSpace(payload["to_account_id"])
	}
	if value == "" {
		return nil
	}
	return &value
}

func transactionJournalEntryID(tx *models.Transaction) *string {
	if tx.JournalEntryID != nil && strings.TrimSpace(*tx.JournalEntryID) != "" {
		value := strings.TrimSpace(*tx.JournalEntryID)
		return &value
	}
	payload := parseMetadataPayload(tx.Metadata)
	if payload == nil || strings.TrimSpace(payload["journal_entry_id"]) == "" {
		return nil
	}
	value := strings.TrimSpace(payload["journal_entry_id"])
	return &value
}

func transactionSourceAmount(tx *models.Transaction, fallback float64) *float64 {
	if value := transactionMetadataAmount(tx, "source_amount"); value != nil {
		return value
	}
	if tx.Type == models.TransactionTypeExpense || tx.Type == models.TransactionTypeTransfer {
		return float64Ptr(fallback)
	}
	return nil
}

func transactionSourceCurrency(tx *models.Transaction, fallback string) *string {
	if value := transactionMetadataCurrency(tx, "source_currency"); value != nil {
		return value
	}
	if tx.Type == models.TransactionTypeExpense || tx.Type == models.TransactionTypeTransfer {
		return stringValuePtr(strings.ToUpper(strings.TrimSpace(fallback)))
	}
	return nil
}

func transactionDestinationAmount(tx *models.Transaction, fallback float64) *float64 {
	if value := transactionMetadataAmount(tx, "destination_amount"); value != nil {
		return value
	}
	if tx.Type == models.TransactionTypeIncome || tx.Type == models.TransactionTypeTransfer {
		return float64Ptr(fallback)
	}
	return nil
}

func transactionDestinationCurrency(tx *models.Transaction, fallback string) *string {
	if value := transactionMetadataCurrency(tx, "destination_currency"); value != nil {
		return value
	}
	if tx.Type == models.TransactionTypeIncome || tx.Type == models.TransactionTypeTransfer {
		return stringValuePtr(strings.ToUpper(strings.TrimSpace(fallback)))
	}
	return nil
}

func transactionOccurredAt(tx *models.Transaction) time.Time {
	if tx.OccurredAt.IsZero() {
		return tx.CreatedAt
	}
	return tx.OccurredAt
}

func resolveAccountID(explicit, metadata *string, keys ...string) *string {
	if explicit != nil {
		value := strings.TrimSpace(*explicit)
		if value != "" {
			return &value
		}
	}

	payload := parseMetadataPayload(metadata)
	if payload == nil {
		return nil
	}

	for _, key := range keys {
		value := strings.TrimSpace(payload[key])
		if value != "" {
			return &value
		}
	}
	return nil
}

func resolveOptionalAmount(explicit *float64, metadata *string, keys ...string) (*decimal.Decimal, error) {
	if explicit != nil {
		value := decimal.NewFromFloat(*explicit)
		if value.LessThanOrEqual(decimal.Zero) {
			return nil, errors.New("amount overrides must be positive")
		}
		return &value, nil
	}

	payload := parseMetadataPayload(metadata)
	if payload == nil {
		return nil, nil
	}

	for _, key := range keys {
		raw := strings.TrimSpace(payload[key])
		if raw == "" {
			continue
		}

		parsed, err := decimal.NewFromString(raw)
		if err != nil {
			return nil, fmt.Errorf("invalid %s", key)
		}
		if parsed.LessThanOrEqual(decimal.Zero) {
			return nil, errors.New("amount overrides must be positive")
		}
		return &parsed, nil
	}

	return nil, nil
}

func resolveOptionalCurrency(explicit, metadata *string, keys ...string) *string {
	if explicit != nil {
		value := strings.ToUpper(strings.TrimSpace(*explicit))
		if value != "" {
			return &value
		}
	}

	payload := parseMetadataPayload(metadata)
	if payload == nil {
		return nil
	}

	for _, key := range keys {
		value := strings.ToUpper(strings.TrimSpace(payload[key]))
		if value != "" {
			return &value
		}
	}

	return nil
}

func firstNonNilString(values ...*string) *string {
	for _, value := range values {
		if value != nil {
			return value
		}
	}
	return nil
}

func float64Ptr(value float64) *float64 {
	return &value
}

func stringValuePtr(value string) *string {
	return &value
}
