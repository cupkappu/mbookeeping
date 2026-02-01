package rest

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/mbookeeping/social_service/internal/service"
	"go.uber.org/zap"
)

// Handler handles REST API requests
type Handler struct {
	svc   *service.SocialService
	logger *zap.Logger
}

// NewHandler creates a new REST handler
func NewHandler(svc *service.SocialService, logger *zap.Logger) *Handler {
	return &Handler{
		svc:   svc,
		logger: logger,
	}
}

// RegisterRoutes registers all REST routes
func (h *Handler) RegisterRoutes(router *chi.Mux) {
	// Friends routes
	router.Post("/api/v1/friends", h.AddFriend)
	router.Get("/api/v1/friends", h.ListFriends)
	router.Put("/api/v1/friends/{friendshipId}/accept", h.AcceptFriend)
	router.Delete("/api/v1/friends/{friendId}", h.RemoveFriend)

	// AA Split Group routes
	router.Post("/api/v1/aa-groups", h.CreateAASplitGroup)
	router.Get("/api/v1/aa-groups", h.ListAASplitGroups)
	router.Get("/api/v1/aa-groups/{groupId}", h.GetAASplitGroup)
	router.Post("/api/v1/aa-groups/{groupId}/members", h.AddAASplitMember)
	router.Get("/api/v1/aa-groups/{groupId}/members", h.ListAASplitMembers)

	// Health check
	router.Get("/health", h.Health)
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error string `json:"error"`
}

// AddFriend handles adding a friend request
func (h *Handler) AddFriend(w http.ResponseWriter, r *http.Request) {
	h.writeJSON(w, http.StatusOK, map[string]string{
		"message": "Use gRPC endpoint for friend operations",
	})
}

// ListFriends handles listing friends
func (h *Handler) ListFriends(w http.ResponseWriter, r *http.Request) {
	h.writeJSON(w, http.StatusOK, map[string]string{
		"message": "Use gRPC endpoint for friend operations",
	})
}

// AcceptFriend handles accepting a friend request
func (h *Handler) AcceptFriend(w http.ResponseWriter, r *http.Request) {
	h.writeJSON(w, http.StatusOK, map[string]string{
		"message": "Use gRPC endpoint for friend operations",
	})
}

// RemoveFriend handles removing a friend
func (h *Handler) RemoveFriend(w http.ResponseWriter, r *http.Request) {
	h.writeJSON(w, http.StatusOK, map[string]string{
		"message": "Use gRPC endpoint for friend operations",
	})
}

// CreateAASplitGroup handles creating an AA split group
func (h *Handler) CreateAASplitGroup(w http.ResponseWriter, r *http.Request) {
	h.writeJSON(w, http.StatusOK, map[string]string{
		"message": "Use gRPC endpoint for AA group operations",
	})
}

// ListAASplitGroups handles listing AA split groups
func (h *Handler) ListAASplitGroups(w http.ResponseWriter, r *http.Request) {
	h.writeJSON(w, http.StatusOK, map[string]string{
		"message": "Use gRPC endpoint for AA group operations",
	})
}

// GetAASplitGroup handles getting an AA split group
func (h *Handler) GetAASplitGroup(w http.ResponseWriter, r *http.Request) {
	groupID := chi.URLParam(r, "groupId")
	h.writeJSON(w, http.StatusOK, map[string]string{
		"group_id": groupID,
		"message":  "Use gRPC endpoint for AA group operations",
	})
}

// AddAASplitMember handles adding a member to AA split group
func (h *Handler) AddAASplitMember(w http.ResponseWriter, r *http.Request) {
	h.writeJSON(w, http.StatusOK, map[string]string{
		"message": "Use gRPC endpoint for AA group operations",
	})
}

// ListAASplitMembers handles listing AA split group members
func (h *Handler) ListAASplitMembers(w http.ResponseWriter, r *http.Request) {
	h.writeJSON(w, http.StatusOK, map[string]string{
		"message": "Use gRPC endpoint for AA group operations",
	})
}

// Health returns service health status
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	h.writeJSON(w, http.StatusOK, map[string]string{
		"status": "healthy",
	})
}

// Helper functions
func decodeJSON(r *http.Request, v interface{}) error {
	return json.NewDecoder(r.Body).Decode(v)
}

func (h *Handler) writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func (h *Handler) writeError(w http.ResponseWriter, status int, message string) {
	h.writeJSON(w, status, ErrorResponse{Error: message})
}
