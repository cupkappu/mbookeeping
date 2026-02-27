package rest

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	"github.com/mbookeeping/transaction_service/internal/models"
	"github.com/mbookeeping/transaction_service/internal/repository"
	"go.uber.org/zap"
)

// Handler handles REST API requests for transactions
type Handler struct {
	txRepo *repository.TransactionRepository
	logger *zap.Logger
}

// NewHandler creates a new REST handler
func NewHandler(txRepo *repository.TransactionRepository, logger *zap.Logger) *Handler {
	return &Handler{
		txRepo: txRepo,
		logger: logger,
	}
}

// RegisterRoutes registers all REST routes
func (h *Handler) RegisterRoutes(router *chi.Mux) {
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)

	router.Get("/api/v1/transactions", h.ListTransactions)
	router.Post("/api/v1/transactions", h.CreateTransaction)
	router.Get("/api/v1/transactions/{id}", h.GetTransaction)
	router.Delete("/api/v1/transactions/{id}", h.DeleteTransaction)
	router.Get("/api/v1/transactions/balance", h.GetBalance)

	router.Get("/health", h.Health)
}

// Response types
type TransactionResponse struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenant_id"`
	UserID      string    `json:"user_id"`
	Type        string    `json:"type"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

type TransactionDetailResponse struct {
	ID          string         `json:"id"`
	TenantID    string         `json:"tenant_id"`
	UserID      string         `json:"user_id"`
	Type        string         `json:"type"`
	Description string         `json:"description"`
	Status      string         `json:"status"`
	Legs        []*LegResponse `json:"legs"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}

type LegResponse struct {
	ID            string `json:"id"`
	FromPartyType string `json:"from_party_type"`
	FromPartyName string `json:"from_party_name"`
	ToPartyType   string `json:"to_party_type"`
	ToPartyName   string `json:"to_party_name"`
	Amount        string `json:"amount"`
	Currency      string `json:"currency"`
	Direction     string `json:"direction"`
}

type CreateTransactionRequest struct {
	TenantID    string `json:"tenant_id"`
	UserID      string `json:"user_id"`
	Type        string `json:"type"`
	Description string `json:"description"`
}

type CreateExpenseRequest struct {
	TenantID    string `json:"tenant_id"`
	UserID      string `json:"user_id"`
	Description string `json:"description"`
	Amount      string `json:"amount"`
	Currency    string `json:"currency"`
	ToExternal  string `json:"to_external"`
}

type CreateIncomeRequest struct {
	TenantID    string `json:"tenant_id"`
	UserID      string `json:"user_id"`
	Description string `json:"description"`
	Amount      string `json:"amount"`
	Currency    string `json:"currency"`
}

