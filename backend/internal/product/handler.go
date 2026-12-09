package product

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/amu-muha/stockpilot/internal/middleware"
	"github.com/amu-muha/stockpilot/internal/response"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// Handler exposes HTTP endpoints for product management.
type Handler struct {
	svc *Service
}

// NewHandler creates a product Handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

type createProductRequest struct {
	Name         string  `json:"name"`
	SKU          string  `json:"sku"`
	Description  string  `json:"description"`
	Price        float64 `json:"price"`
	CostPrice    float64 `json:"costPrice"`
	Quantity     int     `json:"quantity"`
	ReorderLevel int     `json:"reorderLevel"`
	CategoryID   *string `json:"categoryId"`
	SupplierID   *string `json:"supplierId"`
}

type updateProductRequest struct {
	Name         string  `json:"name"`
	Description  string  `json:"description"`
	Price        float64 `json:"price"`
	CostPrice    float64 `json:"costPrice"`
	ReorderLevel int     `json:"reorderLevel"`
	CategoryID   *string `json:"categoryId"`
	SupplierID   *string `json:"supplierId"`
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	limit, _ := strconv.Atoi(q.Get("limit"))

	res, err := h.svc.List(r.Context(), ListParams{
		Page:       page,
		Limit:      limit,
		Search:     q.Get("search"),
		CategoryID: q.Get("categoryId"),
		SortBy:     q.Get("sortBy"),
		Order:      q.Get("order"),
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list products")
		return
	}
	response.OK(w, "Products fetched", map[string]any{
		"data": res.Items,
		"pagination": response.Pagination{
			Page:       res.Page,
			Limit:      res.Limit,
			Total:      res.Total,
			TotalPages: res.TotalPages,
		},
	})
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "Invalid product ID")
		return
	}
	prod, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "PRODUCT_NOT_FOUND", "Product not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to fetch product")
		return
	}
	response.OK(w, "Product fetched", prod)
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

	var req createProductRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request body")
		return
	}

	catID, err := parseOptionalUUID(req.CategoryID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_CATEGORY_ID", "Invalid categoryId")
		return
	}
	supID, err := parseOptionalUUID(req.SupplierID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_SUPPLIER_ID", "Invalid supplierId")
		return
	}

	prod, err := h.svc.Create(r.Context(), userID, req.Name, req.SKU, req.Description, req.Price, req.CostPrice, req.Quantity, req.ReorderLevel, catID, supID)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Name, SKU, and non-negative prices/quantities are required")
		case errors.Is(err, ErrDuplicateSKU):
			response.Error(w, http.StatusConflict, "DUPLICATE_SKU", "A product with this SKU already exists")
		case errors.Is(err, ErrInvalidRef):
			response.Error(w, http.StatusUnprocessableEntity, "INVALID_REFERENCE", "Category or supplier does not exist")
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to create product")
		}
		return
	}
	response.Created(w, "Product created successfully", prod)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "Invalid product ID")
		return
	}

	var req updateProductRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request body")
		return
	}

	catID, err := parseOptionalUUID(req.CategoryID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_CATEGORY_ID", "Invalid categoryId")
		return
	}
	supID, err := parseOptionalUUID(req.SupplierID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_SUPPLIER_ID", "Invalid supplierId")
		return
	}

	prod, err := h.svc.Update(r.Context(), id, req.Name, req.Description, req.Price, req.CostPrice, req.ReorderLevel, catID, supID)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Name and non-negative prices/reorder level are required")
		case errors.Is(err, ErrNotFound):
			response.Error(w, http.StatusNotFound, "PRODUCT_NOT_FOUND", "Product not found")
		case errors.Is(err, ErrInvalidRef):
			response.Error(w, http.StatusUnprocessableEntity, "INVALID_REFERENCE", "Category or supplier does not exist")
		default:
			response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to update product")
		}
		return
	}
	response.OK(w, "Product updated", prod)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "Invalid product ID")
		return
	}
	if err := h.svc.Delete(r.Context(), id); err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "PRODUCT_NOT_FOUND", "Product not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to delete product")
		return
	}
	response.OK(w, "Product deactivated", nil)
}

func (h *Handler) LowStock(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.ListLowStock(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to fetch low-stock products")
		return
	}
	response.OK(w, "Low-stock products fetched", items)
}

func (h *Handler) Movements(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "Invalid product ID")
		return
	}
	items, err := h.svc.ListMovements(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "PRODUCT_NOT_FOUND", "Product not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to fetch product movements")
		return
	}
	response.OK(w, "Product movements fetched", items)
}

func (h *Handler) SalesHistory(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "Invalid product ID")
		return
	}
	items, err := h.svc.ListSalesHistory(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "PRODUCT_NOT_FOUND", "Product not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to fetch product sales history")
		return
	}
	response.OK(w, "Product sales history fetched", items)
}

func parseOptionalUUID(raw *string) (*uuid.UUID, error) {
	if raw == nil || *raw == "" {
		return nil, nil
	}
	id, err := uuid.Parse(*raw)
	if err != nil {
		return nil, err
	}
	return &id, nil
}
