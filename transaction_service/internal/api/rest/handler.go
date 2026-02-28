package rest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/mbookeeping/transaction_service/internal/models"
	"github.com/mbookeeping/transaction_service/internal/service"
	"github.com/shopspring/decimal"
)

// Handler handles REST API requests
type Handler struct {
	svc *service.TransactionService
}

// NewHandler creates a new REST handler
func NewHandler(svc *service.TransactionService) *Handler {
	return &Handler{svc: svc}
}

// RegisterRoutes registers all REST routes
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/api/v1/transactions", func(r chi.Router) {
		r.Get("/balance", h.GetBalance)
		r.Get("/monthly-stats", h.GetMonthlyStats)
		r.Get("/{id}", h.GetTransaction)
		r.Post("/", h.CreateTransaction)
		r.Put("/{id}/complete", h.CompleteTransaction)
		r.Delete("/{id}", h.DeleteTransaction)
	})
}

// CreateTransactionRequest represents a request to create a transaction
type CreateTransactionRequest struct {
	Type        string                 `json:"type"`
	Description string                 `json:"description"`
	Currency    string                 `json:"currency"`
	Legs        []CreateLegRequest     `json:"legs"`
	Metadata    *string                `json:"metadata,omitempty"`
}

// CreateLegRequest represents a leg in the create request
type CreateLegRequest struct {
	FromPartyType   string    `json:"from_party_type"`
	FromPartyUserID *string   `json:"from_party_user_id,omitempty"`
	FromPartyName   string    `json:"from_party_name,omitempty"`
	ToPartyType     string    `json:"to_party_type"`
	ToPartyUserID   *string   `json:"to_party_user_id,omitempty"`
	ToPartyName     string    `json:"to_party_name,omitempty"`
	Amount          string    `json:"amount"`
	Direction       string    `json:"direction"`
}

// TransactionResponse represents a transaction response
type TransactionResponse struct {
	ID          string            `json:"id"`
	TenantID    string            `json:"tenant_id"`
	UserID      string            `json:"user_id"`
	Type        string            `json:"type"`
	Description string            `json:"description"`
	Status      string            `json:"status"`
	Metadata    *string           `json:"metadata,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	Legs        []LegResponse     `json:"legs,omitempty"`
}

// LegResponse represents a leg in the response
type LegResponse struct {
	ID            string    `json:"id"`
	TransactionID string    `json:"transaction_id"`
	FromParty     PartyResponse `json:"from_party"`
	ToParty       PartyResponse `json:"to_party"`
	Amount        string    `json:"amount"`
	Currency      string    `json:"currency"`
	Direction     string    `json:"direction"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
}

// PartyResponse represents a party in the response
type PartyResponse struct {
	Type   string  `json:"type"`
	UserID *string `json:"user_id,omitempty"`
	Name   string  `json:"name,omitempty"`
}

// BalanceResponse represents a balance response with detailed breakdown
type BalanceResponse struct {
	Total   string `json:"total"`
	Income  string `json:"income"`
	Expense string `json:"expense"`
	Pending string `json:"pending"`
}

// MonthlyStatsItem represents stats for a single month
type MonthlyStatsItem struct {
	Month   string `json:"month"`
	Income  string `json:"income"`
	Expense string `json:"expense"`
	Net     string `json:"net"`
}

// MonthlyStatsResponse represents the monthly stats response
type MonthlyStatsResponse struct {
	Stats []MonthlyStatsItem `json:"stats"`
}

