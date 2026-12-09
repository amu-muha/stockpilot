package supplier

import (
	"errors"
	"net/http"

	"github.com/amu-muha/stockpilot/internal/response"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// Handler exposes HTTP endpoints for supplier management.
type Handler struct {
	svc *Service
}

// NewHandler creates a supplier Handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

type supplierRequest struct {
	Name          string `json:"name"`
	Email         string `json:"email"`
	Phone         string `json:"phone"`
	Address       string `json:"address"`
	ContactPerson string `json:"contactPerson"`
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	includeInactive := r.URL.Query().Get("includeInactive") == "true"
	items, err := h.svc.List(r.Context(), includeInactive)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list suppliers")
		return
	}
	response.OK(w, "Suppliers fetched", items)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "Invalid supplier ID")
		return
	}
	s, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "SUPPLIER_NOT_FOUND", "Supplier not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to fetch supplier")
		return
	}
	response.OK(w, "Supplier fetched", s)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req supplierRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request body")
		return
	}
	s, err := h.svc.Create(r.Context(), req.Name, req.Email, req.Phone, req.Address, req.ContactPerson)
	if err != nil {
		if errors.Is(err, ErrInvalidInput) {
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Supplier name is required")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to create supplier")
		return
	}
	response.Created(w, "Supplier created successfully", s)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "Invalid supplier ID")
		return
	}
	var req supplierRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request body")
		return
	}
	s, err := h.svc.Update(r.Context(), id, req.Name, req.Email, req.Phone, req.Address, req.ContactPerson)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Supplier name is required")
		case errors.Is(err, ErrNotFound):
			response.Error(w, http.StatusNotFound, "SUPPLIER_NOT_FOUND", "Supplier not found")
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to update supplier")
		}
		return
	}
	response.OK(w, "Supplier updated", s)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "Invalid supplier ID")
		return
	}
	if err := h.svc.Deactivate(r.Context(), id); err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "SUPPLIER_NOT_FOUND", "Supplier not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to deactivate supplier")
		return
	}
	response.OK(w, "Supplier deactivated", nil)
}
