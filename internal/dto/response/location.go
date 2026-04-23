package response

import (
	"iot-device-api/internal/domain"
	"time"

	"github.com/google/uuid"
)

type Location struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

func NewLocation(loc domain.Location) Location {
	return Location{
		ID:        loc.ID,
		Name:      loc.Name,
		CreatedAt: loc.CreatedAt,
	}
}

func NewLocations(locs []domain.Location) []Location {
	out := make([]Location, 0, len(locs))
	for _, loc := range locs {
		out = append(out, NewLocation(loc))
	}
	return out
}