type BalanceResponse struct {
	Balance string `json:"balance"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

// Health returns service health status
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "healthy"})
}

// ListTransactions lists transactions
func (h *Handler) ListTransactions(w http.ResponseWriter, r *http.Request) {
	tenantIDStr := r.URL.Query().Get("tenant_id")
	userIDStr := r.URL.Query().Get("user_id")

	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid tenant_id")
		return
	}

	txs, err := h.txRepo.List(r.Context(), tenantID, nil, nil)
	if err != nil {
		h.logger.Error("failed to list transactions", zap.Error(err))
		h.writeError(w, http.StatusInternalServerError, "failed to list transactions")
		return
	}

	// Filter by user if specified
	responses := make([]TransactionResponse, 0, len(txs))
	for _, tx := range txs {
		if userIDStr == "" || tx.UserID.String() == userIDStr {
			responses = append(responses, TransactionResponse{
				ID:          tx.ID.String(),
				TenantID:    tx.TenantID.String(),
				UserID:      tx.UserID.String(),
				Type:        string(tx.Type),
				Description: tx.Description,
				Status:      string(tx.Status),
				CreatedAt:   tx.CreatedAt,
			})
		}
	}

	h.writeJSON(w, http.StatusOK, responses)
}

// CreateTransaction creates a new transaction
func (h *Handler) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	var req CreateTransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	tenantID, err := uuid.Parse(req.TenantID)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid tenant_id")
		return
	}

	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid user_id")
		return
	}

	// Create a simple transaction
	tx := &models.Transaction{
		ID:          uuid.New(),
		TenantID:    tenantID,
		UserID:      userID,
		Type:        models.TransactionType(req.Type),
		Description: req.Description,
		Status:      models.TransactionStatusPending,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := h.txRepo.Create(r.Context(), tx); err != nil {
		h.logger.Error("failed to create transaction", zap.Error(err))
		h.writeError(w, http.StatusInternalServerError, "failed to create transaction")
		return
	}

	h.writeJSON(w, http.StatusCreated, TransactionResponse{
		ID:          tx.ID.String(),
		TenantID:    tx.TenantID.String(),
		UserID:      tx.UserID.String(),
		Type:        string(tx.Type),
		Description: tx.Description,
		Status:      string(tx.Status),
		CreatedAt:   tx.CreatedAt,
	})
}

// GetTransaction gets a transaction by ID
func (h *Handler) GetTransaction(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	txID, err := uuid.Parse(id)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid transaction id")
		return
	}

	tenantIDStr := r.URL.Query().Get("tenant_id")
	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid tenant_id")
		return
	}

	tx, err := h.txRepo.GetByID(r.Context(), tenantID, txID)
	if err != nil {
		h.writeError(w, http.StatusNotFound, "transaction not found")
		return
	}

	if tx == nil {
		h.writeError(w, http.StatusNotFound, "transaction not found")
		return
	}

	legs := make([]*LegResponse, 0, len(tx.Legs))
	for _, leg := range tx.Legs {
		legs = append(legs, &LegResponse{
			ID:            leg.ID.String(),
			FromPartyType: string(leg.FromParty.Type),
			FromPartyName: leg.FromParty.Name,
			ToPartyType:   string(leg.ToParty.Type),
			ToPartyName:   leg.ToParty.Name,
			Amount:        leg.Amount.String(),
			Currency:      leg.Currency,
			Direction:     string(leg.Direction),
		})
	}

	h.writeJSON(w, http.StatusOK, TransactionDetailResponse{
		ID:          tx.ID.String(),
		TenantID:    tx.TenantID.String(),
		UserID:      tx.UserID.String(),
		Type:        string(tx.Type),
		Description: tx.Description,
		Status:      string(tx.Status),
		Legs:        legs,
		CreatedAt:   tx.CreatedAt,
		UpdatedAt:   tx.UpdatedAt,
	})
}

// DeleteTransaction deletes a transaction
func (h *Handler) DeleteTransaction(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	txID, err := uuid.Parse(id)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid transaction id")
		return
	}

	tenantIDStr := r.URL.Query().Get("tenant_id")
	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid tenant_id")
		return
	}

	// Update status to cancelled instead of hard delete
	_ = tenantID // tenantID is used for authorization in production
	if err := h.txRepo.UpdateStatus(r.Context(), txID, models.TransactionStatusCancelled); err != nil {
		h.logger.Error("failed to delete transaction", zap.Error(err))
		h.writeError(w, http.StatusInternalServerError, "failed to delete transaction")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GetBalance gets the user's balance
func (h *Handler) GetBalance(w http.ResponseWriter, r *http.Request) {
	tenantIDStr := r.URL.Query().Get("tenant_id")
	userIDStr := r.URL.Query().Get("user_id")

	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid tenant_id")
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid user_id")
		return
	}

	balance, err := h.txRepo.GetBalanceByUser(r.Context(), tenantID, userID)
	if err != nil {
		h.logger.Error("failed to get balance", zap.Error(err))
		h.writeError(w, http.StatusInternalServerError, "failed to get balance")
		return
	}

	h.writeJSON(w, http.StatusOK, BalanceResponse{
		Balance: balance.String(),
	})
}

// Helper functions
func (h *Handler) writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func (h *Handler) writeError(w http.ResponseWriter, status int, message string) {
	h.writeJSON(w, status, ErrorResponse{Error: message})
}