// CreateTransaction handles creating a new transaction
func (h *Handler) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	// Extract tenant and user from context (set by auth middleware)
	tenantIDStr := r.Header.Get("X-Tenant-ID")
	userIDStr := r.Header.Get("X-User-ID")

	if tenantIDStr == "" || userIDStr == "" {
		http.Error(w, `{"error": "missing tenant or user id"}`, http.StatusUnauthorized)
		return
	}

	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		http.Error(w, `{"error": "invalid tenant id"}`, http.StatusBadRequest)
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		http.Error(w, `{"error": "invalid user id"}`, http.StatusBadRequest)
		return
	}

	var req CreateTransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf(`{"error": "invalid request: %s"}`, err.Error()), http.StatusBadRequest)
		return
	}

	// Convert request to service input
	legs := make([]service.CreateLegInput, len(req.Legs))
	for i, leg := range req.Legs {
		amount, err := decimal.NewFromString(leg.Amount)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error": "invalid amount: %s"}`, err.Error()), http.StatusBadRequest)
			return
		}

		var fromUserID, toUserID *uuid.UUID
		if leg.FromPartyUserID != nil && *leg.FromPartyUserID != "" {
			uid, err := uuid.Parse(*leg.FromPartyUserID)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "invalid from_party_user_id"}`), http.StatusBadRequest)
				return
			}
			fromUserID = &uid
		}
		if leg.ToPartyUserID != nil && *leg.ToPartyUserID != "" {
			uid, err := uuid.Parse(*leg.ToPartyUserID)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "invalid to_party_user_id"}`), http.StatusBadRequest)
				return
			}
			toUserID = &uid
		}

		legs[i] = service.CreateLegInput{
			FromPartyType:   models.PartyType(leg.FromPartyType),
			FromPartyUserID: fromUserID,
			FromPartyName:   leg.FromPartyName,
			ToPartyType:     models.PartyType(leg.ToPartyType),
			ToPartyUserID:   toUserID,
			ToPartyName:     leg.ToPartyName,
			Amount:          amount,
			Direction:       models.Direction(leg.Direction),
		}
	}

	input := service.CreateTransactionInput{
		Type:        models.TransactionType(req.Type),
		Description: req.Description,
		Currency:    req.Currency,
		Legs:        legs,
		Metadata:    req.Metadata,
	}

	tx, err := h.svc.Create(r.Context(), tenantID, userID, input)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error": "%s"}`, err.Error()), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(transactionToResponse(tx))
}

