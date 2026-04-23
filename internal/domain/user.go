package domain

import (
	"time"

	"github.com/google/uuid"
)

// Role constants.
const (
	RoleAdmin = "admin"
	RoleStaff = "staff"
)

// User is the core user entity.
type User struct {
	ID        uuid.UUID  `json:"id"`
	Name      string     `json:"name"`
	Email     string     `json:"email"`
	Password  string     `json:"-"` // never serialised
	Role      string     `json:"role"`
	Locations []Location `json:"locations,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}
