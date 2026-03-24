package rest

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/mail"
	"regexp"
	"strings"

	"identity_service/internal/models"
	"identity_service/internal/repository"
	"identity_service/internal/service"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

// Handler handles REST API requests
type Handler struct {
	userRepo   repository.UserRepositoryInterface
	tenantRepo repository.TenantRepositoryInterface
	jwtService *service.JWTService
	bcryptCost int
	logger     *zap.Logger
}

// NewHandler creates a new REST handler
func NewHandler(
	userRepo repository.UserRepositoryInterface,
	tenantRepo repository.TenantRepositoryInterface,
	jwtService *service.JWTService,
	bcryptCost int,
	logger *zap.Logger,
) *Handler {
	return &Handler{
		userRepo:   userRepo,
		tenantRepo: tenantRepo,
		jwtService: jwtService,
		bcryptCost: bcryptCost,
		logger:     logger,
	}
}

// RegisterRoutes registers all REST routes
func (h *Handler) RegisterRoutes(router *chi.Mux) {
	router.Post("/api/v1/auth/register", h.Register)
	router.Post("/api/v1/auth/login", h.Login)
	router.Get("/api/v1/auth/me", h.Me)
	router.Get("/api/v1/auth/profile", h.Me)
	router.Put("/api/v1/auth/profile", h.UpdateProfile)
	router.Post("/api/v1/auth/change-password", h.ChangePassword)
	router.Post("/api/v1/auth/validate", h.ValidateToken)

	router.Get("/health", h.Health)
}

// RegisterRequest represents a registration request
type RegisterRequest struct {
	Email      string `json:"email"`
	Password   string `json:"password"`
	TenantName string `json:"tenant_name,omitempty"`
}

// LoginRequest represents a login request
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// TokenRequest represents a token validation request
type TokenRequest struct {
	Token string `json:"token"`
}

// AuthResponse represents an authentication response
type AuthResponse struct {
	User  interface{} `json:"user"`
	Token string      `json:"token"`
}

// UpdateProfileRequest represents a profile update request
type UpdateProfileRequest struct {
	Email             string `json:"email"`
	Name              string `json:"name"`
	PreferredCurrency string `json:"preferred_currency"`
}

// ChangePasswordRequest represents a password change request
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error string `json:"error"`
}

const maxJSONBodyBytes = 1 << 20

// Register handles user registration
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := decodeJSON(w, r, &req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.Email = normalizeEmail(req.Email)
	req.TenantName = strings.TrimSpace(req.TenantName)

	if req.Email == "" || req.Password == "" {
		h.writeError(w, http.StatusBadRequest, "email and password are required")
		return
	}
	if !isValidEmail(req.Email) {
		h.writeError(w, http.StatusBadRequest, "email is invalid")
		return
	}

	if err := validatePassword(req.Password); err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	existingUser, err := h.userRepo.GetByEmail(req.Email)
	if err != nil && !errors.Is(err, repository.ErrUserNotFound) {
		h.logger.Error("failed to check existing user", zap.Error(err))
		h.writeError(w, http.StatusInternalServerError, "failed to register user")
		return
	}
	if existingUser != nil {
		h.writeError(w, http.StatusConflict, "email already in use")
		return
	}

	// Create tenant first
	tenantName := req.TenantName
	if tenantName == "" {
		tenantName = req.Email
	}
	tenant := repository.NewTenant(tenantName)

	if err := h.tenantRepo.Create(tenant); err != nil {
		h.logger.Error("failed to create tenant", zap.Error(err))
		h.writeError(w, http.StatusInternalServerError, "failed to create tenant")
		return
	}

	// Hash password
	passwordHash, err := service.HashPassword(req.Password, h.bcryptCost)
	if err != nil {
		h.logger.Error("failed to hash password", zap.Error(err))
		h.writeError(w, http.StatusInternalServerError, "failed to process password")
		return
	}

	// Create user
	user := repository.NewUser(req.Email, passwordHash, tenant.ID)

	if err := h.userRepo.Create(user); err != nil {
		h.logger.Error("failed to create user", zap.Error(err))
		h.writeError(w, http.StatusInternalServerError, "failed to create user")
		return
	}

	// Generate token
	token, err := h.jwtService.GenerateToken(user.ID, user.TenantID, user.Email)
	if err != nil {
		h.logger.Error("failed to generate token", zap.Error(err))
		h.writeError(w, http.StatusInternalServerError, "failed to generate token")
		return
	}

	h.logger.Info("user registered", zap.String("user_id", user.ID), zap.String("email", user.Email))

	h.writeJSON(w, http.StatusCreated, AuthResponse{
		User: map[string]interface{}{
			"id":                 user.ID,
			"tenant_id":          user.TenantID,
			"email":              user.Email,
			"name":               user.Name,
			"preferred_currency": user.PreferredCurrency,
			"status":             user.Status,
			"created_at":         user.CreatedAt,
		},
		Token: token,
	})
}

