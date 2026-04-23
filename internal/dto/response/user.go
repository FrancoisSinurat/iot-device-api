package response

import (
	"iot-device-api/internal/domain"
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID  `json:"id"`
	Name      string     `json:"name"`
	Email     string     `json:"email"`
	Role      string     `json:"role"`
	Locations []Location `json:"locations,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

func NewUser(user domain.User) User {
	return User{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		Role:      user.Role,
		Locations: NewLocations(user.Locations),
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}

func NewUsers(users []domain.User) []User {
	out := make([]User, 0, len(users))
	for _, user := range users {
		out = append(out, NewUser(user))
	}
	return out
}
