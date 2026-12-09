package sale

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound          = errors.New("sale not found")
	ErrProductNotFound   = errors.New("product not found")
	ErrInsufficientStock = errors.New("insufficient stock")
	ErrAlreadyCancelled  = errors.New("sale is already cancelled")
)

// CheckoutItem represents a requested line item for sale creation.
type CheckoutItem struct {
	ProductID uuid.UUID `json:"productId"`
	Quantity  int       `json:"quantity"`
}

// SaleItem represents a persisted sale line item.
type SaleItem struct {
	ID          uuid.UUID `json:"id"`
	SaleID      uuid.UUID `json:"saleId"`
	ProductID   uuid.UUID `json:"productId"`
	ProductName string    `json:"productName"`
	ProductSKU  string    `json:"productSku"`
	Quantity    int       `json:"quantity"`
	UnitPrice   float64   `json:"unitPrice"`
	Subtotal    float64   `json:"subtotal"`
}

// Sale represents a persisted sale transaction.
type Sale struct {
	ID          uuid.UUID  `json:"id"`
	UserID      uuid.UUID  `json:"userId"`
	CashierName string     `json:"cashierName"`
	TotalAmount float64    `json:"totalAmount"`
	Status      string     `json:"status"`
	Items       []SaleItem `json:"items,omitempty"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
}

// Repository manages atomic PostgreSQL sale transactions.
type Repository struct {
	pool *pgxpool.Pool
}

// NewRepository creates a sale Repository.
func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

type lockedProduct struct {
	id           uuid.UUID
	name         string
	sku          string
	price        float64
	quantity     int
	reorderLevel int
}

// CreateAtomic executes an atomic checkout transaction with deterministic row locking.
func (r *Repository) CreateAtomic(ctx context.Context, userID uuid.UUID, items []CheckoutItem) (*Sale, error) {
	// Aggregate duplicate productIds and sort deterministically to avoid lock-order deadlocks.
	qtyByProduct := make(map[uuid.UUID]int, len(items))
	for _, it := range items {
		qtyByProduct[it.ProductID] += it.Quantity
	}

	sortedIDs := make([]uuid.UUID, 0, len(qtyByProduct))
	for pid := range qtyByProduct {
		sortedIDs = append(sortedIDs, pid)
	}
	sort.Slice(sortedIDs, func(i, j int) bool {
		return sortedIDs[i].String() < sortedIDs[j].String()
	})

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	locked := make(map[uuid.UUID]lockedProduct, len(sortedIDs))
	var totalAmount float64

	for _, pid := range sortedIDs {
		var p lockedProduct
		var isActive bool
		const lockQ = `
			SELECT id, name, sku, price::float8, quantity, reorder_level, is_active
			FROM products
			WHERE id = $1
			FOR UPDATE`
		err := tx.QueryRow(ctx, lockQ, pid).Scan(&p.id, &p.name, &p.sku, &p.price, &p.quantity, &p.reorderLevel, &isActive)
		if errors.Is(err, pgx.ErrNoRows) || !isActive {
			return nil, ErrProductNotFound
		}
		if err != nil {
			return nil, err
		}

		reqQty := qtyByProduct[pid]
		if p.quantity < reqQty {
			return nil, fmt.Errorf("%w: %s (available %d, requested %d)", ErrInsufficientStock, p.name, p.quantity, reqQty)
		}

		locked[pid] = p
		totalAmount += roundMoney(p.price * float64(reqQty))
	}
	totalAmount = roundMoney(totalAmount)

	var saleID uuid.UUID
	var createdAt, updatedAt time.Time
	const insertSaleQ = `
		INSERT INTO sales (user_id, total_amount, status)
		VALUES ($1, $2, 'COMPLETED')
		RETURNING id, created_at, updated_at`
	if err := tx.QueryRow(ctx, insertSaleQ, userID, totalAmount).Scan(&saleID, &createdAt, &updatedAt); err != nil {
		return nil, err
	}

	saleItems := make([]SaleItem, 0, len(sortedIDs))
	for _, pid := range sortedIDs {
		p := locked[pid]
		reqQty := qtyByProduct[pid]
		subtotal := roundMoney(p.price * float64(reqQty))
		newQty := p.quantity - reqQty

		var itemID uuid.UUID
		const insertItemQ = `
			INSERT INTO sale_items (sale_id, product_id, quantity, unit_price, subtotal)
			VALUES ($1, $2, $3, $4, $5)
			RETURNING id`
		if err := tx.QueryRow(ctx, insertItemQ, saleID, pid, reqQty, p.price, subtotal).Scan(&itemID); err != nil {
			return nil, err
		}

		if _, err := tx.Exec(ctx, `UPDATE products SET quantity = $2, updated_at = NOW() WHERE id = $1`, pid, newQty); err != nil {
			return nil, err
		}

		const insertMoveQ = `
			INSERT INTO stock_movements (product_id, user_id, movement_type, quantity, reference_id, note)
			VALUES ($1, $2, 'SALE', $3, $4, 'Sale checkout')`
		if _, err := tx.Exec(ctx, insertMoveQ, pid, userID, -reqQty, saleID); err != nil {
			return nil, err
		}

		if newQty <= p.reorderLevel {
			const lowNotifyQ = `
				INSERT INTO notifications (user_id, title, message, type)
				SELECT id, $1, $2, 'LOW_STOCK'
				FROM users
				WHERE is_active = TRUE AND role IN ('ADMIN', 'MANAGER')`
			title := "Low Stock Alert: " + p.name
			msg := fmt.Sprintf("%s has %d units remaining (reorder level: %d)", p.name, newQty, p.reorderLevel)
			if _, err := tx.Exec(ctx, lowNotifyQ, title, msg); err != nil {
				return nil, err
			}
		}

		saleItems = append(saleItems, SaleItem{
			ID:          itemID,
			SaleID:      saleID,
			ProductID:   pid,
			ProductName: p.name,
			ProductSKU:  p.sku,
			Quantity:    reqQty,
			UnitPrice:   p.price,
			Subtotal:    subtotal,
		})
	}

	const saleNotifyQ = `
		INSERT INTO notifications (user_id, title, message, type)
		SELECT id, 'New Sale Completed', $1, 'SALE_CREATED'
		FROM users
		WHERE is_active = TRUE AND role IN ('ADMIN', 'MANAGER')`
	if _, err := tx.Exec(ctx, saleNotifyQ, fmt.Sprintf("Sale completed for %.2f", totalAmount)); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	var cashierName string
	_ = r.pool.QueryRow(ctx, `SELECT name FROM users WHERE id = $1`, userID).Scan(&cashierName)

	return &Sale{
		ID:          saleID,
		UserID:      userID,
		CashierName: cashierName,
		TotalAmount: totalAmount,
		Status:      "COMPLETED",
		Items:       saleItems,
		CreatedAt:   createdAt,
		UpdatedAt:   updatedAt,
	}, nil
}

// List returns recent sales ordered by creation date descending.
func (r *Repository) List(ctx context.Context, limit int) ([]Sale, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	const q = `
		SELECT s.id, s.user_id, u.name, s.total_amount::float8, s.status, s.created_at, s.updated_at
		FROM sales s
		JOIN users u ON u.id = s.user_id
		ORDER BY s.created_at DESC
		LIMIT $1`

	rows, err := r.pool.Query(ctx, q, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	sales := make([]Sale, 0)
	for rows.Next() {
		var s Sale
		if err := rows.Scan(&s.ID, &s.UserID, &s.CashierName, &s.TotalAmount, &s.Status, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		sales = append(sales, s)
	}
	return sales, rows.Err()
}

// GetByID fetches a sale and its line items.
func (r *Repository) GetByID(ctx context.Context, id uuid.UUID) (*Sale, error) {
	const q = `
		SELECT s.id, s.user_id, u.name, s.total_amount::float8, s.status, s.created_at, s.updated_at
		FROM sales s
		JOIN users u ON u.id = s.user_id
		WHERE s.id = $1`

	var s Sale
	err := r.pool.QueryRow(ctx, q, id).Scan(&s.ID, &s.UserID, &s.CashierName, &s.TotalAmount, &s.Status, &s.CreatedAt, &s.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	items, err := r.GetItems(ctx, id)
	if err != nil {
		return nil, err
	}
	s.Items = items
	return &s, nil
}

// GetItems returns the line items of a sale.
func (r *Repository) GetItems(ctx context.Context, saleID uuid.UUID) ([]SaleItem, error) {
	const q = `
		SELECT si.id, si.sale_id, si.product_id, p.name, p.sku, si.quantity, si.unit_price::float8, si.subtotal::float8
		FROM sale_items si
		JOIN products p ON p.id = si.product_id
		WHERE si.sale_id = $1
		ORDER BY p.name ASC`

	rows, err := r.pool.Query(ctx, q, saleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]SaleItem, 0)
	for rows.Next() {
		var it SaleItem
		if err := rows.Scan(&it.ID, &it.SaleID, &it.ProductID, &it.ProductName, &it.ProductSKU, &it.Quantity, &it.UnitPrice, &it.Subtotal); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

// CancelAtomic cancels a completed sale, restores product quantities, and records RETURN movements in one transaction.
func (r *Repository) CancelAtomic(ctx context.Context, saleID, actorUserID uuid.UUID) (*Sale, []uuid.UUID, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback(ctx)

	var status string
	const lockSaleQ = `SELECT status FROM sales WHERE id = $1 FOR UPDATE`
	err = tx.QueryRow(ctx, lockSaleQ, saleID).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, ErrNotFound
	}
	if err != nil {
		return nil, nil, err
	}
	if status == "CANCELLED" {
		return nil, nil, ErrAlreadyCancelled
	}

	const itemsQ = `SELECT product_id, quantity FROM sale_items WHERE sale_id = $1 ORDER BY product_id ASC`
	rows, err := tx.Query(ctx, itemsQ, saleID)
	if err != nil {
		return nil, nil, err
	}
	var toRestore []CheckoutItem
	for rows.Next() {
		var it CheckoutItem
		if err := rows.Scan(&it.ProductID, &it.Quantity); err != nil {
			rows.Close()
			return nil, nil, err
		}
		toRestore = append(toRestore, it)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	affectedProducts := make([]uuid.UUID, 0, len(toRestore))
	for _, it := range toRestore {
		if _, err := tx.Exec(ctx, `SELECT id FROM products WHERE id = $1 FOR UPDATE`, it.ProductID); err != nil {
			return nil, nil, err
		}
		if _, err := tx.Exec(ctx, `UPDATE products SET quantity = quantity + $2, updated_at = NOW() WHERE id = $1`, it.ProductID, it.Quantity); err != nil {
			return nil, nil, err
		}
		const returnMoveQ = `
			INSERT INTO stock_movements (product_id, user_id, movement_type, quantity, reference_id, note)
			VALUES ($1, $2, 'RETURN', $3, $4, 'Sale cancelled')`
		if _, err := tx.Exec(ctx, returnMoveQ, it.ProductID, actorUserID, it.Quantity, saleID); err != nil {
			return nil, nil, err
		}
		affectedProducts = append(affectedProducts, it.ProductID)
	}

	if _, err := tx.Exec(ctx, `UPDATE sales SET status = 'CANCELLED', updated_at = NOW() WHERE id = $1`, saleID); err != nil {
		return nil, nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, nil, err
	}

	sale, err := r.GetByID(ctx, saleID)
	return sale, affectedProducts, err
}

func roundMoney(v float64) float64 {
	return math.Round(v*100) / 100
}
