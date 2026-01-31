package rest

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/mbookeeping/report_service/internal/models"
	"github.com/mbookeeping/report_service/internal/service"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type Handler struct {
	svc   *service.ReportService
	logger *zap.Logger
}

func NewHandler(svc *service.ReportService, logger *zap.Logger) *Handler {
	return &Handler{svc: svc, logger: logger}
}

func (h *Handler) RegisterRoutes(router *chi.Mux) {
	router.Get("/api/v1/reports/summary", h.GetSummaryReport)
	router.Get("/api/v1/reports/aa", h.GetAAReport)
	router.Get("/api/v1/reports/trend", h.GetTrendReport)
	router.Get("/api/v1/reports/by-category", h.GetByCategoryReport)
	router.Get("/health", h.Health)
}

func (h *Handler) GetSummaryReport(w http.ResponseWriter, r *http.Request) {
	tenantID := r.Context().Value("tenant_id").(uuid.UUID)
	period := r.URL.Query().Get("period")
	if period == "" {
		h.writeError(w, http.StatusBadRequest, "period is required")
		return
	}

	report, err := h.svc.GetSummaryReport(r.Context(), tenantID, period)
	if err != nil {
		h.logger.Error("failed to get summary report", zap.Error(err))
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, report)
}

func (h *Handler) GetAAReport(w http.ResponseWriter, r *http.Request) {
	tenantID := r.Context().Value("tenant_id").(uuid.UUID)
	period := r.URL.Query().Get("period")
	if period == "" {
		h.writeError(w, http.StatusBadRequest, "period is required")
		return
	}

	report, err := h.svc.GetAAReport(r.Context(), tenantID, period)
	if err != nil {
		h.logger.Error("failed to get AA report", zap.Error(err))
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, report)
}

func (h *Handler) GetTrendReport(w http.ResponseWriter, r *http.Request) {
	tenantID := r.Context().Value("tenant_id").(uuid.UUID)
	period := r.URL.Query().Get("period")
	if period == "" {
		h.writeError(w, http.StatusBadRequest, "period is required")
		return
	}

	months := 3 // default
	if m := r.URL.Query().Get("months"); m != "" {
		if parsed, err := strconv.Atoi(m); err == nil && parsed > 0 {
			months = parsed
		}
	}

	report, err := h.svc.GetTrendReport(r.Context(), tenantID, period, months)
	if err != nil {
		h.logger.Error("failed to get trend report", zap.Error(err))
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, report)
}

func (h *Handler) GetByCategoryReport(w http.ResponseWriter, r *http.Request) {
	tenantID := r.Context().Value("tenant_id").(uuid.UUID)
	period := r.URL.Query().Get("period")
	if period == "" {
		h.writeError(w, http.StatusBadRequest, "period is required")
		return
	}

	categoryType := r.URL.Query().Get("type")

	report, err := h.svc.GetByCategoryReport(r.Context(), tenantID, period, categoryType)
	if err != nil {
		h.logger.Error("failed to get by-category report", zap.Error(err))
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if report == nil {
		// Return empty report structure instead of null
		report = &models.ByCategoryReport{
			Period:      period,
			Type:        categoryType,
			Categories:  []*models.CategorySummary{},
			TotalAmount: decimal.Zero,
		}
	}

	h.writeJSON(w, http.StatusOK, report)
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	h.writeJSON(w, http.StatusOK, map[string]string{"status": "healthy"})
}

func (h *Handler) writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func (h *Handler) writeError(w http.ResponseWriter, status int, message string) {
	h.writeJSON(w, status, map[string]string{"error": message})
}
