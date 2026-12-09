package supplier

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("supplier not found")

// Supplier represents a product supplier.
type Supplier struct {
	ID            uuid.UUID `json:"id"`
	Name          string    `json:"name"`
	Email         string    `json:"email"`
	Phone         string    `json:"phone"`
	Address       string    `json:"address"`
	ContactPerson string    `json:"contactPerson"`
	IsActive      bool      `json:"isActive"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

// Repository handles PostgreSQL persistence for suppliers.
type Repository struct {
	pool *pgxpool.Pool
}

// NewRepository creates a supplier Repository.
func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) List(ctx context.Context, includeInactive bool) ([]Supplier, error) {
	q := `
		SELECT id, name, email, phone, address, contact_person, is_active, created_at, updated_at
		FROM suppliers`
	if !includeInactive {
		q += ` WHERE is_active = TRUE`
	}
	q += ` ORDER BY name ASC`

	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]Supplier, 0)
	for rows.Next() {
		var s Supplier
		if err := rows.Scan(&s.ID, &s.Name, &s.Email, &s.Phone, &s.Address, &s.ContactPerson, &s.IsActive, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, s)
	}
	return items, rows.Err()
}

func (r *Repository) GetByID(ctx context.Context, id uuid.UUID) (*Supplier, error) {
	const q = `
		SELECT id, name, email, phone, address, contact_person, is_active, created_at, updated_at
		FROM suppliers
		WHERE id = $1`

	var s Supplier
	err := r.pool.QueryRow(ctx, q, id).Scan(&s.ID, &s.Name, &s.Email, &s.Phone, &s.Address, &s.ContactPerson, &s.IsActive, &s.CreatedAt, &s.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &s, err
}

func (r *Repository) Create(ctx context.Context, name, email, phone, address, contactPerson string) (*Supplier, error) {
	const q = `
		INSERT INTO suppliers (name, email, phone, address, contact_person)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, name, email, phone, address, contact_person, is_active, created_at, updated_at`

	var s Supplier
	err := r.pool.QueryRow(ctx, q, name, email, phone, address, contactPerson).Scan(
		&s.ID, &s.Name, &s.Email, &s.Phone, &s.Address, &s.ContactPerson, &s.IsActive, &s.CreatedAt, &s.UpdatedAt,
	)
	return &s, err
}

func (r *Repository) Update(ctx context.Context, id uuid.UUID, name, email, phone, address, contactPerson string) (*Supplier, error) {
	const q = `
		UPDATE suppliers
		SET name = $2, email = $3, phone = $4, address = $5, contact_person = $6, updated_at = NOW()
		WHERE id = $1
		RETURNING id, name, email, phone, address, contact_person, is_active, created_at, updated_at`

	var s Supplier
	err := r.pool.QueryRow(ctx, q, id, name, email, phone, address, contactPerson).Scan(
		&s.ID, &s.Name, &s.Email, &s.Phone, &s.Address, &s.ContactPerson, &s.IsActive, &s.CreatedAt, &s.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &s, err
}

func (r *Repository) Deactivate(ctx context.Context, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, `UPDATE suppliers SET is_active = FALSE, updated_at = NOW() WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