// GetTransaction retrieves a transaction by ID
func (h *Handler) GetTransaction(w http.ResponseWriter, r *http.Request) {
	tenantIDStr := r.Header.Get("X-Tenant-ID")
	if tenantIDStr == "" {
		http.Error(w, `{"error": "missing tenant id"}`, http.StatusUnauthorized)
		return
	}

	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		http.Error(w, `{"error": "invalid tenant id"}`, http.StatusBadRequest)
		return
	}

	txIDStr := chi.URLParam(r, "id")
	txID, err := uuid.Parse(txIDStr)
	if err != nil {
		http.Error(w, `{"error": "invalid transaction id"}`, http.StatusBadRequest)
		return
	}

	tx, err := h.svc.GetByID(r.Context(), tenantID, txID)
	if err != nil {
		if err == service.ErrTransactionNotFound {
			http.Error(w, `{"error": "transaction not found"}`, http.StatusNotFound)
			return
		}
		http.Error(w, fmt.Sprintf(`{"error": "%s"}`, err.Error()), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(transactionToResponse(tx))
}

// GetBalance returns the balance breakdown for a user
func (h *Handler) GetBalance(w http.ResponseWriter, r *http.Request) {
	tenantIDStr := r.Header.Get("X-Tenant-ID")
	userIDStr := r.Header.Get("X-User-ID")

	if tenantIDStr == "" || userIDStr == "" {
		http.Error(w, `{"error": "missing tenant or user id"}`, http.StatusUnauthorized)
		return
	}

	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		http.Error(w, `{"error": "invalid tenant id"}`, http.StatusBadRequest)
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		http.Error(w, `{"error": "invalid user id"}`, http.StatusBadRequest)
		return
	}

	// Get all transactions for the user to compute detailed balance
	transactions, err := h.svc.List(r.Context(), tenantID, nil, nil)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error": "%s"}`, err.Error()), http.StatusInternalServerError)
		return
	}

	var income, expense, pending decimal.Decimal

	for _, tx := range transactions {
		for _, leg := range tx.Legs {
			// Check if user is involved in this leg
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

	response := BalanceResponse{
		Total:   total.String(),
		Income:  income.String(),
		Expense: expense.String(),
		Pending: pending.String(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetMonthlyStats returns monthly aggregated income and expense stats
func (h *Handler) GetMonthlyStats(w http.ResponseWriter, r *http.Request) {
	tenantIDStr := r.Header.Get("X-Tenant-ID")
	userIDStr := r.Header.Get("X-User-ID")

	if tenantIDStr == "" || userIDStr == "" {
		http.Error(w, `{"error": "missing tenant or user id"}`, http.StatusUnauthorized)
		return
	}

	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		http.Error(w, `{"error": "invalid tenant id"}`, http.StatusBadRequest)
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		http.Error(w, `{"error": "invalid user id"}`, http.StatusBadRequest)
		return
	}

	// Get all transactions for the user
	transactions, err := h.svc.List(r.Context(), tenantID, nil, nil)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error": "%s"}`, err.Error()), http.StatusInternalServerError)
		return
	}

	// Aggregate by month
	monthlyData := make(map[string]*MonthlyStatsItem)

	for _, tx := range transactions {
		if tx.Status != models.TransactionStatusCompleted {
			continue
		}

		monthKey := tx.CreatedAt.Format("2006-01")

		if _, exists := monthlyData[monthKey]; !exists {
			monthlyData[monthKey] = &MonthlyStatsItem{
				Month:   monthKey,
				Income:  "0",
				Expense: "0",
				Net:     "0",
			}
		}

		stats := monthlyData[monthKey]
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

	// Convert map to slice
	stats := make([]MonthlyStatsItem, 0, len(monthlyData))
	for _, item := range monthlyData {
		stats = append(stats, *item)
	}

	response := MonthlyStatsResponse{Stats: stats}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// CompleteTransaction marks a transaction as completed
func (h *Handler) CompleteTransaction(w http.ResponseWriter, r *http.Request) {
	tenantIDStr := r.Header.Get("X-Tenant-ID")
	if tenantIDStr == "" {
		http.Error(w, `{"error": "missing tenant id"}`, http.StatusUnauthorized)
		return
	}

	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		http.Error(w, `{"error": "invalid tenant id"}`, http.StatusBadRequest)
		return
	}

	txIDStr := chi.URLParam(r, "id")
	txID, err := uuid.Parse(txIDStr)
	if err != nil {
		http.Error(w, `{"error": "invalid transaction id"}`, http.StatusBadRequest)
		return
	}

	tx, err := h.svc.Complete(r.Context(), tenantID, txID)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error": "%s"}`, err.Error()), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(transactionToResponse(tx))
}

// DeleteTransaction cancels a transaction (with tenant ownership verification)
func (h *Handler) DeleteTransaction(w http.ResponseWriter, r *http.Request) {
	tenantIDStr := r.Header.Get("X-Tenant-ID")
	if tenantIDStr == "" {
		http.Error(w, `{"error": "missing tenant id"}`, http.StatusUnauthorized)
		return
	}

	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		http.Error(w, `{"error": "invalid tenant id"}`, http.StatusBadRequest)
		return
	}

	txIDStr := chi.URLParam(r, "id")
	txID, err := uuid.Parse(txIDStr)
	if err != nil {
		http.Error(w, `{"error": "invalid transaction id"}`, http.StatusBadRequest)
		return
	}

	// First, verify the transaction exists and belongs to the tenant
	tx, err := h.svc.GetByID(r.Context(), tenantID, txID)
	if err != nil {
		if err == service.ErrTransactionNotFound {
			http.Error(w, `{"error": "transaction not found"}`, http.StatusNotFound)
			return
		}
		http.Error(w, fmt.Sprintf(`{"error": "%s"}`, err.Error()), http.StatusInternalServerError)
		return
	}

	// Verify tenant ownership
	if tx.TenantID != tenantID {
		http.Error(w, `{"error": "transaction not found"}`, http.StatusNotFound)
		return
	}

	// Cancel the transaction
	tx, err = h.svc.Cancel(r.Context(), tenantID, txID)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error": "%s"}`, err.Error()), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(transactionToResponse(tx))
}

// Helper function to convert transaction model to response
func transactionToResponse(tx *models.Transaction) *TransactionResponse {
	legs := make([]LegResponse, len(tx.Legs))
	for i, leg := range tx.Legs {
		legs[i] = legToResponse(leg)
	}

	return &TransactionResponse{
		ID:          tx.ID.String(),
		TenantID:    tx.TenantID.String(),
		UserID:      tx.UserID.String(),
		Type:        string(tx.Type),
		Description: tx.Description,
		Status:      string(tx.Status),
		Metadata:    tx.Metadata,
		CreatedAt:   tx.CreatedAt,
		UpdatedAt:   tx.UpdatedAt,
		Legs:        legs,
	}
}

// Helper function to convert leg model to response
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
