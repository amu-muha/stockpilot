package product

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/amu-muha/stockpilot/internal/cache"
	"github.com/google/uuid"
)

var ErrInvalidInput = errors.New("invalid product input")

const (
	listGenKey      = "products:list:gen"
	lowStockKey     = "products:low-stock"
	analyticsOvKey  = "analytics:overview"
)

// ListResult holds paginated product results.
type ListResult struct {
	Items      []Product `json:"data"`
	Page       int       `json:"page"`
	Limit      int       `json:"limit"`
	Total      int64     `json:"total"`
	TotalPages int       `json:"totalPages"`
}

// Service implements product business logic and Redis cache-aside caching.
type Service struct {
	repo  *Repository
	cache *cache.Client
}

// NewService creates a product Service.
func NewService(repo *Repository, redisCache *cache.Client) *Service {
	return &Service{repo: repo, cache: redisCache}
}

func (s *Service) List(ctx context.Context, p ListParams) (*ListResult, error) {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.Limit < 1 || p.Limit > 100 {
		p.Limit = 20
	}

	gen := s.cache.Generation(ctx, listGenKey)
	cacheKey := fmt.Sprintf("products:list:g%d:%s", gen, hashParams(p))

	var cached ListResult
	if s.cache.GetJSON(ctx, cacheKey, &cached) {
		return &cached, nil
	}

	items, total, err := s.repo.List(ctx, p)
	if err != nil {
		return nil, err
	}

	totalPages := int((total + int64(p.Limit) - 1) / int64(p.Limit))
	if totalPages == 0 {
		totalPages = 1
	}

	res := &ListResult{
		Items:      items,
		Page:       p.Page,
		Limit:      p.Limit,
		Total:      total,
		TotalPages: totalPages,
	}
	s.cache.SetJSON(ctx, cacheKey, res, 5*time.Minute)
	return res, nil
}

func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*Product, error) {
	cacheKey := "products:detail:" + id.String()
	var cached Product
	if s.cache.GetJSON(ctx, cacheKey, &cached) {
		return &cached, nil
	}

	prod, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	s.cache.SetJSON(ctx, cacheKey, prod, 10*time.Minute)
	return prod, nil
}

func (s *Service) Create(ctx context.Context, userID uuid.UUID, name, sku, desc string, price, costPrice float64, openingQty, reorderLevel int, categoryID, supplierID *uuid.UUID) (*Product, error) {
	name = strings.TrimSpace(name)
	sku = strings.ToUpper(strings.TrimSpace(sku))
	desc = strings.TrimSpace(desc)

	if name == "" || sku == "" || price < 0 || costPrice < 0 || openingQty < 0 || reorderLevel < 0 {
		return nil, ErrInvalidInput
	}

	prod, err := s.repo.Create(ctx, userID, name, sku, desc, price, costPrice, openingQty, reorderLevel, categoryID, supplierID)
	if err == nil {
		s.InvalidateCaches(ctx, prod.ID)
	}
	return prod, err
}

func (s *Service) Update(ctx context.Context, id uuid.UUID, name, desc string, price, costPrice float64, reorderLevel int, categoryID, supplierID *uuid.UUID) (*Product, error) {
	name = strings.TrimSpace(name)
	desc = strings.TrimSpace(desc)
	if name == "" || price < 0 || costPrice < 0 || reorderLevel < 0 {
		return nil, ErrInvalidInput
	}

	prod, err := s.repo.Update(ctx, id, name, desc, price, costPrice, reorderLevel, categoryID, supplierID)
	if err == nil {
		s.InvalidateCaches(ctx, id)
	}
	return prod, err
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	err := s.repo.Deactivate(ctx, id)
	if err == nil {
		s.InvalidateCaches(ctx, id)
	}
	return err
}

func (s *Service) ListLowStock(ctx context.Context) ([]Product, error) {
	var cached []Product
	if s.cache.GetJSON(ctx, lowStockKey, &cached) {
		return cached, nil
	}

	items, err := s.repo.ListLowStock(ctx)
	if err != nil {
		return nil, err
	}
	s.cache.SetJSON(ctx, lowStockKey, items, 2*time.Minute)
	return items, nil
}

func (s *Service) ListMovements(ctx context.Context, productID uuid.UUID) ([]MovementItem, error) {
	if _, err := s.repo.GetByID(ctx, productID); err != nil {
		return nil, err
	}
	return s.repo.ListMovements(ctx, productID)
}

func (s *Service) ListSalesHistory(ctx context.Context, productID uuid.UUID) ([]SaleHistoryItem, error) {
	if _, err := s.repo.GetByID(ctx, productID); err != nil {
		return nil, err
	}
	return s.repo.ListSalesHistory(ctx, productID)
}

// InvalidateCaches clears product detail, list generation, low-stock, and analytics overview caches.
func (s *Service) InvalidateCaches(ctx context.Context, productID uuid.UUID) {
	if s.cache == nil {
		return
	}
	s.cache.BumpGeneration(ctx, listGenKey)
	s.cache.Delete(ctx, "products:detail:"+productID.String(), lowStockKey, analyticsOvKey)
}

func hashParams(p ListParams) string {
	raw := fmt.Sprintf("p=%d&l=%d&s=%s&c=%s&sb=%s&o=%s", p.Page, p.Limit, p.Search, p.CategoryID, p.SortBy, p.Order)
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:8])
}
