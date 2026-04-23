package response

import (
	"iot-device-api/internal/domain"
	"time"

	"github.com/google/uuid"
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

func NewDevice(device domain.Device) Device {
	var loc *Location
	if device.Location != nil {
		mapped := NewLocation(*device.Location)
		loc = &mapped
	}

	return Device{
		ID:         device.ID,
		Name:       device.Name,
		LocationID: device.LocationID,
		Location:   loc,
		Status:     device.Status,
		CreatedAt:  device.CreatedAt,
		UpdatedAt:  device.UpdatedAt,
	}
}

func NewDevices(devices []domain.Device) []Device {
	out := make([]Device, 0, len(devices))
	for _, device := range devices {
		out = append(out, NewDevice(device))
	}
	return out
}
