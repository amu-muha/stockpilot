package product

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound     = errors.New("product not found")
	ErrDuplicateSKU = errors.New("product SKU already exists")
	ErrInvalidRef   = errors.New("invalid category or supplier reference")
)

// Product represents a catalogue item.
type Product struct {
	ID           uuid.UUID  `json:"id"`
	Name         string     `json:"name"`
	SKU          string     `json:"sku"`
	Description  string     `json:"description"`
	Price        float64    `json:"price"`
	CostPrice    float64    `json:"costPrice"`
	Quantity     int        `json:"quantity"`
	ReorderLevel int        `json:"reorderLevel"`
	CategoryID   *uuid.UUID `json:"categoryId,omitempty"`
	CategoryName string     `json:"categoryName,omitempty"`
	SupplierID   *uuid.UUID `json:"supplierId,omitempty"`
	SupplierName string     `json:"supplierName,omitempty"`
	IsActive     bool       `json:"isActive"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    time.Time  `json:"updatedAt"`
}

// ListParams holds pagination, filtering, and sorting parameters.
type ListParams struct {
	Page       int
	Limit      int
	Search     string
	CategoryID string
	SortBy     string
	Order      string
}

// MovementItem represents a stock movement for a product.
type MovementItem struct {
	ID           uuid.UUID  `json:"id"`
	ProductID    uuid.UUID  `json:"productId"`
	UserID       uuid.UUID  `json:"userId"`
	UserName     string     `json:"userName"`
	MovementType string     `json:"movementType"`
	Quantity     int        `json:"quantity"`
	ReferenceID  *uuid.UUID `json:"referenceId,omitempty"`
	Note         string     `json:"note"`
	CreatedAt    time.Time  `json:"createdAt"`
}

// SaleHistoryItem represents a sale line item for a product.
type SaleHistoryItem struct {
	SaleID    uuid.UUID `json:"saleId"`
	Status    string    `json:"status"`
	Quantity  int       `json:"quantity"`
	UnitPrice float64   `json:"unitPrice"`
	Subtotal  float64   `json:"subtotal"`
	Cashier   string    `json:"cashier"`
	CreatedAt time.Time `json:"createdAt"`
}

// Repository manages PostgreSQL persistence for products.
type Repository struct {
	pool *pgxpool.Pool
}

// NewRepository creates a product Repository.
func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) List(ctx context.Context, p ListParams) ([]Product, int64, error) {
	where := []string{"p.is_active = TRUE"}
	args := make([]any, 0, 4)

	if s := strings.TrimSpace(p.Search); s != "" {
		args = append(args, "%"+s+"%")
		idx := len(args)
		where = append(where, fmt.Sprintf("(p.name ILIKE $%d OR p.sku ILIKE $%d)", idx, idx))
	}
	if p.CategoryID != "" {
		if catID, err := uuid.Parse(p.CategoryID); err == nil {
			args = append(args, catID)
			where = append(where, fmt.Sprintf("p.category_id = $%d", len(args)))
		}
	}

	whereClause := "WHERE " + strings.Join(where, " AND ")

	var total int64
	countQ := "SELECT COUNT(*) FROM products p " + whereClause
	if err := r.pool.QueryRow(ctx, countQ, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	sortCol := "p.created_at"
	switch p.SortBy {
	case "name":
		sortCol = "p.name"
	case "price":
		sortCol = "p.price"
	case "quantity":
		sortCol = "p.quantity"
	}
	sortDir := "DESC"
	if strings.EqualFold(p.Order, "asc") {
		sortDir = "ASC"
	}

	offset := (p.Page - 1) * p.Limit
	args = append(args, p.Limit, offset)
	limitIdx := len(args) - 1
	offsetIdx := len(args)

	q := fmt.Sprintf(`
		SELECT p.id, p.name, p.sku, p.description, p.price::float8, p.cost_price::float8,
		       p.quantity, p.reorder_level, p.category_id, COALESCE(c.name, ''),
		       p.supplier_id, COALESCE(s.name, ''), p.is_active, p.created_at, p.updated_at
		FROM products p
		LEFT JOIN categories c ON c.id = p.category_id
		LEFT JOIN suppliers s ON s.id = p.supplier_id
		%s
		ORDER BY %s %s
		LIMIT $%d OFFSET $%d`, whereClause, sortCol, sortDir, limitIdx, offsetIdx)

	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]Product, 0)
	for rows.Next() {
		var prod Product
		if err := rows.Scan(
			&prod.ID, &prod.Name, &prod.SKU, &prod.Description, &prod.Price, &prod.CostPrice,
			&prod.Quantity, &prod.ReorderLevel, &prod.CategoryID, &prod.CategoryName,
			&prod.SupplierID, &prod.SupplierName, &prod.IsActive, &prod.CreatedAt, &prod.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, prod)
	}
	return items, total, rows.Err()
}

func (r *Repository) GetByID(ctx context.Context, id uuid.UUID) (*Product, error) {
	const q = `
		SELECT p.id, p.name, p.sku, p.description, p.price::float8, p.cost_price::float8,
		       p.quantity, p.reorder_level, p.category_id, COALESCE(c.name, ''),
		       p.supplier_id, COALESCE(s.name, ''), p.is_active, p.created_at, p.updated_at
		FROM products p
		LEFT JOIN categories c ON c.id = p.category_id
		LEFT JOIN suppliers s ON s.id = p.supplier_id
		WHERE p.id = $1`

	var prod Product
	err := r.pool.QueryRow(ctx, q, id).Scan(
		&prod.ID, &prod.Name, &prod.SKU, &prod.Description, &prod.Price, &prod.CostPrice,
		&prod.Quantity, &prod.ReorderLevel, &prod.CategoryID, &prod.CategoryName,
		&prod.SupplierID, &prod.SupplierName, &prod.IsActive, &prod.CreatedAt, &prod.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &prod, err
}

// Create inserts a product and, if openingQty > 0, records an initial STOCK_IN movement in the same transaction.
func (r *Repository) Create(ctx context.Context, userID uuid.UUID, name, sku, desc string, price, costPrice float64, openingQty, reorderLevel int, categoryID, supplierID *uuid.UUID) (*Product, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	const insertProductQ = `
		INSERT INTO products (name, sku, description, price, cost_price, quantity, reorder_level, category_id, supplier_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id`

	var id uuid.UUID
	err = tx.QueryRow(ctx, insertProductQ, name, sku, desc, price, costPrice, openingQty, reorderLevel, categoryID, supplierID).Scan(&id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "23505":
				return nil, ErrDuplicateSKU
			case "23503":
				return nil, ErrInvalidRef
			}
		}
		return nil, err
	}

	if openingQty > 0 {
		const insertMoveQ = `
			INSERT INTO stock_movements (product_id, user_id, movement_type, quantity, note)
			VALUES ($1, $2, 'STOCK_IN', $3, 'Opening stock')`
		if _, err := tx.Exec(ctx, insertMoveQ, id, userID, openingQty); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return r.GetByID(ctx, id)
}

func (r *Repository) Update(ctx context.Context, id uuid.UUID, name, desc string, price, costPrice float64, reorderLevel int, categoryID, supplierID *uuid.UUID) (*Product, error) {
	const q = `
		UPDATE products
		SET name = $2, description = $3, price = $4, cost_price = $5,
		    reorder_level = $6, category_id = $7, supplier_id = $8, updated_at = NOW()
		WHERE id = $1 AND is_active = TRUE
		RETURNING id`

	var updatedID uuid.UUID
	err := r.pool.QueryRow(ctx, q, id, name, desc, price, costPrice, reorderLevel, categoryID, supplierID).Scan(&updatedID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return nil, ErrInvalidRef
		}
		return nil, err
	}
	return r.GetByID(ctx, updatedID)
}

func (r *Repository) Deactivate(ctx context.Context, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, `UPDATE products SET is_active = FALSE, updated_at = NOW() WHERE id = $1 AND is_active = TRUE`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) ListLowStock(ctx context.Context) ([]Product, error) {
	const q = `
		SELECT p.id, p.name, p.sku, p.description, p.price::float8, p.cost_price::float8,
		       p.quantity, p.reorder_level, p.category_id, COALESCE(c.name, ''),
		       p.supplier_id, COALESCE(s.name, ''), p.is_active, p.created_at, p.updated_at
		FROM products p
		LEFT JOIN categories c ON c.id = p.category_id
		LEFT JOIN suppliers s ON s.id = p.supplier_id
		WHERE p.is_active = TRUE AND p.quantity <= p.reorder_level
		ORDER BY (p.reorder_level - p.quantity) DESC, p.name ASC`

	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]Product, 0)
	for rows.Next() {
		var prod Product
		if err := rows.Scan(
			&prod.ID, &prod.Name, &prod.SKU, &prod.Description, &prod.Price, &prod.CostPrice,
			&prod.Quantity, &prod.ReorderLevel, &prod.CategoryID, &prod.CategoryName,
			&prod.SupplierID, &prod.SupplierName, &prod.IsActive, &prod.CreatedAt, &prod.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, prod)
	}
	return items, rows.Err()
}

func (r *Repository) ListMovements(ctx context.Context, productID uuid.UUID) ([]MovementItem, error) {
	const q = `
		SELECT sm.id, sm.product_id, sm.user_id, u.name, sm.movement_type, sm.quantity, sm.reference_id, sm.note, sm.created_at
		FROM stock_movements sm
		JOIN users u ON u.id = sm.user_id
		WHERE sm.product_id = $1
		ORDER BY sm.created_at DESC
		LIMIT 100`

	rows, err := r.pool.Query(ctx, q, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]MovementItem, 0)
	for rows.Next() {
		var m MovementItem
		if err := rows.Scan(&m.ID, &m.ProductID, &m.UserID, &m.UserName, &m.MovementType, &m.Quantity, &m.ReferenceID, &m.Note, &m.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, m)
	}
	return items, rows.Err()
}

func (r *Repository) ListSalesHistory(ctx context.Context, productID uuid.UUID) ([]SaleHistoryItem, error) {
	const q = `
		SELECT s.id, s.status, si.quantity, si.unit_price::float8, si.subtotal::float8, u.name, s.created_at
		FROM sale_items si
		JOIN sales s ON s.id = si.sale_id
		JOIN users u ON u.id = s.user_id
		WHERE si.product_id = $1
		ORDER BY s.created_at DESC
		LIMIT 100`

	rows, err := r.pool.Query(ctx, q, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]SaleHistoryItem, 0)
	for rows.Next() {
		var item SaleHistoryItem
		if err := rows.Scan(&item.SaleID, &item.Status, &item.Quantity, &item.UnitPrice, &item.Subtotal, &item.Cashier, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
