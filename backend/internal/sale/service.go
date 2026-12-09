package sale

import (
	"context"
	"errors"

	"github.com/amu-muha/stockpilot/internal/product"
	"github.com/google/uuid"
)

var (
	ErrInvalidInput = errors.New("invalid sale input")
	ErrForbidden    = errors.New("forbidden")
)

// Service implements sales business logic and cache invalidation.
type Service struct {
	repo       *Repository
	productSvc *product.Service
}

// NewService creates a sale Service.
func NewService(repo *Repository, productSvc *product.Service) *Service {
	return &Service{repo: repo, productSvc: productSvc}
}

// CalculateTotal computes total from unit prices and quantities (used for unit testing & verification).
func CalculateTotal(items []struct {
	UnitPrice float64
	Quantity  int
}) float64 {
	var total float64
	for _, it := range items {
		if it.Quantity <= 0 || it.UnitPrice < 0 {
			continue
		}
		total += roundMoney(it.UnitPrice * float64(it.Quantity))
	}
	return roundMoney(total)
}

func (s *Service) Create(ctx context.Context, userID uuid.UUID, items []CheckoutItem) (*Sale, error) {
	if len(items) == 0 {
		return nil, ErrInvalidInput
	}
	for _, it := range items {
		if it.ProductID == uuid.Nil || it.Quantity <= 0 {
			return nil, ErrInvalidInput
		}
	}

	sale, err := s.repo.CreateAtomic(ctx, userID, items)
	if err == nil && s.productSvc != nil {
		for _, it := range sale.Items {
			s.productSvc.InvalidateCaches(ctx, it.ProductID)
		}
	}
	return sale, err
}

func (s *Service) List(ctx context.Context, limit int) ([]Sale, error) {
	return s.repo.List(ctx, limit)
}

func (s *Service) GetByID(ctx context.Context, saleID, requesterID uuid.UUID, requesterRole string) (*Sale, error) {
	sale, err := s.repo.GetByID(ctx, saleID)
	if err != nil {
		return nil, err
	}
	if requesterRole == "STAFF" && sale.UserID != requesterID {
		return nil, ErrForbidden
	}
	return sale, nil
}

func (s *Service) GetItems(ctx context.Context, saleID, requesterID uuid.UUID, requesterRole string) ([]SaleItem, error) {
	sale, err := s.GetByID(ctx, saleID, requesterID, requesterRole)
	if err != nil {
		return nil, err
	}
	return sale.Items, nil
}

func (s *Service) Cancel(ctx context.Context, saleID, actorUserID uuid.UUID) (*Sale, error) {
	sale, affectedProducts, err := s.repo.CancelAtomic(ctx, saleID, actorUserID)
	if err == nil && s.productSvc != nil {
		for _, pid := range affectedProducts {
			s.productSvc.InvalidateCaches(ctx, pid)
		}
	}
	return sale, err
}
