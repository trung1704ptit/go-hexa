package ports

import (
	"context"

	"go-hexa/internal/domain"

	"github.com/google/uuid"
)

// UserRepository is the persistence port for users (implemented by Postgres, mocks, etc.).
type UserRepository interface {
	Create(ctx context.Context, u *domain.User) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
	List(ctx context.Context, limit, offset int) ([]domain.User, error)
}
