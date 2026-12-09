package supplier

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
)

var ErrInvalidInput = errors.New("invalid supplier input")

// Service implements supplier business logic.
type Service struct {
	repo *Repository
}

// NewService creates a supplier Service.
func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, includeInactive bool) ([]Supplier, error) {
	return s.repo.List(ctx, includeInactive)
}

func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*Supplier, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) Create(ctx context.Context, name, email, phone, address, contactPerson string) (*Supplier, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, ErrInvalidInput
	}
	return s.repo.Create(ctx, name, strings.TrimSpace(email), strings.TrimSpace(phone), strings.TrimSpace(address), strings.TrimSpace(contactPerson))
}

func (s *Service) Update(ctx context.Context, id uuid.UUID, name, email, phone, address, contactPerson string) (*Supplier, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, ErrInvalidInput
	}
	return s.repo.Update(ctx, id, name, strings.TrimSpace(email), strings.TrimSpace(phone), strings.TrimSpace(address), strings.TrimSpace(contactPerson))
}

func (s *Service) Deactivate(ctx context.Context, id uuid.UUID) error {
	return s.repo.Deactivate(ctx, id)
}
