package user

import (
	"errors"
	"net/http"

	"github.com/amu-muha/stockpilot/internal/response"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// Handler exposes HTTP endpoints for user management.
type Handler struct {
	svc *Service
}

// NewHandler creates a user Handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

type createUserRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

type updateUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type updateRoleRequest struct {
	Role string `json:"role"`
}

type updateStatusRequest struct {
	IsActive bool `json:"isActive"`
}

// List handles GET /api/v1/users.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	users, err := h.svc.List(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list users")
		return
	}
	response.OK(w, "Users fetched", users)
}

// Get handles GET /api/v1/users/{id}.
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "Invalid user ID")
		return
	}
	u, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "USER_NOT_FOUND", "User not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to fetch user")
		return
	}
	response.OK(w, "User fetched", u)
}

// Create handles POST /api/v1/users.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req createUserRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request body")
		return
	}
	u, err := h.svc.Create(r.Context(), req.Name, req.Email, req.Password, req.Role)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Valid name, email, password (min 8 chars), and role (ADMIN, MANAGER, STAFF) are required")
		case errors.Is(err, ErrDuplicateEmail):
			response.Error(w, http.StatusConflict, "EMAIL_EXISTS", "An account with this email already exists")
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to create user")
		}
		return
	}
	response.Created(w, "User created successfully", u)
}

// Update handles PATCH /api/v1/users/{id}.
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "Invalid user ID")
		return
	}
	var req updateUserRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request body")
		return
	}
	u, err := h.svc.Update(r.Context(), id, req.Name, req.Email)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Valid name and email are required")
		case errors.Is(err, ErrNotFound):
			response.Error(w, http.StatusNotFound, "USER_NOT_FOUND", "User not found")
		case errors.Is(err, ErrDuplicateEmail):
			response.Error(w, http.StatusConflict, "EMAIL_EXISTS", "Email is already in use")
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to update user")
		}
		return
	}
	response.OK(w, "User updated", u)
}

// UpdateRole handles PATCH /api/v1/users/{id}/role.
func (h *Handler) UpdateRole(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "Invalid user ID")
		return
	}
	var req updateRoleRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request body")
		return
	}
	u, err := h.svc.UpdateRole(r.Context(), id, req.Role)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Role must be ADMIN, MANAGER, or STAFF")
		case errors.Is(err, ErrNotFound):
			response.Error(w, http.StatusNotFound, "USER_NOT_FOUND", "User not found")
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to update role")
		}
		return
	}
	response.OK(w, "User role updated", u)
}

// UpdateStatus handles PATCH /api/v1/users/{id}/status.
func (h *Handler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "Invalid user ID")
		return
	}
	var req updateStatusRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request body")
		return
	}
	u, err := h.svc.UpdateStatus(r.Context(), id, req.IsActive)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "USER_NOT_FOUND", "User not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to update user status")
		return
	}
	response.OK(w, "User status updated", u)
}

// Delete handles DELETE /api/v1/users/{id}.
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "Invalid user ID")
		return
	}
	deactivated, err := h.svc.Delete(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "USER_NOT_FOUND", "User not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to remove user")
		return
	}
	msg := "User deleted"
	if deactivated {
		msg = "User deactivated because they have historical records"
	}
	response.OK(w, msg, map[string]bool{"deactivated": deactivated})
}
