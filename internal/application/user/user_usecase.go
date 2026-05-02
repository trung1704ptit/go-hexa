package user

import (
	"context"
	"time"

	"go-hexa/internal/domain"
	"go-hexa/internal/ports"

	"github.com/google/uuid"
)

// UserUsecase implements use cases for users.
type UserUsecase struct {
	repo  ports.UserRepository
	cache ports.CachePort
}

// NewUserUsecase wires dependencies through ports (hexagonal boundary).
func NewUserUsecase(repo ports.UserRepository, cache ports.CachePort) *UserUsecase {
	return &UserUsecase{repo: repo, cache: cache}
}

// CreateUser creates a user and invalidates list-related cache keys if needed.
func (u *UserUsecase) CreateUser(ctx context.Context, email, name string) (*domain.User, error) {
	now := time.Now().UTC()
	ent := &domain.User{
		ID:        uuid.New(),
		Email:     email,
		Name:      name,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := u.repo.Create(ctx, ent); err != nil {
		return nil, err
	}
	if u.cache != nil {
		_ = u.cache.Delete(ctx, "users:list:page:1") // best-effort cache bust
	}
	return ent, nil
}

// GetUser returns a user by ID.
func (u *UserUsecase) GetUser(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	return u.repo.GetByID(ctx, id)
}

// ListUsers returns a paginated list of users.
func (u *UserUsecase) ListUsers(ctx context.Context, limit, offset int) ([]domain.User, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	return u.repo.List(ctx, limit, offset)
}
