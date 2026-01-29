package rest

// @title Rate Service API
// @version 1.0
// @description This is the Rate Service API documentation. It provides exchange rate and currency conversion APIs.
// @contact.name API Support
// @contact.email support@rateservice.example.com
// @host localhost:8080
// @BasePath /v1
//
// @tag.name Rate
// @tag.description Exchange rate operations
//
// @tag.name Conversion
// @tag.description Currency conversion operations
//
// @tag.name System
// @tag.description System and health endpoints

import (
	"encoding/json"
	"net/http"
	"time"

	"rate_service/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/swaggo/http-swagger/v2"
	"go.uber.org/zap"
)

// Handler handles HTTP requests.
type Handler struct {
	svc   *service.RateService
	logger *zap.Logger
}

// NewHandler creates a new REST handler.
func NewHandler(svc *service.RateService, logger *zap.Logger) *Handler {
	return &Handler{
		svc:   svc,
		logger: logger,
	}
}

// RegisterRoutes registers all routes.
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Get("/health", h.Health)
	r.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
	))

	v1 := chi.NewRouter()
	v1.Get("/rate/{base}/{quote}", h.GetRate)
	v1.Post("/rates", h.GetRatesBatch)
	v1.Get("/pairs", h.GetSupportedPairs)
	v1.Post("/convert", h.Convert)

	r.Mount("/v1", v1)
}

// Health handles health check requests.
// @Summary Health check
// @Description Check if the service is healthy
// @Tags System
// @Produce json
// @Success 200 {object} map[string]string "Service is healthy"
// @Router /health [get]
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":    "healthy",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}

// GetRate handles rate lookup requests.
// @Summary Get exchange rate
// @Description Get the exchange rate for a base/quote currency pair
// @Tags Rate
// @Produce json
// @Param base path string true "Base currency (e.g., BTC)"
// @Param quote path string true "Quote currency (e.g., USDT)"
// @Success 200 {object} RateResponse "Exchange rate"
// @Failure 400 {object} string "Invalid request"
// @Failure 404 {object} string "Rate not found"
// @Router /v1/rate/{base}/{quote} [get]
func (h *Handler) GetRate(w http.ResponseWriter, r *http.Request) {
	base := chi.URLParam(r, "base")
	quote := chi.URLParam(r, "quote")

	if base == "" || quote == "" {
		http.Error(w, "base and quote are required", http.StatusBadRequest)
		return
	}

	rate, err := h.svc.GetRate(r.Context(), base, quote)
	if err != nil {
		h.logger.Error("Failed to get rate",
			zap.String("base", base),
			zap.String("quote", quote),
			zap.Error(err))
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(rate)
}

// BatchRateRequest represents a batch rate request.
type BatchRateRequest struct {
	Pairs [][2]string `json:"pairs"`
}

// BatchRateResponse represents a batch rate response.
type BatchRateResponse struct {
	Rates []*RateResponse `json:"rates"`
}

// RateResponse represents a rate in the response.
type RateResponse struct {
	Base      string  `json:"base"`
	Quote     string  `json:"quote"`
	Value     float64 `json:"value"`
	Source    string  `json:"source"`
	UpdatedAt string  `json:"updated_at"`
}

// GetRatesBatch handles batch rate lookup requests.
// @Summary Get batch exchange rates
// @Description Get exchange rates for multiple currency pairs
// @Tags Rate
// @Accept json
// @Produce json
// @Param request body BatchRateRequest true "Batch rate request"
// @Success 200 {object} BatchRateResponse "Exchange rates"
// @Failure 400 {object} string "Invalid request"
// @Router /v1/rates [post]
func (h *Handler) GetRatesBatch(w http.ResponseWriter, r *http.Request) {
	var req BatchRateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if len(req.Pairs) == 0 {
		http.Error(w, "pairs are required", http.StatusBadRequest)
		return
	}

	rates, err := h.svc.GetRateBatch(r.Context(), req.Pairs)
	if err != nil {
		h.logger.Error("Failed to get batch rates", zap.Error(err))
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := BatchRateResponse{
		Rates: make([]*RateResponse, 0, len(rates)),
	}

	for _, rate := range rates {
		response.Rates = append(response.Rates, &RateResponse{
			Base:      rate.Base,
			Quote:     rate.Quote,
			Value:     rate.Value,
			Source:    rate.Source,
			UpdatedAt: rate.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetSupportedPairs handles supported pairs requests.
// @Summary Get supported currency pairs
// @Description Get list of all supported currency pairs
// @Tags Rate
// @Produce json
// @Success 200 {object} map[string]interface{} "Supported pairs"
// @Router /v1/pairs [get]
func (h *Handler) GetSupportedPairs(w http.ResponseWriter, r *http.Request) {
	pairs := h.svc.GetSupportedPairs()

	// Convert pairs to string format (e.g., "BTC/USDT")
	pairStrings := make([]string, len(pairs))
	for i, pair := range pairs {
		pairStrings[i] = pair[0] + "/" + pair[1]
	}

	response := map[string]interface{}{
		"pairs": pairStrings,
		"count": len(pairs),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// ConvertRequest represents a conversion request.
type ConvertRequest struct {
	From   string  `json:"from"`
	To     string  `json:"to"`
	Amount float64 `json:"amount"`
}

// ConvertResponse represents a conversion response.
type ConvertResponse struct {
	From      string  `json:"from"`
	To        string  `json:"to"`
	Amount    float64 `json:"amount"`
	Converted float64 `json:"converted"`
	Rate      float64 `json:"rate"`
}

// Convert handles currency conversion requests.
// @Summary Convert currency
// @Description Convert an amount from one currency to another
// @Tags Conversion
// @Accept json
// @Produce json
// @Param request body ConvertRequest true "Conversion request"
// @Success 200 {object} ConvertResponse "Conversion result"
// @Failure 400 {object} string "Invalid request"
// @Router /v1/convert [post]
func (h *Handler) Convert(w http.ResponseWriter, r *http.Request) {
	var req ConvertRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.From == "" || req.To == "" || req.Amount <= 0 {
		http.Error(w, "from, to, and positive amount are required", http.StatusBadRequest)
		return
	}

	converted, err := h.svc.Convert(r.Context(), req.Amount, req.From, req.To)
	if err != nil {
		h.logger.Error("Conversion failed",
			zap.String("from", req.From),
			zap.String("to", req.To),
			zap.Float64("amount", req.Amount),
			zap.Error(err))
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Get the rate for reference
	rate, _ := h.svc.GetRate(r.Context(), req.From, req.To)

	response := ConvertResponse{
		From:      req.From,
		To:        req.To,
		Amount:    req.Amount,
		Converted: converted,
	}
	if rate != nil {
		response.Rate = rate.Value
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
