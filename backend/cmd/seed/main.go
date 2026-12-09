package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/amu-muha/stockpilot/internal/config"
	"github.com/amu-muha/stockpilot/internal/database"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// Seed initializes an initial ADMIN user and starter catalogue data if not already present.
func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	ctx := context.Background()
	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := database.Migrate(pool); err != nil {
		slog.Error("failed to migrate database", "error", err)
		os.Exit(1)
	}

	adminEmail := os.Getenv("SEED_ADMIN_EMAIL")
	if adminEmail == "" {
		adminEmail = "admin@stockpilot.local"
	}
	adminPass := os.Getenv("SEED_ADMIN_PASSWORD")
	if adminPass == "" {
		adminPass = "Admin1234!"
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(adminPass), bcrypt.DefaultCost)
	if err != nil {
		slog.Error("failed to hash password", "error", err)
		os.Exit(1)
	}

	var adminID uuid.UUID
	const upsertAdmin = `
		INSERT INTO users (name, email, password_hash, role)
		VALUES ('System Admin', $1, $2, 'ADMIN')
		ON CONFLICT (email) DO UPDATE SET name = EXCLUDED.name
		RETURNING id`
	if err := pool.QueryRow(ctx, upsertAdmin, adminEmail, string(hash)).Scan(&adminID); err != nil {
		slog.Error("failed to seed admin user", "error", err)
		os.Exit(1)
	}

	var catID uuid.UUID
	const upsertCat = `
		INSERT INTO categories (name, description)
		VALUES ('Electronics', 'Computers, peripherals, and accessories')
		ON CONFLICT (name) DO UPDATE SET description = EXCLUDED.description
		RETURNING id`
	if err := pool.QueryRow(ctx, upsertCat).Scan(&catID); err != nil {
		slog.Error("failed to seed category", "error", err)
		os.Exit(1)
	}

	var supID uuid.UUID
	const checkSup = `SELECT id FROM suppliers WHERE name = 'ABC Electronics' LIMIT 1`
	if err := pool.QueryRow(ctx, checkSup).Scan(&supID); err != nil {
		const insertSup = `
			INSERT INTO suppliers (name, email, phone, address, contact_person)
			VALUES ('ABC Electronics', 'contact@abc-electronics.local', '+251900000000', 'Addis Ababa', 'Michael')
			RETURNING id`
		if err := pool.QueryRow(ctx, insertSup).Scan(&supID); err != nil {
			slog.Error("failed to seed supplier", "error", err)
			os.Exit(1)
		}
	}

	const upsertProd = `
		INSERT INTO products (name, sku, description, price, cost_price, quantity, reorder_level, category_id, supplier_id)
		VALUES ('HP Wireless Mouse', 'HP-MOUSE-001', 'Ergonomic wireless optical mouse', 1200.00, 850.00, 25, 5, $1, $2)
		ON CONFLICT (sku) DO NOTHING`
	if _, err := pool.Exec(ctx, upsertProd, catID, supID); err != nil {
		slog.Error("failed to seed product", "error", err)
		os.Exit(1)
	}

	slog.Info("seed completed", "adminEmail", adminEmail)
}

