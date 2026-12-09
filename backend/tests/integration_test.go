package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/amu-muha/stockpilot/internal/cache"
	"github.com/amu-muha/stockpilot/internal/config"
	"github.com/amu-muha/stockpilot/internal/database"
	"github.com/amu-muha/stockpilot/internal/router"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type apiEnvelope struct {
	Success bool            `json:"success"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
	Error   *struct {
		Code string `json:"code"`
	} `json:"error"`
}

func setupIntegrationServer(t *testing.T) (http.Handler, *pgxpool.Pool, *cache.Client) {
	t.Helper()
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		dbURL = os.Getenv("DATABASE_URL")
	}
	if dbURL == "" {
		t.Skip("TEST_DATABASE_URL or DATABASE_URL not set; skipping integration tests")
	}

	ctx := context.Background()
	pool, err := database.Connect(ctx, dbURL)
	if err != nil {
		t.Fatalf("connect postgres: %v", err)
	}
	t.Cleanup(pool.Close)

	if err := database.Migrate(pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	// Clean all tables before each integration test run.
	_, err = pool.Exec(ctx, `TRUNCATE notifications, sale_items, sales, stock_movements, products, suppliers, categories, refresh_tokens, users CASCADE`)
	if err != nil {
		t.Fatalf("truncate tables: %v", err)
	}

	redisURL := os.Getenv("TEST_REDIS_URL")
	if redisURL == "" {
		redisURL = os.Getenv("REDIS_URL")
	}
	if redisURL == "" {
		redisURL = "redis://localhost:6379"
	}
	rc, err := cache.Connect(ctx, redisURL)
	if err != nil {
		t.Logf("redis unavailable (%v); continuing without redis", err)
		rc = nil
	} else {
		t.Cleanup(func() { _ = rc.Close() })
	}

	cfg := &config.Config{
		AppEnv:             "test",
		AppPort:            "8080",
		DatabaseURL:        dbURL,
		RedisURL:           redisURL,
		JWTAccessSecret:    "test-access-secret-12345",
		JWTRefreshSecret:   "test-refresh-secret-12345",
		AccessTokenTTL:     15 * time.Minute,
		RefreshTokenTTL:    24 * time.Hour,
		CORSAllowedOrigins: []string{"http://localhost:5173"},
		LogLevel:           "error",
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	h := router.New(router.Dependencies{
		Config: cfg,
		Pool:   pool,
		Cache:  rc,
		Logger: logger,
	})
	return h, pool, rc
}

func doReq(t *testing.T, h http.Handler, method, path, token string, body any) (int, apiEnvelope) {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode body: %v", err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	var env apiEnvelope
	_ = json.Unmarshal(rec.Body.Bytes(), &env)
	return rec.Code, env
}

func seedUser(t *testing.T, pool *pgxpool.Pool, name, email, password, role string) {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	_, err = pool.Exec(context.Background(),
		`INSERT INTO users (name, email, password_hash, role) VALUES ($1, $2, $3, $4)`,
		name, email, string(hash), role)
	if err != nil {
		t.Fatalf("insert user: %v", err)
	}
}

func loginUser(t *testing.T, h http.Handler, email, password string) string {
	t.Helper()
	code, env := doReq(t, h, http.MethodPost, "/api/v1/auth/login", "", map[string]string{
		"email":    email,
		"password": password,
	})
	if code != http.StatusOK || !env.Success {
		t.Fatalf("login failed (%d): %s", code, env.Message)
	}
	var res struct {
		AccessToken string `json:"accessToken"`
	}
	if err := json.Unmarshal(env.Data, &res); err != nil {
		t.Fatalf("unmarshal login: %v", err)
	}
	return res.AccessToken
}

func TestEndToEndWorkflowAndConcurrency(t *testing.T) {
	h, pool, _ := setupIntegrationServer(t)

	seedUser(t, pool, "Admin User", "admin@test.local", "Password123", "ADMIN")
	seedUser(t, pool, "Staff User", "staff@test.local", "Password123", "STAFF")

	// 1. Health check
	code, _ := doReq(t, h, http.MethodGet, "/api/v1/health", "", nil)
	if code != http.StatusOK {
		t.Fatalf("health = %d, want 200", code)
	}

	// 2. Invalid password
	code, _ = doReq(t, h, http.MethodPost, "/api/v1/auth/login", "", map[string]string{
		"email":    "admin@test.local",
		"password": "WrongPassword",
	})
	if code != http.StatusUnauthorized {
		t.Fatalf("invalid login = %d, want 401", code)
	}

	adminToken := loginUser(t, h, "admin@test.local", "Password123")
	staffToken := loginUser(t, h, "staff@test.local", "Password123")

	// 3. STAFF cannot create products
	code, _ = doReq(t, h, http.MethodPost, "/api/v1/products", staffToken, map[string]any{
		"name": "Blocked Product", "sku": "BLK-001", "price": 100, "costPrice": 50,
	})
	if code != http.StatusForbidden {
		t.Fatalf("staff create product = %d, want 403", code)
	}

	// 4. Create category & product with opening stock = 1
	code, catEnv := doReq(t, h, http.MethodPost, "/api/v1/categories", adminToken, map[string]string{
		"name": "Electronics", "description": "Tech gear",
	})
	if code != http.StatusCreated {
		t.Fatalf("create category = %d, want 201", code)
	}
	var cat struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(catEnv.Data, &cat)

	code, prodEnv := doReq(t, h, http.MethodPost, "/api/v1/products", adminToken, map[string]any{
		"name": "Limited Laptop", "sku": "LAP-001", "price": 1500, "costPrice": 1000,
		"quantity": 1, "reorderLevel": 2, "categoryId": cat.ID,
	})
	if code != http.StatusCreated {
		t.Fatalf("create product = %d, want 201", code)
	}
	var prod struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(prodEnv.Data, &prod)

	// 5. Duplicate SKU rejected
	code, _ = doReq(t, h, http.MethodPost, "/api/v1/products", adminToken, map[string]any{
		"name": "Duplicate Laptop", "sku": "LAP-001", "price": 1500, "costPrice": 1000,
	})
	if code != http.StatusConflict {
		t.Fatalf("duplicate SKU = %d, want 409", code)
	}

	// 6. Insufficient stock-out rejected
	code, _ = doReq(t, h, http.MethodPost, "/api/v1/inventory/stock-out", adminToken, map[string]any{
		"productId": prod.ID, "quantity": 5, "note": "Too many",
	})
	if code != http.StatusUnprocessableEntity {
		t.Fatalf("insufficient stock-out = %d, want 422", code)
	}

	// 7. Concurrent sales cannot oversell (quantity is 1, 2 concurrent buyers each request 1)
	var wg sync.WaitGroup
	results := make(chan int, 2)
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c, _ := doReq(t, h, http.MethodPost, "/api/v1/sales", staffToken, map[string]any{
				"items": []map[string]any{{"productId": prod.ID, "quantity": 1}},
			})
			results <- c
		}()
	}
	wg.Wait()
	close(results)

	successes := 0
	failures := 0
	for c := range results {
		if c == http.StatusCreated {
			successes++
		} else if c == http.StatusUnprocessableEntity {
			failures++
		} else {
			t.Fatalf("unexpected concurrent sale status: %d", c)
		}
	}
	if successes != 1 || failures != 1 {
		t.Fatalf("concurrent oversell check failed: successes=%d failures=%d (want 1 and 1)", successes, failures)
	}

	// Verify final quantity is 0
	code, getEnv := doReq(t, h, http.MethodGet, "/api/v1/products/"+prod.ID, adminToken, nil)
	if code != http.StatusOK {
		t.Fatalf("get product = %d", code)
	}
	var fetched struct {
		Quantity int `json:"quantity"`
	}
	_ = json.Unmarshal(getEnv.Data, &fetched)
	if fetched.Quantity != 0 {
		t.Fatalf("final quantity = %d, want 0", fetched.Quantity)
	}
}