// Login handles user login
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := decodeJSON(w, r, &req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.Email = normalizeEmail(req.Email)

	if req.Email == "" || req.Password == "" {
		h.writeError(w, http.StatusBadRequest, "email and password are required")
		return
	}

	user, err := h.userRepo.GetByEmail(req.Email)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			h.writeError(w, http.StatusUnauthorized, "invalid credentials")
			return
		}
		h.logger.Error("failed to get user", zap.Error(err))
		h.writeError(w, http.StatusInternalServerError, "login failed")
		return
	}

	if user.Status != models.UserStatusActive {
		h.writeError(w, http.StatusUnauthorized, "account is not active")
		return
	}

	if err := service.CheckPassword(req.Password, user.PasswordHash); err != nil {
		h.writeError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	token, err := h.jwtService.GenerateToken(user.ID, user.TenantID, user.Email)
	if err != nil {
		h.logger.Error("failed to generate token", zap.Error(err))
		h.writeError(w, http.StatusInternalServerError, "failed to generate token")
		return
	}

	h.logger.Info("user logged in", zap.String("user_id", user.ID), zap.String("email", user.Email))

	h.writeJSON(w, http.StatusOK, AuthResponse{
		User: map[string]interface{}{
			"id":                 user.ID,
			"tenant_id":          user.TenantID,
			"email":              user.Email,
			"name":               user.Name,
			"preferred_currency": user.PreferredCurrency,
			"status":             user.Status,
			"created_at":         user.CreatedAt,
		},
		Token: token,
	})
}

// Me returns the current user info
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	user, err := h.getCurrentUser(r)
	if err != nil {
		h.handleAuthError(w, err)
		return
	}

	h.writeJSON(w, http.StatusOK, map[string]interface{}{
		"id":                 user.ID,
		"tenant_id":          user.TenantID,
		"email":              user.Email,
		"name":               user.Name,
		"preferred_currency": user.PreferredCurrency,
		"status":             user.Status,
		"created_at":         user.CreatedAt,
	})
}

