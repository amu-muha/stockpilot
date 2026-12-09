package inventory

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/amu-muha/stockpilot/internal/middleware"
	"github.com/amu-muha/stockpilot/internal/response"
	"github.com/google/uuid"
)

// Handler exposes HTTP endpoints for inventory management.
type Handler struct {
	svc *Service
}

// NewHandler creates an inventory Handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

type stockDeltaRequest struct {
	ProductID string `json:"productId"`
	Quantity  int    `json:"quantity"`
	Note      string `json:"note"`
}

type adjustmentRequest struct {
	ProductID   string `json:"productId"`
	NewQuantity int    `json:"newQuantity"`
	Reason      string `json:"reason"`
}

func (h *Handler) StockIn(w http.ResponseWriter, r *http.Request) {
	h.handleDelta(w, r, "Stock added", h.svc.StockIn)
}

func (h *Handler) StockOut(w http.ResponseWriter, r *http.Request) {
	h.handleDelta(w, r, "Stock removed", h.svc.StockOut)
}

func (h *Handler) Return(w http.ResponseWriter, r *http.Request) {
	h.handleDelta(w, r, "Return recorded", h.svc.Return)
}

func (h *Handler) handleDelta(
	w http.ResponseWriter,
	r *http.Request,
	successMsg string,
	fn func(ctx context.Context, productID, userID uuid.UUID, qty int, note string) (*StockResult, error),
) {
	userID, ok := currentUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}

	var req stockDeltaRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request body")
		return
	}

	productID, err := uuid.Parse(req.ProductID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_PRODUCT_ID", "Invalid productId")
		return
	}

	res, err := fn(r.Context(), productID, userID, req.Quantity, req.Note)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Quantity must be greater than zero")
		case errors.Is(err, ErrProductNotFound):
			response.Error(w, http.StatusNotFound, "PRODUCT_NOT_FOUND", "Product not found")
		case errors.Is(err, ErrInsufficientStock):
			response.Error(w, http.StatusUnprocessableEntity, "INSUFFICIENT_STOCK", "Insufficient stock available")
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to update stock")
		}
		return
	}
	response.OK(w, successMsg, res)
}

func (h *Handler) Adjust(w http.ResponseWriter, r *http.Request) {
	userID, ok := currentUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}

	var req adjustmentRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request body")
		return
	}

	productID, err := uuid.Parse(req.ProductID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_PRODUCT_ID", "Invalid productId")
		return
	}

	res, err := h.svc.Adjust(r.Context(), productID, userID, req.NewQuantity, req.Reason)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Non-negative newQuantity and reason are required")
		case errors.Is(err, ErrProductNotFound):
			response.Error(w, http.StatusNotFound, "PRODUCT_NOT_FOUND", "Product not found")
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to adjust inventory")
		}
		return
	}
	response.OK(w, "Inventory adjusted", res)
}

func (h *Handler) ListMovements(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	items, err := h.svc.ListMovements(r.Context(), q.Get("productId"), q.Get("movementType"), limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list stock movements")
		return
	}
	response.OK(w, "Stock movements fetched", items)
}

func (h *Handler) Summary(w http.ResponseWriter, r *http.Request) {
	summary, err := h.svc.Summary(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to fetch inventory summary")
		return
	}
	response.OK(w, "Inventory summary fetched", summary)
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
