package user

import (
	"context"
	"testing"
	"time"

	"go-hexa/internal/domain"
	"go-hexa/internal/ports"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type fakeUserRepo struct {
	users map[uuid.UUID]domain.User
	err   error
}

func (f *fakeUserRepo) Create(ctx context.Context, u *domain.User) error {
	if f.err != nil {
		return f.err
	}
	if f.users == nil {
		f.users = make(map[uuid.UUID]domain.User)
	}
	f.users[u.ID] = *u
	return nil
}

func (f *fakeUserRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	if f.err != nil {
		return nil, f.err
	}
	u, ok := f.users[id]
	if !ok {
		return nil, ports.ErrNotFound
	}
	return &u, nil
}

func (f *fakeUserRepo) List(ctx context.Context, limit, offset int) ([]domain.User, error) {
	if f.err != nil {
		return nil, f.err
	}
	out := make([]domain.User, 0, len(f.users))
	for _, u := range f.users {
		out = append(out, u)
	}
	return out, nil
}

type fakeCache struct {
	deleted []string
}

func (f *fakeCache) Get(ctx context.Context, key string) (string, error) {
	return "", nil
}

func (f *fakeCache) Set(ctx context.Context, key string, value string, ttlSeconds int) error {
	return nil
}

func (f *fakeCache) Delete(ctx context.Context, key string) error {
	f.deleted = append(f.deleted, key)
	return nil
}

func TestUserUsecase_CreateUser(t *testing.T) {
	repo := &fakeUserRepo{}
	cache := &fakeCache{}
	uc := NewUserUsecase(repo, cache)

	u, err := uc.CreateUser(context.Background(), "a@b.com", "Alice")
	require.NoError(t, err)
	require.Equal(t, "a@b.com", u.Email)
	require.NotEqual(t, uuid.Nil, u.ID)
	require.Contains(t, cache.deleted, "users:list:page:1")
}

func TestUserUsecase_ListUsers_DefaultLimit(t *testing.T) {
	repo := &fakeUserRepo{users: make(map[uuid.UUID]domain.User)}
	id := uuid.New()
	repo.users[id] = domain.User{
		ID: id, Email: "x@y.com", Name: "Bob",
		CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}
	uc := NewUserUsecase(repo, nil)

	users, err := uc.ListUsers(context.Background(), 0, 0)
	require.NoError(t, err)
	require.Len(t, users, 1)
}
