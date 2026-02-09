package rest

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/mbookeeping/category_service/internal/models"
	"github.com/mbookeeping/category_service/internal/service"
	"go.uber.org/zap"
)

type Handler struct {
	svc    *service.CategoryService
	logger *zap.Logger
}

func NewHandler(svc *service.CategoryService, logger *zap.Logger) *Handler {
	return &Handler{svc: svc, logger: logger}
}

func (h *Handler) RegisterRoutes(router *chi.Mux) {
	router.Post("/api/v1/categories", h.CreateCategory)
	router.Get("/api/v1/categories", h.ListCategories)
	router.Get("/api/v1/categories/tree", h.ListCategoriesTree)
	router.Get("/api/v1/categories/{id}", h.GetCategory)
	router.Put("/api/v1/categories/{id}", h.UpdateCategory)
	router.Delete("/api/v1/categories/{id}", h.DeleteCategory)
	router.Get("/health", h.Health)
}

type CreateCategoryRequest struct {
	Name     string  `json:"name"`
	Type     string  `json:"type"`
	ParentID *string `json:"parent_id,omitempty"`
	Icon     string  `json:"icon,omitempty"`
}

func (h *Handler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	var req CreateCategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	tenantIDVal := r.Context().Value("tenant_id")
	if tenantIDVal == nil {
		h.writeError(w, http.StatusUnauthorized, "tenant_id not found in context")
		return
	}
	tenantID, ok := tenantIDVal.(uuid.UUID)
	if !ok {
		h.writeError(w, http.StatusUnauthorized, "invalid tenant_id type")
		return
	}

	userIDVal := r.Context().Value("user_id")
	if userIDVal == nil {
		h.writeError(w, http.StatusUnauthorized, "user_id not found in context")
		return
	}
	userID, ok := userIDVal.(uuid.UUID)
	if !ok {
		h.writeError(w, http.StatusUnauthorized, "invalid user_id type")
		return
	}

	input := service.CreateCategoryInput{
		Name: req.Name,
		Type: models.CategoryType(req.Type),
		Icon: req.Icon,
	}
	if req.ParentID != nil {
		parentID := uuid.MustParse(*req.ParentID)
		input.ParentID = &parentID
	}

	category, err := h.svc.Create(r.Context(), tenantID, userID, input)
	if err != nil {
		h.logger.Error("failed to create category", zap.Error(err))
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusCreated, category)
}

func (h *Handler) ListCategories(w http.ResponseWriter, r *http.Request) {
	tenantIDVal := r.Context().Value("tenant_id")
	if tenantIDVal == nil {
		h.writeError(w, http.StatusUnauthorized, "tenant_id not found in context")
		return
	}
	tenantID, ok := tenantIDVal.(uuid.UUID)
	if !ok {
		h.writeError(w, http.StatusUnauthorized, "invalid tenant_id type")
		return
	}
	categories, err := h.svc.List(r.Context(), tenantID, nil)
	if err != nil {
		h.logger.Error("failed to list categories", zap.Error(err))
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.writeJSON(w, http.StatusOK, categories)
}

func (h *Handler) ListCategoriesTree(w http.ResponseWriter, r *http.Request) {
	tenantIDVal := r.Context().Value("tenant_id")
	if tenantIDVal == nil {
		h.writeError(w, http.StatusUnauthorized, "tenant_id not found in context")
		return
	}
	tenantID, ok := tenantIDVal.(uuid.UUID)
	if !ok {
		h.writeError(w, http.StatusUnauthorized, "invalid tenant_id type")
		return
	}
	categories, err := h.svc.ListTree(r.Context(), tenantID)
	if err != nil {
		h.logger.Error("failed to list category tree", zap.Error(err))
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.writeJSON(w, http.StatusOK, categories)
}

func (h *Handler) GetCategory(w http.ResponseWriter, r *http.Request) {
	tenantIDVal := r.Context().Value("tenant_id")
	if tenantIDVal == nil {
		h.writeError(w, http.StatusUnauthorized, "tenant_id not found in context")
		return
	}
	tenantID, ok := tenantIDVal.(uuid.UUID)
	if !ok {
		h.writeError(w, http.StatusUnauthorized, "invalid tenant_id type")
		return
	}
	id := chi.URLParam(r, "id")

	categoryID, err := uuid.Parse(id)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid category ID")
		return
	}

	category, err := h.svc.GetByID(r.Context(), tenantID, categoryID)
	if err != nil {
		if err == service.ErrCategoryNotFound {
			h.writeError(w, http.StatusNotFound, "category not found")
			return
		}
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, category)
}

func (h *Handler) UpdateCategory(w http.ResponseWriter, r *http.Request) {
	tenantIDVal := r.Context().Value("tenant_id")
	if tenantIDVal == nil {
		h.writeError(w, http.StatusUnauthorized, "tenant_id not found in context")
		return
	}
	tenantID, ok := tenantIDVal.(uuid.UUID)
	if !ok {
		h.writeError(w, http.StatusUnauthorized, "invalid tenant_id type")
		return
	}
	id := chi.URLParam(r, "id")

	categoryID, err := uuid.Parse(id)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid category ID")
		return
	}

	var req CreateCategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	input := service.CreateCategoryInput{
		Name: req.Name,
		Type: models.CategoryType(req.Type),
		Icon: req.Icon,
	}
	if req.ParentID != nil {
		parentID := uuid.MustParse(*req.ParentID)
		input.ParentID = &parentID
	}

	category, err := h.svc.Update(r.Context(), tenantID, categoryID, input)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, category)
}

func (h *Handler) DeleteCategory(w http.ResponseWriter, r *http.Request) {
	tenantIDVal := r.Context().Value("tenant_id")
	if tenantIDVal == nil {
		h.writeError(w, http.StatusUnauthorized, "tenant_id not found in context")
		return
	}
	tenantID, ok := tenantIDVal.(uuid.UUID)
	if !ok {
		h.writeError(w, http.StatusUnauthorized, "invalid tenant_id type")
		return
	}
	id := chi.URLParam(r, "id")

	categoryID, err := uuid.Parse(id)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid category ID")
		return
	}

	if err := h.svc.Delete(r.Context(), tenantID, categoryID); err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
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
