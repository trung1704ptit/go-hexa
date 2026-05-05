package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go-hexa/internal/domain"
	"go-hexa/internal/ports"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// UserRepository implements ports.UserRepository using PostgreSQL.
type UserRepository struct {
	db *gorm.DB
}

// NewUserRepository constructs a UserRepository.
func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

var _ ports.UserRepository = (*UserRepository)(nil)

type userRecord struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	Email     string    `gorm:"type:text;not null;uniqueIndex"`
	Name      string    `gorm:"type:text;not null"`
	CreatedAt time.Time `gorm:"type:timestamptz;not null"`
	UpdatedAt time.Time `gorm:"type:timestamptz;not null"`
}

func (userRecord) TableName() string { return "users" }

// Create inserts a new user.
func (r *UserRepository) Create(ctx context.Context, u *domain.User) error {
	rec := userRecord{
		ID:        u.ID,
		Email:     u.Email,
		Name:      u.Name,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
	if err := r.db.WithContext(ctx).Create(&rec).Error; err != nil {
		return fmt.Errorf("insert user: %w", err)
	}
	return nil
}

// GetByID loads a user by primary key.
func (r *UserRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	var rec userRecord
	err := r.db.WithContext(ctx).First(&rec, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("get user: %w", ports.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	return &domain.User{
		ID:        rec.ID,
		Email:     rec.Email,
		Name:      rec.Name,
		CreatedAt: rec.CreatedAt,
		UpdatedAt: rec.UpdatedAt,
	}, nil
}

// List returns users with pagination.
func (r *UserRepository) List(ctx context.Context, limit, offset int) ([]domain.User, error) {
	var recs []userRecord
	if err := r.db.WithContext(ctx).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&recs).Error; err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	out := make([]domain.User, 0, len(recs))
	for i := range recs {
		out = append(out, domain.User{
			ID:        recs[i].ID,
			Email:     recs[i].Email,
			Name:      recs[i].Name,
			CreatedAt: recs[i].CreatedAt,
			UpdatedAt: recs[i].UpdatedAt,
		})
	}
	return out, nil
}
