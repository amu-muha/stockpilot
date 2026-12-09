package analytics

import (
	"net/http"
	"strconv"
	"time"

	"github.com/amu-muha/stockpilot/internal/response"
)

// Handler exposes HTTP endpoints for dashboard & business analytics.
type Handler struct {
	svc *Service
}

// NewHandler creates an analytics Handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Overview(w http.ResponseWriter, r *http.Request) {
	ov, err := h.svc.Overview(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load analytics overview")
		return
	}
	response.OK(w, "Analytics overview fetched", ov)
}

func (h *Handler) Sales(w http.ResponseWriter, r *http.Request) {
	now := time.Now().UTC()
	from := now.AddDate(0, 0, -30)
	to := now.AddDate(0, 0, 1)

	if rawFrom := r.URL.Query().Get("from"); rawFrom != "" {
		if parsed, err := time.Parse("2006-01-02", rawFrom); err == nil {
			from = parsed
		}
	}
	if rawTo := r.URL.Query().Get("to"); rawTo != "" {
		if parsed, err := time.Parse("2006-01-02", rawTo); err == nil {
			to = parsed.AddDate(0, 0, 1)
		}
	}

	points, err := h.svc.SalesByRange(r.Context(), from, to)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load sales analytics")
		return
	}
	response.OK(w, "Sales analytics fetched", points)
}

func (h *Handler) Inventory(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.InventoryByCategory(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load inventory analytics")
		return
	}
	response.OK(w, "Inventory analytics fetched", items)
}

func (h *Handler) TopProducts(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := h.svc.TopProducts(r.Context(), limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load top products")
		return
	}
	response.OK(w, "Top products fetched", items)
}

func (h *Handler) StockAlerts(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.StockAlerts(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to load stock alerts")
		return
	}
	response.OK(w, "Stock alerts fetched", items)
}
