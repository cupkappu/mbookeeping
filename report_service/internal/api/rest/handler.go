package rest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/mbookeeping/report_service/internal/models"
	"github.com/mbookeeping/report_service/internal/service"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type Handler struct {
	svc    *service.ReportService
	logger *zap.Logger
}

func NewHandler(svc *service.ReportService, logger *zap.Logger) *Handler {
	return &Handler{svc: svc, logger: logger}
}

// APIError represents a structured API error response
type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

const (
	ErrCodeUnauthorized  = "UNAUTHORIZED"
	ErrCodeBadRequest    = "BAD_REQUEST"
	ErrCodeInternalError = "INTERNAL_ERROR"
	maxTrendMonths       = 24
)

// getTenantIDFromContext safely extracts tenant_id from context
func getTenantIDFromContext(ctx context.Context) (uuid.UUID, error) {
	val := ctx.Value("tenant_id")
	if val == nil {
		return uuid.Nil, fmt.Errorf("tenant_id not found in context")
	}

	id, ok := val.(uuid.UUID)
	if !ok {
		return uuid.Nil, fmt.Errorf("tenant_id has invalid type: expected uuid.UUID, got %T", val)
	}

	if id == uuid.Nil {
		return uuid.Nil, fmt.Errorf("tenant_id is empty UUID")
	}

	return id, nil
}

func (h *Handler) writeErrorWithCode(w http.ResponseWriter, status int, code, message string) {
	h.writeJSON(w, status, APIError{Code: code, Message: message})
}

func (h *Handler) RegisterRoutes(router chi.Router) {
	router.Get("/api/v1/reports/summary", h.GetSummaryReport)
	router.Get("/api/v1/reports/aa", h.GetAAReport)
	router.Get("/api/v1/reports/trend", h.GetTrendReport)
	router.Get("/api/v1/reports/by-category", h.GetByCategoryReport)
}

func (h *Handler) GetSummaryReport(w http.ResponseWriter, r *http.Request) {
	tenantID, err := getTenantIDFromContext(r.Context())
	if err != nil {
		h.logger.Warn("context validation failed", zap.Error(err), zap.String("path", r.URL.Path))
		h.writeErrorWithCode(w, http.StatusUnauthorized, ErrCodeUnauthorized, "Missing or invalid authentication")
		return
	}

	period := r.URL.Query().Get("period")
	period = strings.TrimSpace(period)
	if period == "" {
		h.writeError(w, http.StatusBadRequest, "period is required")
		return
	}

	report, err := h.svc.GetSummaryReport(r.Context(), tenantID, period)
	if err != nil {
		h.logger.Error("failed to get summary report", zap.Error(err))
		if errors.Is(err, service.ErrInvalidPeriod) {
			h.writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, report)
}

func (h *Handler) GetAAReport(w http.ResponseWriter, r *http.Request) {
	tenantID, err := getTenantIDFromContext(r.Context())
	if err != nil {
		h.logger.Warn("context validation failed", zap.Error(err), zap.String("path", r.URL.Path))
		h.writeErrorWithCode(w, http.StatusUnauthorized, ErrCodeUnauthorized, "Missing or invalid authentication")
		return
	}

	period := r.URL.Query().Get("period")
	period = strings.TrimSpace(period)
	if period == "" {
		h.writeError(w, http.StatusBadRequest, "period is required")
		return
	}

	report, err := h.svc.GetAAReport(r.Context(), tenantID, period)
	if err != nil {
		h.logger.Error("failed to get AA report", zap.Error(err))
		if errors.Is(err, service.ErrInvalidPeriod) {
			h.writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, report)
}

func (h *Handler) GetTrendReport(w http.ResponseWriter, r *http.Request) {
	tenantID, err := getTenantIDFromContext(r.Context())
	if err != nil {
		h.logger.Warn("context validation failed", zap.Error(err), zap.String("path", r.URL.Path))
		h.writeErrorWithCode(w, http.StatusUnauthorized, ErrCodeUnauthorized, "Missing or invalid authentication")
		return
	}

	period := r.URL.Query().Get("period")
	period = strings.TrimSpace(period)
	if period == "" {
		h.writeError(w, http.StatusBadRequest, "period is required")
		return
	}

	months := 3 // default
	if m := r.URL.Query().Get("months"); m != "" {
		parsed, err := strconv.Atoi(m)
		if err != nil || parsed < 1 || parsed > maxTrendMonths {
			h.writeError(w, http.StatusBadRequest, fmt.Sprintf("months must be between 1 and %d", maxTrendMonths))
			return
		}
		months = parsed
	}

	report, err := h.svc.GetTrendReport(r.Context(), tenantID, period, months)
	if err != nil {
		h.logger.Error("failed to get trend report", zap.Error(err))
		if errors.Is(err, service.ErrInvalidPeriod) {
			h.writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, report)
}

func (h *Handler) GetByCategoryReport(w http.ResponseWriter, r *http.Request) {
	tenantID, err := getTenantIDFromContext(r.Context())
	if err != nil {
		h.logger.Warn("context validation failed", zap.Error(err), zap.String("path", r.URL.Path))
		h.writeErrorWithCode(w, http.StatusUnauthorized, ErrCodeUnauthorized, "Missing or invalid authentication")
		return
	}

	period := r.URL.Query().Get("period")
	period = strings.TrimSpace(period)
	if period == "" {
		h.writeError(w, http.StatusBadRequest, "period is required")
		return
	}

	categoryType := r.URL.Query().Get("type")

	report, err := h.svc.GetByCategoryReport(r.Context(), tenantID, period, categoryType)
	if err != nil {
		h.logger.Error("failed to get by-category report", zap.Error(err))
		if errors.Is(err, service.ErrInvalidPeriod) {
			h.writeError(w, http.StatusBadRequest, err.Error())
			return
		}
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
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func (h *Handler) writeError(w http.ResponseWriter, status int, message string) {
	h.writeJSON(w, status, map[string]string{"error": message})
}
