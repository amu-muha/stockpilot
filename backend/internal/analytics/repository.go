package analytics

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Overview holds the main dashboard KPIs.
type Overview struct {
	TotalProducts       int     `json:"totalProducts"`
	TotalCategories     int     `json:"totalCategories"`
	TotalSuppliers      int     `json:"totalSuppliers"`
	TotalInventoryValue float64 `json:"totalInventoryValue"`
	LowStockProducts    int     `json:"lowStockProducts"`
	TodaySales          float64 `json:"todaySales"`
	MonthlySales        float64 `json:"monthlySales"`
}

// DailySalesPoint represents sales totals for a single day.
type DailySalesPoint struct {
	Date       string  `json:"date"`
	SaleCount  int     `json:"saleCount"`
	TotalSales float64 `json:"totalSales"`
}

// CategoryInventoryPoint represents inventory breakdown by category.
type CategoryInventoryPoint struct {
	CategoryName string  `json:"categoryName"`
	ProductCount int     `json:"productCount"`
	TotalUnits   int     `json:"totalUnits"`
	TotalValue   float64 `json:"totalValue"`
}

// TopProduct represents a best-selling product.
type TopProduct struct {
	ProductID  uuid.UUID `json:"productId"`
	Name       string    `json:"name"`
	SKU        string    `json:"sku"`
	UnitsSold  int       `json:"unitsSold"`
	TotalSales float64   `json:"totalSales"`
}

// StockAlert represents a low-stock or out-of-stock product alert.
type StockAlert struct {
	ProductID    uuid.UUID `json:"productId"`
	Name         string    `json:"name"`
	SKU          string    `json:"sku"`
	Quantity     int       `json:"quantity"`
	ReorderLevel int       `json:"reorderLevel"`
	Status       string    `json:"status"`
}

// Repository runs analytical PostgreSQL queries.
type Repository struct {
	pool *pgxpool.Pool
}

// NewRepository creates an analytics Repository.
func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Overview(ctx context.Context) (*Overview, error) {
	const q = `
		SELECT
			(SELECT COUNT(*)::int FROM products WHERE is_active = TRUE),
			(SELECT COUNT(*)::int FROM categories),
			(SELECT COUNT(*)::int FROM suppliers WHERE is_active = TRUE),
			(SELECT COALESCE(SUM(quantity * cost_price), 0)::float8 FROM products WHERE is_active = TRUE),
			(SELECT COUNT(*)::int FROM products WHERE is_active = TRUE AND quantity <= reorder_level),
			(SELECT COALESCE(SUM(total_amount), 0)::float8 FROM sales WHERE status = 'COMPLETED' AND created_at >= date_trunc('day', NOW())),
			(SELECT COALESCE(SUM(total_amount), 0)::float8 FROM sales WHERE status = 'COMPLETED' AND created_at >= date_trunc('month', NOW()))`

	var o Overview
	err := r.pool.QueryRow(ctx, q).Scan(
		&o.TotalProducts,
		&o.TotalCategories,
		&o.TotalSuppliers,
		&o.TotalInventoryValue,
		&o.LowStockProducts,
		&o.TodaySales,
		&o.MonthlySales,
	)
	return &o, err
}

func (r *Repository) SalesByRange(ctx context.Context, from, to time.Time) ([]DailySalesPoint, error) {
	const q = `
		SELECT to_char(created_at::date, 'YYYY-MM-DD') AS day,
		       COUNT(*)::int AS sale_count,
		       COALESCE(SUM(total_amount), 0)::float8 AS total_sales
		FROM sales
		WHERE status = 'COMPLETED' AND created_at >= $1 AND created_at < $2
		GROUP BY created_at::date
		ORDER BY created_at::date ASC`

	rows, err := r.pool.Query(ctx, q, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	points := make([]DailySalesPoint, 0)
	for rows.Next() {
		var p DailySalesPoint
		if err := rows.Scan(&p.Date, &p.SaleCount, &p.TotalSales); err != nil {
			return nil, err
		}
		points = append(points, p)
	}
	return points, rows.Err()
}

func (r *Repository) InventoryByCategory(ctx context.Context) ([]CategoryInventoryPoint, error) {
	const q = `
		SELECT COALESCE(c.name, 'Uncategorized') AS category_name,
		       COUNT(p.id)::int AS product_count,
		       COALESCE(SUM(p.quantity), 0)::int AS total_units,
		       COALESCE(SUM(p.quantity * p.cost_price), 0)::float8 AS total_value
		FROM products p
		LEFT JOIN categories c ON c.id = p.category_id
		WHERE p.is_active = TRUE
		GROUP BY COALESCE(c.name, 'Uncategorized')
		ORDER BY total_value DESC`

	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]CategoryInventoryPoint, 0)
	for rows.Next() {
		var it CategoryInventoryPoint
		if err := rows.Scan(&it.CategoryName, &it.ProductCount, &it.TotalUnits, &it.TotalValue); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

func (r *Repository) TopProducts(ctx context.Context, limit int) ([]TopProduct, error) {
	if limit <= 0 || limit > 50 {
		limit = 10
	}
	const q = `
		SELECT p.id, p.name, p.sku, SUM(si.quantity)::int AS units_sold, SUM(si.subtotal)::float8 AS total_sales
		FROM sale_items si
		JOIN sales s ON s.id = si.sale_id
		JOIN products p ON p.id = si.product_id
		WHERE s.status = 'COMPLETED'
		GROUP BY p.id, p.name, p.sku
		ORDER BY units_sold DESC
		LIMIT $1`

	rows, err := r.pool.Query(ctx, q, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]TopProduct, 0)
	for rows.Next() {
		var it TopProduct
		if err := rows.Scan(&it.ProductID, &it.Name, &it.SKU, &it.UnitsSold, &it.TotalSales); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

func (r *Repository) StockAlerts(ctx context.Context) ([]StockAlert, error) {
	const q = `
		SELECT id, name, sku, quantity, reorder_level,
		       CASE WHEN quantity = 0 THEN 'OUT_OF_STOCK' ELSE 'LOW_STOCK' END AS status
		FROM products
		WHERE is_active = TRUE AND quantity <= reorder_level
		ORDER BY quantity ASC, (reorder_level - quantity) DESC`

	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]StockAlert, 0)
	for rows.Next() {
		var it StockAlert
		if err := rows.Scan(&it.ProductID, &it.Name, &it.SKU, &it.Quantity, &it.ReorderLevel, &it.Status); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, rows.Err()
}
