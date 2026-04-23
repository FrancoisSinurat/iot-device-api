package domain

import (
	"time"

	"github.com/google/uuid"
)

// DeviceStatus constants.
const (
	StatusOnline  = "online"
	StatusOffline = "offline"
)

type Device struct {
	ID         uuid.UUID `json:"id"`
	Name       string    `json:"name"`
	LocationID uuid.UUID `json:"location_id"`
	Location   *Location `json:"location,omitempty"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type DeviceFilter struct {
	LocationIDs []uuid.UUID 
	Status      string
}
