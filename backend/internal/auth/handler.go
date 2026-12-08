package auth

import (
	"errors"
	"net/http"
	"time"

	"github.com/amu-muha/stockpilot/internal/middleware"
	"github.com/amu-muha/stockpilot/internal/response"
	"github.com/google/uuid"
)

const refreshCookieName = "stockpilot_refresh_token"

// Handler exposes HTTP endpoints for authentication.
type Handler struct {
	svc        *Service
	isProd     bool
	refreshTTL time.Duration
}

// NewHandler creates an auth Handler.
func NewHandler(svc *Service, isProd bool, refreshTTL time.Duration) *Handler {
	return &Handler{svc: svc, isProd: isProd, refreshTTL: refreshTTL}
}

type registerRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type refreshRequest struct {
	RefreshToken string `json:"refreshToken"`
}

type updateProfileRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type changePasswordRequest struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}

// Register handles POST /api/v1/auth/register.
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request body")
		return
	}

	user, err := h.svc.Register(r.Context(), req.Name, req.Email, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Name, valid email, and password (min 8 chars) are required")
		case errors.Is(err, ErrDuplicateEmail):
			response.Error(w, http.StatusConflict, "EMAIL_EXISTS", "An account with this email already exists")
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to register user")
		}
		return
	}

	response.Created(w, "User registered successfully", user)
}

// Login handles POST /api/v1/auth/login.
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request body")
		return
	}

	res, err := h.svc.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidCredentials):
			response.Error(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid email or password")
		case errors.Is(err, ErrInactiveAccount):
			response.Error(w, http.StatusForbidden, "ACCOUNT_INACTIVE", "Account is deactivated")
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to authenticate")
		}
		return
	}

	h.setRefreshCookie(w, res.RefreshToken)
	response.OK(w, "Login successful", res)
}

// Refresh handles POST /api/v1/auth/refresh.
func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	rawToken := h.extractRefreshToken(r)
	res, err := h.svc.Refresh(r.Context(), rawToken)
	if err != nil {
		h.clearRefreshCookie(w)
		response.Error(w, http.StatusUnauthorized, "INVALID_REFRESH_TOKEN", "Invalid or expired refresh token")
		return
	}

	h.setRefreshCookie(w, res.RefreshToken)
	response.OK(w, "Token refreshed", res)
}

// Logout handles POST /api/v1/auth/logout.
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	rawToken := h.extractRefreshToken(r)
	_ = h.svc.Logout(r.Context(), rawToken)
	h.clearRefreshCookie(w)
	response.OK(w, "Logged out successfully", nil)
}

// Me handles GET /api/v1/auth/me.
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := currentUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}

	user, err := h.svc.Me(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusNotFound, "USER_NOT_FOUND", "User not found")
		return
	}
	response.OK(w, "Current user fetched", user)
}

// UpdateMe handles PATCH /api/v1/auth/me.
func (h *Handler) UpdateMe(w http.ResponseWriter, r *http.Request) {
	userID, ok := currentUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}

	var req updateProfileRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request body")
		return
	}

	user, err := h.svc.UpdateProfile(r.Context(), userID, req.Name, req.Email)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Valid name and email are required")
		case errors.Is(err, ErrDuplicateEmail):
			response.Error(w, http.StatusConflict, "EMAIL_EXISTS", "Email is already in use")
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to update profile")
		}
		return
	}
	response.OK(w, "Profile updated", user)
}

// ChangePassword handles POST /api/v1/auth/change-password.
func (h *Handler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	userID, ok := currentUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}

	var req changePasswordRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request body")
		return
	}

	err := h.svc.ChangePassword(r.Context(), userID, req.CurrentPassword, req.NewPassword)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "New password must be at least 8 characters")
		case errors.Is(err, ErrInvalidCredentials):
			response.Error(w, http.StatusUnauthorized, "INVALID_PASSWORD", "Current password is incorrect")
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to change password")
		}
		return
	}

	h.clearRefreshCookie(w)
	response.OK(w, "Password changed successfully", nil)
}

func (h *Handler) extractRefreshToken(r *http.Request) string {
	if c, err := r.Cookie(refreshCookieName); err == nil && c.Value != "" {
		return c.Value
	}
	var req refreshRequest
	if err := response.DecodeJSON(r, &req); err == nil && req.RefreshToken != "" {
		return req.RefreshToken
	}
	return ""
}

func (h *Handler) setRefreshCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookieName,
		Value:    token,
		Path:     "/api/v1/auth",
		HttpOnly: true,
		Secure:   h.isProd,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(h.refreshTTL.Seconds()),
	})
}

func (h *Handler) clearRefreshCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookieName,
		Value:    "",
		Path:     "/api/v1/auth",
		HttpOnly: true,
		Secure:   h.isProd,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

func currentUserID(r *http.Request) (uuid.UUID, bool) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		return uuid.Nil, false
	}
	id, err := uuid.Parse(claims.UserID)
	if err != nil {
		return uuid.Nil, false
	}
	return id, true
}
