package inventory

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrProductNotFound   = errors.New("product not found")
	ErrInsufficientStock = errors.New("insufficient stock")
	ErrNoChange          = errors.New("new quantity matches current quantity")
)

// Movement represents an immutable inventory movement record.
type Movement struct {
	ID           uuid.UUID  `json:"id"`
	ProductID    uuid.UUID  `json:"productId"`
	ProductName  string     `json:"productName"`
	ProductSKU   string     `json:"productSku"`
	UserID       uuid.UUID  `json:"userId"`
	UserName     string     `json:"userName"`
	MovementType string     `json:"movementType"`
	Quantity     int        `json:"quantity"`
	ReferenceID  *uuid.UUID `json:"referenceId,omitempty"`
	Note         string     `json:"note"`
	CreatedAt    time.Time  `json:"createdAt"`
}

// StockResult summarizes the updated stock state after an inventory operation.
type StockResult struct {
	ProductID        uuid.UUID `json:"productId"`
	PreviousQuantity int       `json:"previousQuantity"`
	NewQuantity      int       `json:"newQuantity"`
	MovementType     string    `json:"movementType"`
	Delta            int       `json:"delta"`
}

// Summary holds aggregate inventory metrics.
type Summary struct {
	TotalProducts       int     `json:"totalProducts"`
	TotalUnits          int     `json:"totalUnits"`
	TotalInventoryValue float64 `json:"totalInventoryValue"`
	LowStockCount       int     `json:"lowStockCount"`
	OutOfStockCount     int     `json:"outOfStockCount"`
}

// Repository manages transactional inventory persistence.
type Repository struct {
	pool *pgxpool.Pool
}

