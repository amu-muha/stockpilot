package category

import (
	"errors"
	"net/http"

	"github.com/amu-muha/stockpilot/internal/response"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// Handler exposes HTTP endpoints for category management.
type Handler struct {
	svc *Service
}

// NewHandler creates a category Handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

type categoryRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.List(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list categories")
		return
	}
	response.OK(w, "Categories fetched", items)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "Invalid category ID")
		return
	}
	c, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "CATEGORY_NOT_FOUND", "Category not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to fetch category")
		return
	}
	response.OK(w, "Category fetched", c)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req categoryRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request body")
		return
	}
	c, err := h.svc.Create(r.Context(), req.Name, req.Description)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Category name is required")
		case errors.Is(err, ErrDuplicateName):
			response.Error(w, http.StatusConflict, "CATEGORY_EXISTS", "A category with this name already exists")
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to create category")
		}
		return
	}
	response.Created(w, "Category created successfully", c)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "Invalid category ID")
		return
	}
	var req categoryRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request body")
		return
	}
	c, err := h.svc.Update(r.Context(), id, req.Name, req.Description)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Category name is required")
		case errors.Is(err, ErrNotFound):
			response.Error(w, http.StatusNotFound, "CATEGORY_NOT_FOUND", "Category not found")
		case errors.Is(err, ErrDuplicateName):
			response.Error(w, http.StatusConflict, "CATEGORY_EXISTS", "A category with this name already exists")
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to update category")
		}
		return
	}
	response.OK(w, "Category updated", c)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "Invalid category ID")
		return
	}
	if err := h.svc.Delete(r.Context(), id); err != nil {
		switch {
		case errors.Is(err, ErrNotFound):
			response.Error(w, http.StatusNotFound, "CATEGORY_NOT_FOUND", "Category not found")
		case errors.Is(err, ErrCategoryHasProducts):
			response.Error(w, http.StatusConflict, "CATEGORY_IN_USE", "Cannot delete category while products are assigned to it")
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to delete category")
		}
		return
	}
	response.OK(w, "Category deleted", nil)
}