// UpdateProfile updates the current user's profile
func (h *Handler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	user, err := h.getCurrentUser(r)
	if err != nil {
		h.handleAuthError(w, err)
		return
	}

	var req UpdateProfileRequest
	if err := decodeJSON(w, r, &req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.Email = normalizeEmail(req.Email)
	req.Name = strings.TrimSpace(req.Name)
	req.PreferredCurrency = strings.ToUpper(strings.TrimSpace(req.PreferredCurrency))

	if req.Email == "" {
		h.writeError(w, http.StatusBadRequest, "email is required")
		return
	}
	if !isValidEmail(req.Email) {
		h.writeError(w, http.StatusBadRequest, "email is invalid")
		return
	}
	if len(req.Name) > 255 {
		h.writeError(w, http.StatusBadRequest, "name must be at most 255 characters")
		return
	}
	if req.PreferredCurrency == "" {
		req.PreferredCurrency = "HKD"
	}
	if !isValidCurrencyCode(req.PreferredCurrency) {
		h.writeError(w, http.StatusBadRequest, "preferred_currency must be a 3-letter uppercase code")
		return
	}

	// Check if email is already taken by another user
	if req.Email != user.Email {
		existingUser, err := h.userRepo.GetByEmail(req.Email)
		if err != nil && !errors.Is(err, repository.ErrUserNotFound) {
			h.logger.Error("failed to check email availability", zap.Error(err))
			h.writeError(w, http.StatusInternalServerError, "failed to update profile")
			return
		}
		if existingUser != nil && existingUser.ID != user.ID {
			h.writeError(w, http.StatusConflict, "email already in use")
			return
		}
	}

	// Update user
	user.Email = req.Email
	user.Name = req.Name
	user.PreferredCurrency = req.PreferredCurrency
	if err := h.userRepo.Update(user); err != nil {
		h.logger.Error("failed to update user", zap.Error(err))
		h.writeError(w, http.StatusInternalServerError, "failed to update profile")
		return
	}

	h.logger.Info("profile updated", zap.String("user_id", user.ID))

	h.writeJSON(w, http.StatusOK, map[string]interface{}{
		"id":                 user.ID,
		"tenant_id":          user.TenantID,
		"email":              user.Email,
		"name":               user.Name,
		"preferred_currency": user.PreferredCurrency,
		"status":             user.Status,
		"created_at":         user.CreatedAt,
	})
}

// ChangePassword changes the current user's password
func (h *Handler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	user, err := h.getCurrentUser(r)
	if err != nil {
		h.handleAuthError(w, err)
		return
	}

	var req ChangePasswordRequest
	if err := decodeJSON(w, r, &req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.CurrentPassword == "" || req.NewPassword == "" {
		h.writeError(w, http.StatusBadRequest, "current_password and new_password are required")
		return
	}

	// Validate new password strength
	if err := validatePassword(req.NewPassword); err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Verify current password
	if err := service.CheckPassword(req.CurrentPassword, user.PasswordHash); err != nil {
		h.writeError(w, http.StatusUnauthorized, "current password is incorrect")
		return
	}

	// Hash new password
	newPasswordHash, err := service.HashPassword(req.NewPassword, h.bcryptCost)
	if err != nil {
		h.logger.Error("failed to hash password", zap.Error(err))
		h.writeError(w, http.StatusInternalServerError, "failed to change password")
		return
	}

	// Update password
	user.PasswordHash = newPasswordHash
	if err := h.userRepo.Update(user); err != nil {
		h.logger.Error("failed to update password", zap.Error(err))
		h.writeError(w, http.StatusInternalServerError, "failed to change password")
		return
	}

	h.logger.Info("password changed", zap.String("user_id", user.ID))

	h.writeJSON(w, http.StatusOK, map[string]interface{}{
		"message": "password changed successfully",
	})
}

// ValidateToken validates a JWT token
func (h *Handler) ValidateToken(w http.ResponseWriter, r *http.Request) {
	var req TokenRequest
	if err := decodeJSON(w, r, &req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	claims, err := h.jwtService.ValidateToken(req.Token)
	if err != nil {
		h.writeJSON(w, http.StatusOK, map[string]interface{}{
			"valid": false,
			"error": err.Error(),
		})
		return
	}

	h.writeJSON(w, http.StatusOK, map[string]interface{}{
		"valid": true,
		"claims": map[string]string{
			"user_id":   claims.UserID,
			"tenant_id": claims.TenantID,
			"email":     claims.Email,
		},
	})
}

// Health returns service health status
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	h.writeJSON(w, http.StatusOK, map[string]string{
		"status": "healthy",
	})
}

// Helper functions
func decodeJSON(w http.ResponseWriter, r *http.Request, v interface{}) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBodyBytes)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(v); err != nil {
		return err
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return errors.New("request body must contain a single JSON object")
	}

	return nil
}

// getCurrentUser extracts and validates the token, returning the current user
func (h *Handler) getCurrentUser(r *http.Request) (*models.User, error) {
	token := extractToken(r)
	if token == "" {
		return nil, errors.New("no token provided")
	}

	claims, err := h.jwtService.ValidateToken(token)
	if err != nil {
		return nil, err
	}

	user, err := h.userRepo.GetByID(claims.UserID)
	if err != nil {
		return nil, err
	}

	return user, nil
}

// handleAuthError writes appropriate error response for authentication errors
func (h *Handler) handleAuthError(w http.ResponseWriter, err error) {
	if err.Error() == "no token provided" {
		h.writeError(w, http.StatusUnauthorized, "no token provided")
		return
	}
	if errors.Is(err, repository.ErrUserNotFound) {
		h.writeError(w, http.StatusNotFound, "user not found")
		return
	}
	h.logger.Error("auth error", zap.Error(err))
	h.writeError(w, http.StatusUnauthorized, "invalid token")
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
	h.writeJSON(w, status, ErrorResponse{Error: message})
}

func extractToken(r *http.Request) string {
	auth := r.Header.Get("Authorization")
	if len(auth) > 7 && auth[:7] == "Bearer " {
		return auth[7:]
	}
	return ""
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// validatePassword checks password strength
func validatePassword(password string) error {
	if len(password) < 8 {
		return errors.New("password must be at least 8 characters")
	}
	hasUpper := false
	hasLower := false
	hasDigit := false
	for _, ch := range password {
		if ch >= 'A' && ch <= 'Z' {
			hasUpper = true
		} else if ch >= 'a' && ch <= 'z' {
			hasLower = true
		} else if ch >= '0' && ch <= '9' {
			hasDigit = true
		}
	}
	if !hasUpper || !hasLower || !hasDigit {
		return errors.New("password must contain uppercase, lowercase, and digit")
	}
	return nil
}

var currencyCodeRegex = regexp.MustCompile(`^[A-Z]{3}$`)

func isValidCurrencyCode(code string) bool {
	return currencyCodeRegex.MatchString(code)
}

func isValidEmail(email string) bool {
	parsed, err := mail.ParseAddress(email)
	return err == nil && parsed.Address == email
}
