package analytics

import (
	"context"
	"time"

	"github.com/amu-muha/stockpilot/internal/cache"
)

const overviewCacheKey = "analytics:overview"

// Service implements analytics logic with Redis caching.
type Service struct {
	repo  *Repository
	cache *cache.Client
}

// NewService creates an analytics Service.
func NewService(repo *Repository, redisCache *cache.Client) *Service {
	return &Service{repo: repo, cache: redisCache}
}

func (s *Service) Overview(ctx context.Context) (*Overview, error) {
	var cached Overview
	if s.cache.GetJSON(ctx, overviewCacheKey, &cached) {
		return &cached, nil
	}

	ov, err := s.repo.Overview(ctx)
	if err != nil {
		return nil, err
	}
	s.cache.SetJSON(ctx, overviewCacheKey, ov, 2*time.Minute)
	return ov, nil
}

func (s *Service) SalesByRange(ctx context.Context, from, to time.Time) ([]DailySalesPoint, error) {
	return s.repo.SalesByRange(ctx, from, to)
}

func (s *Service) InventoryByCategory(ctx context.Context) ([]CategoryInventoryPoint, error) {
	return s.repo.InventoryByCategory(ctx)
}

func (s *Service) TopProducts(ctx context.Context, limit int) ([]TopProduct, error) {
	return s.repo.TopProducts(ctx, limit)
}

func (s *Service) StockAlerts(ctx context.Context) ([]StockAlert, error) {
	return s.repo.StockAlerts(ctx)
}