// NewRepository creates an inventory Repository.
func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// ApplyDelta atomically locks the product, validates stock, updates quantity, and records a movement.
func (r *Repository) ApplyDelta(ctx context.Context, productID, userID uuid.UUID, movementType string, delta int, note string) (*StockResult, error) {
	if delta == 0 {
		return nil, ErrNoChange
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var currentQty, reorderLevel int
	var prodName string
	var isActive bool
	const lockQ = `SELECT quantity, reorder_level, name, is_active FROM products WHERE id = $1 FOR UPDATE`
	err = tx.QueryRow(ctx, lockQ, productID).Scan(&currentQty, &reorderLevel, &prodName, &isActive)
	if errors.Is(err, pgx.ErrNoRows) || !isActive {
		return nil, ErrProductNotFound
	}
	if err != nil {
		return nil, err
	}

	newQty := currentQty + delta
	if newQty < 0 {
		return nil, ErrInsufficientStock
	}

	const updateQ = `UPDATE products SET quantity = $2, updated_at = NOW() WHERE id = $1`
	if _, err := tx.Exec(ctx, updateQ, productID, newQty); err != nil {
		return nil, err
	}

	const insertMoveQ = `
		INSERT INTO stock_movements (product_id, user_id, movement_type, quantity, note)
		VALUES ($1, $2, $3, $4, $5)`
	if _, err := tx.Exec(ctx, insertMoveQ, productID, userID, movementType, delta, note); err != nil {
		return nil, err
	}

	if newQty <= reorderLevel {
		const notifyQ = `
			INSERT INTO notifications (user_id, title, message, type)
			SELECT id, $1, $2, 'LOW_STOCK'
			FROM users
			WHERE is_active = TRUE AND role IN ('ADMIN', 'MANAGER')`
		title := "Low Stock Alert: " + prodName
		msg := fmt.Sprintf("%s has %d units remaining (reorder level: %d)", prodName, newQty, reorderLevel)
		if _, err := tx.Exec(ctx, notifyQ, title, msg); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &StockResult{
		ProductID:        productID,
		PreviousQuantity: currentQty,
		NewQuantity:      newQty,
		MovementType:     movementType,
		Delta:            delta,
	}, nil
}

// Adjust atomically sets a product's quantity to newQuantity and records the difference as an ADJUSTMENT movement.
func (r *Repository) Adjust(ctx context.Context, productID, userID uuid.UUID, newQuantity int, reason string) (*StockResult, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var currentQty, reorderLevel int
	var prodName string
	var isActive bool
	const lockQ = `SELECT quantity, reorder_level, name, is_active FROM products WHERE id = $1 FOR UPDATE`
	err = tx.QueryRow(ctx, lockQ, productID).Scan(&currentQty, &reorderLevel, &prodName, &isActive)
	if errors.Is(err, pgx.ErrNoRows) || !isActive {
		return nil, ErrProductNotFound
	}
	if err != nil {
		return nil, err
	}

	delta := newQuantity - currentQty
	if delta == 0 {
		return &StockResult{
			ProductID:        productID,
			PreviousQuantity: currentQty,
			NewQuantity:      newQuantity,
			MovementType:     "ADJUSTMENT",
			Delta:            0,
		}, nil
	}

	if _, err := tx.Exec(ctx, `UPDATE products SET quantity = $2, updated_at = NOW() WHERE id = $1`, productID, newQuantity); err != nil {
		return nil, err
	}

	const insertMoveQ = `
		INSERT INTO stock_movements (product_id, user_id, movement_type, quantity, note)
		VALUES ($1, $2, 'ADJUSTMENT', $3, $4)`
	if _, err := tx.Exec(ctx, insertMoveQ, productID, userID, delta, reason); err != nil {
		return nil, err
	}

	if newQuantity <= reorderLevel {
		const notifyQ = `
			INSERT INTO notifications (user_id, title, message, type)
			SELECT id, $1, $2, 'LOW_STOCK'
			FROM users
			WHERE is_active = TRUE AND role IN ('ADMIN', 'MANAGER')`
		title := "Low Stock Alert: " + prodName
		msg := fmt.Sprintf("%s has %d units remaining (reorder level: %d)", prodName, newQuantity, reorderLevel)
		if _, err := tx.Exec(ctx, notifyQ, title, msg); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &StockResult{
		ProductID:        productID,
		PreviousQuantity: currentQty,
		NewQuantity:      newQuantity,
		MovementType:     "ADJUSTMENT",
		Delta:            delta,
	}, nil
}

// ListMovements returns recent stock movements with optional product or type filtering.
func (r *Repository) ListMovements(ctx context.Context, productID, movementType string, limit int) ([]Movement, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}

	where := []string{"1=1"}
	args := make([]any, 0, 3)

	if pid, err := uuid.Parse(strings.TrimSpace(productID)); err == nil {
		args = append(args, pid)
		where = append(where, fmt.Sprintf("sm.product_id = $%d", len(args)))
	}
	if mt := strings.ToUpper(strings.TrimSpace(movementType)); mt != "" {
		args = append(args, mt)
		where = append(where, fmt.Sprintf("sm.movement_type = $%d", len(args)))
	}

	args = append(args, limit)
	q := fmt.Sprintf(`
		SELECT sm.id, sm.product_id, p.name, p.sku, sm.user_id, u.name,
		       sm.movement_type, sm.quantity, sm.reference_id, sm.note, sm.created_at
		FROM stock_movements sm
		JOIN products p ON p.id = sm.product_id
		JOIN users u ON u.id = sm.user_id
		WHERE %s
		ORDER BY sm.created_at DESC
		LIMIT $%d`, strings.Join(where, " AND "), len(args))

	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]Movement, 0)
	for rows.Next() {
		var m Movement
		if err := rows.Scan(
			&m.ID, &m.ProductID, &m.ProductName, &m.ProductSKU, &m.UserID, &m.UserName,
			&m.MovementType, &m.Quantity, &m.ReferenceID, &m.Note, &m.CreatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, m)
	}
	return items, rows.Err()
}

// Summary computes aggregate inventory valuation and stock health metrics.
func (r *Repository) Summary(ctx context.Context) (*Summary, error) {
	const q = `
		SELECT
			COUNT(*)::int AS total_products,
			COALESCE(SUM(quantity), 0)::int AS total_units,
			COALESCE(SUM(quantity * cost_price), 0)::float8 AS total_value,
			COUNT(*) FILTER (WHERE quantity <= reorder_level)::int AS low_stock_count,
			COUNT(*) FILTER (WHERE quantity = 0)::int AS out_of_stock_count
		FROM products
		WHERE is_active = TRUE`

	var s Summary
	err := r.pool.QueryRow(ctx, q).Scan(
		&s.TotalProducts, &s.TotalUnits, &s.TotalInventoryValue, &s.LowStockCount, &s.OutOfStockCount,
	)
	return &s, err
}
