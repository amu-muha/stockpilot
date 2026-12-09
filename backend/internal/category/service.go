package category

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/amu-muha/stockpilot/internal/cache"
	"github.com/google/uuid"
)

var ErrInvalidInput = errors.New("invalid category input")

const categoriesCacheKey = "categories:list"

// Service implements category business logic and caching.
type Service struct {
	repo  *Repository
	cache *cache.Client
}

// NewService creates a category Service.
func NewService(repo *Repository, redisCache *cache.Client) *Service {
	return &Service{repo: repo, cache: redisCache}
}

func (s *Service) List(ctx context.Context) ([]Category, error) {
	var cached []Category
	if s.cache.GetJSON(ctx, categoriesCacheKey, &cached) {
		return cached, nil
	}

	items, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	s.cache.SetJSON(ctx, categoriesCacheKey, items, 30*time.Minute)
	return items, nil
}

func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*Category, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) Create(ctx context.Context, name, description string) (*Category, error) {
	name = strings.TrimSpace(name)
	description = strings.TrimSpace(description)
	if name == "" {
		return nil, ErrInvalidInput
	}
	c, err := s.repo.Create(ctx, name, description)
	if err == nil {
		s.cache.Delete(ctx, categoriesCacheKey)
	}
	return c, err
}

func (s *Service) Update(ctx context.Context, id uuid.UUID, name, description string) (*Category, error) {
	name = strings.TrimSpace(name)
	description = strings.TrimSpace(description)
	if name == "" {
		return nil, ErrInvalidInput
	}
	c, err := s.repo.Update(ctx, id, name, description)
	if err == nil {
		s.cache.Delete(ctx, categoriesCacheKey)
	}
	return c, err
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	err := s.repo.Delete(ctx, id)
	if err == nil {
		s.cache.Delete(ctx, categoriesCacheKey)
	}
	return err
}
