package domain

import (
	"time"

	"github.com/google/uuid"
)

// User is the core domain entity (independent of persistence or transport).
type User struct {
	ID        uuid.UUID
	Email     string
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
}
