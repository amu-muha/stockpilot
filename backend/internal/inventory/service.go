package inventory

import (
	"context"
	"errors"
	"strings"

	"github.com/amu-muha/stockpilot/internal/product"
	"github.com/google/uuid"
)

var ErrInvalidInput = errors.New("invalid inventory input")

// Service implements inventory business rules and cache invalidation.
type Service struct {
	repo       *Repository
	productSvc *product.Service
}

// NewService creates an inventory Service.
func NewService(repo *Repository, productSvc *product.Service) *Service {
	return &Service{repo: repo, productSvc: productSvc}
}

func (s *Service) StockIn(ctx context.Context, productID, userID uuid.UUID, quantity int, note string) (*StockResult, error) {
	if quantity <= 0 {
		return nil, ErrInvalidInput
	}
	res, err := s.repo.ApplyDelta(ctx, productID, userID, "STOCK_IN", quantity, strings.TrimSpace(note))
	if err == nil && s.productSvc != nil {
		s.productSvc.InvalidateCaches(ctx, productID)
	}
	return res, err
}

func (s *Service) StockOut(ctx context.Context, productID, userID uuid.UUID, quantity int, note string) (*StockResult, error) {
	if quantity <= 0 {
		return nil, ErrInvalidInput
	}
	res, err := s.repo.ApplyDelta(ctx, productID, userID, "STOCK_OUT", -quantity, strings.TrimSpace(note))
	if err == nil && s.productSvc != nil {
		s.productSvc.InvalidateCaches(ctx, productID)
	}
	return res, err
}

func (s *Service) Return(ctx context.Context, productID, userID uuid.UUID, quantity int, note string) (*StockResult, error) {
	if quantity <= 0 {
		return nil, ErrInvalidInput
	}
	res, err := s.repo.ApplyDelta(ctx, productID, userID, "RETURN", quantity, strings.TrimSpace(note))
	if err == nil && s.productSvc != nil {
		s.productSvc.InvalidateCaches(ctx, productID)
	}
	return res, err
}

func (s *Service) Adjust(ctx context.Context, productID, userID uuid.UUID, newQuantity int, reason string) (*StockResult, error) {
	reason = strings.TrimSpace(reason)
	if newQuantity < 0 || reason == "" {
		return nil, ErrInvalidInput
	}
	res, err := s.repo.Adjust(ctx, productID, userID, newQuantity, reason)
	if err == nil && s.productSvc != nil {
		s.productSvc.InvalidateCaches(ctx, productID)
	}
	return res, err
}

func (s *Service) ListMovements(ctx context.Context, productID, movementType string, limit int) ([]Movement, error) {
	return s.repo.ListMovements(ctx, productID, movementType, limit)
}

func (s *Service) Summary(ctx context.Context) (*Summary, error) {
	return s.repo.Summary(ctx)
}
