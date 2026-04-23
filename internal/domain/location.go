package domain

import (
	"time"

	"github.com/google/uuid"
)

// Location represents a physical site that devices are grouped under.
type Location struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}
