package config

import (
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all runtime configuration for the StockPilot API server.
type Config struct {
	AppEnv             string
	AppPort            string
	DatabaseURL        string
	RedisURL           string
	JWTAccessSecret    string
	JWTRefreshSecret   string
	AccessTokenTTL     time.Duration
	RefreshTokenTTL    time.Duration
	CORSAllowedOrigins []string
	LogLevel           string
}

// Load reads environment variables (loading .env files if present) and validates required values.
func Load() (*Config, error) {
	// Best-effort load from current or parent directory for local development.
	_ = godotenv.Load()
	_ = godotenv.Load("../.env")

	accessTTL, err := parseDurationEnv("ACCESS_TOKEN_TTL", 15*time.Minute)
	if err != nil {
		return nil, err
	}
	refreshTTL, err := parseDurationEnv("REFRESH_TOKEN_TTL", 168*time.Hour)
	if err != nil {
		return nil, err
	}

	originsRaw := getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:5173")
	var origins []string
	for _, o := range strings.Split(originsRaw, ",") {
		trimmed := strings.TrimSpace(o)
		if trimmed != "" {
			origins = append(origins, trimmed)
		}
	}

	dbURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dbURL == "" {
		dbURL = buildDatabaseURLFromParts()
	}

	cfg := &Config{
		AppEnv:             getEnv("APP_ENV", "development"),
		AppPort:            getEnv("APP_PORT", "8080"),
		DatabaseURL:        dbURL,
		RedisURL:           getEnv("REDIS_URL", "redis://localhost:6379"),
		JWTAccessSecret:    getEnv("JWT_ACCESS_SECRET", "dev-access-secret-change-in-production"),
		JWTRefreshSecret:   getEnv("JWT_REFRESH_SECRET", "dev-refresh-secret-change-in-production"),
		AccessTokenTTL:     accessTTL,
		RefreshTokenTTL:    refreshTTL,
		CORSAllowedOrigins: origins,
		LogLevel:           strings.ToLower(getEnv("LOG_LEVEL", "info")),
	}

	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}
	if cfg.AppEnv == "production" {
		if cfg.JWTAccessSecret == "" || cfg.JWTAccessSecret == "replace-me" || cfg.JWTAccessSecret == "dev-access-secret-change-in-production" {
			return nil, fmt.Errorf("JWT_ACCESS_SECRET must be set to a secure value in production")
		}
		if cfg.JWTRefreshSecret == "" || cfg.JWTRefreshSecret == "replace-me" || cfg.JWTRefreshSecret == "dev-refresh-secret-change-in-production" {
			return nil, fmt.Errorf("JWT_REFRESH_SECRET must be set to a secure value in production")
		}
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func parseDurationEnv(key string, fallback time.Duration) (time.Duration, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("invalid duration for %s: %w", key, err)
	}
	return d, nil
}

func buildDatabaseURLFromParts() string {
	user := os.Getenv("POSTGRES_USER")
	pass := os.Getenv("POSTGRES_PASSWORD")
	db := os.Getenv("POSTGRES_DB")
	if user == "" || db == "" {
		return ""
	}
	host := getEnv("POSTGRES_HOST", "localhost")
	port := getEnv("POSTGRES_PORT", "5432")
	u := &url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(user, pass),
		Host:     host + ":" + port,
		Path:     "/" + db,
		RawQuery: "sslmode=disable",
	}
	return u.String()
}
