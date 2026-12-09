package user

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound       = errors.New("user not found")
	ErrDuplicateEmail = errors.New("email already exists")
)

// User represents a system user returned by the user management API.
type User struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	IsActive  bool      `json:"isActive"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// Repository manages PostgreSQL persistence for users.
type Repository struct {
	pool *pgxpool.Pool
}

// NewRepository creates a user Repository.
func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// List returns all users ordered by creation date descending.
func (r *Repository) List(ctx context.Context) ([]User, error) {
	const q = `
		SELECT id, name, email, role, is_active, created_at, updated_at
		FROM users
		ORDER BY created_at DESC`

	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]User, 0)
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.IsActive, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

// GetByID fetches a single user by UUID.
func (r *Repository) GetByID(ctx context.Context, id uuid.UUID) (*User, error) {
	const q = `
		SELECT id, name, email, role, is_active, created_at, updated_at
		FROM users
		WHERE id = $1`

	var u User
	err := r.pool.QueryRow(ctx, q, id).Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.IsActive, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// Create inserts a new employee user.
func (r *Repository) Create(ctx context.Context, name, email, passwordHash, role string) (*User, error) {
	const q = `
		INSERT INTO users (name, email, password_hash, role)
		VALUES ($1, $2, $3, $4)
		RETURNING id, name, email, role, is_active, created_at, updated_at`

	var u User
	err := r.pool.QueryRow(ctx, q, name, email, passwordHash, role).Scan(
		&u.ID, &u.Name, &u.Email, &u.Role, &u.IsActive, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrDuplicateEmail
		}
		return nil, err
	}
	return &u, nil
}

// Update modifies a user's name and email.
func (r *Repository) Update(ctx context.Context, id uuid.UUID, name, email string) (*User, error) {
	const q = `
		UPDATE users
		SET name = $2, email = $3, updated_at = NOW()
		WHERE id = $1
		RETURNING id, name, email, role, is_active, created_at, updated_at`

	var u User
	err := r.pool.QueryRow(ctx, q, id, name, email).Scan(
		&u.ID, &u.Name, &u.Email, &u.Role, &u.IsActive, &u.CreatedAt, &u.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrDuplicateEmail
		}
		return nil, err
	}
	return &u, nil
}

// UpdateRole changes a user's RBAC role.
func (r *Repository) UpdateRole(ctx context.Context, id uuid.UUID, role string) (*User, error) {
	const q = `
		UPDATE users
		SET role = $2, updated_at = NOW()
		WHERE id = $1
		RETURNING id, name, email, role, is_active, created_at, updated_at`

	var u User
	err := r.pool.QueryRow(ctx, q, id, role).Scan(
		&u.ID, &u.Name, &u.Email, &u.Role, &u.IsActive, &u.CreatedAt, &u.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &u, err
}

// UpdateStatus activates or deactivates a user and revokes refresh tokens when deactivated.
func (r *Repository) UpdateStatus(ctx context.Context, id uuid.UUID, isActive bool) (*User, error) {
	const q = `
		UPDATE users
		SET is_active = $2, updated_at = NOW()
		WHERE id = $1
		RETURNING id, name, email, role, is_active, created_at, updated_at`

	var u User
	err := r.pool.QueryRow(ctx, q, id, isActive).Scan(
		&u.ID, &u.Name, &u.Email, &u.Role, &u.IsActive, &u.CreatedAt, &u.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err == nil && !isActive {
		_, _ = r.pool.Exec(ctx, `UPDATE refresh_tokens SET revoked_at = NOW() WHERE user_id = $1 AND revoked_at IS NULL`, id)
	}
	return &u, err
}

// SoftDeleteOrRemove deactivates a user if they have historical records, or deletes them if unused.
func (r *Repository) SoftDeleteOrRemove(ctx context.Context, id uuid.UUID) (deactivated bool, err error) {
	var hasHistory bool
	const checkQ = `
		SELECT EXISTS(SELECT 1 FROM sales WHERE user_id = $1)
		    OR EXISTS(SELECT 1 FROM stock_movements WHERE user_id = $1)`
	if err := r.pool.QueryRow(ctx, checkQ, id).Scan(&hasHistory); err != nil {
		return false, err
	}

	if hasHistory {
		_, err := r.UpdateStatus(ctx, id, false)
		return true, err
	}

	tag, err := r.pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, id)
	if err != nil {
		return false, err
	}
	if tag.RowsAffected() == 0 {
		return false, ErrNotFound
	}
	return false, nil
}
