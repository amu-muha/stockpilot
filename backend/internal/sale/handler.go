package sale

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/amu-muha/stockpilot/internal/middleware"
	"github.com/amu-muha/stockpilot/internal/response"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// Handler exposes HTTP endpoints for sales management.
type Handler struct {
	svc *Service
}

// NewHandler creates a sale Handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

type createSaleRequest struct {
	Items []struct {
		ProductID string `json:"productId"`
		Quantity  int    `json:"quantity"`
	} `json:"items"`
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid user context")
		return
	}

	var req createSaleRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request body")
		return
	}

	items := make([]CheckoutItem, 0, len(req.Items))
	for _, it := range req.Items {
		pid, err := uuid.Parse(it.ProductID)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "INVALID_PRODUCT_ID", "Invalid productId in items")
			return
		}
		items = append(items, CheckoutItem{ProductID: pid, Quantity: it.Quantity})
	}

	sale, err := h.svc.Create(r.Context(), userID, items)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "At least one item with positive quantity is required")
		case errors.Is(err, ErrProductNotFound):
			response.Error(w, http.StatusNotFound, "PRODUCT_NOT_FOUND", "One or more products were not found")
		case errors.Is(err, ErrInsufficientStock):
			response.Error(w, http.StatusUnprocessableEntity, "INSUFFICIENT_STOCK", err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to complete sale")
		}
		return
	}
	response.Created(w, "Sale completed successfully", sale)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	sales, err := h.svc.List(r.Context(), limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list sales")
		return
	}
	response.OK(w, "Sales fetched", sales)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid user context")
		return
	}
	saleID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "Invalid sale ID")
		return
	}

	s, err := h.svc.GetByID(r.Context(), saleID, userID, claims.Role)
	if err != nil {
		switch {
		case errors.Is(err, ErrNotFound):
			response.Error(w, http.StatusNotFound, "SALE_NOT_FOUND", "Sale not found")
		case errors.Is(err, ErrForbidden):
			response.Error(w, http.StatusForbidden, "FORBIDDEN", "You can only view your own sales")
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to fetch sale")
		}
		return
	}
	response.OK(w, "Sale fetched", s)
}

func (h *Handler) GetItems(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid user context")
		return
	}
	saleID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "Invalid sale ID")
		return
	}

	items, err := h.svc.GetItems(r.Context(), saleID, userID, claims.Role)
	if err != nil {
		switch {
		case errors.Is(err, ErrNotFound):
			response.Error(w, http.StatusNotFound, "SALE_NOT_FOUND", "Sale not found")
		case errors.Is(err, ErrForbidden):
			response.Error(w, http.StatusForbidden, "FORBIDDEN", "You can only view your own sales")
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to fetch sale items")
		}
		return
	}
	response.OK(w, "Sale items fetched", items)
}

func (h *Handler) Cancel(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid user context")
		return
	}
	saleID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "Invalid sale ID")
		return
	}

	s, err := h.svc.Cancel(r.Context(), saleID, userID)
	if err != nil {
		switch {
		case errors.Is(err, ErrNotFound):
			response.Error(w, http.StatusNotFound, "SALE_NOT_FOUND", "Sale not found")
		case errors.Is(err, ErrAlreadyCancelled):
			response.Error(w, http.StatusConflict, "SALE_ALREADY_CANCELLED", "Sale is already cancelled")
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to cancel sale")
		}
		return
	}
	response.OK(w, "Sale cancelled and stock restored", s)
}
