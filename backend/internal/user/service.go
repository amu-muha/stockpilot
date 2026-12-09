package user

import (
	"context"
	"errors"
	"net/mail"
	"slices"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidInput = errors.New("invalid user input")
	ValidRoles      = []string{"ADMIN", "MANAGER", "STAFF"}
)

// Service implements user management business logic.
type Service struct {
	repo *Repository
}

// NewService creates a user Service.
func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context) ([]User, error) {
	return s.repo.List(ctx)
}

func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*User, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) Create(ctx context.Context, name, email, password, role string) (*User, error) {
	name = strings.TrimSpace(name)
	email = strings.ToLower(strings.TrimSpace(email))
	role = strings.ToUpper(strings.TrimSpace(role))

	if name == "" || !isValidEmail(email) || len(password) < 8 || !slices.Contains(ValidRoles, role) {
		return nil, ErrInvalidInput
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	return s.repo.Create(ctx, name, email, string(hash), role)
}

func (s *Service) Update(ctx context.Context, id uuid.UUID, name, email string) (*User, error) {
	name = strings.TrimSpace(name)
	email = strings.ToLower(strings.TrimSpace(email))
	if name == "" || !isValidEmail(email) {
		return nil, ErrInvalidInput
	}
	return s.repo.Update(ctx, id, name, email)
}

func (s *Service) UpdateRole(ctx context.Context, id uuid.UUID, role string) (*User, error) {
	role = strings.ToUpper(strings.TrimSpace(role))
	if !slices.Contains(ValidRoles, role) {
		return nil, ErrInvalidInput
	}
	return s.repo.UpdateRole(ctx, id, role)
}

func (s *Service) UpdateStatus(ctx context.Context, id uuid.UUID, isActive bool) (*User, error) {
	return s.repo.UpdateStatus(ctx, id, isActive)
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID) (bool, error) {
	return s.repo.SoftDeleteOrRemove(ctx, id)
}

func isValidEmail(email string) bool {
	if email == "" || len(email) > 254 {
		return false
	}
	_, err := mail.ParseAddress(email)
	return err == nil
}
