package request

import "github.com/google/uuid"

type CreateDevice struct {
	Name       string    `json:"name" validate:"required,min=2,max=100"`
	LocationID uuid.UUID `json:"location_id" validate:"required"`
	Status     string    `json:"status" validate:"required,oneof=online offline"`
}

type UpdateDevice struct {
	Name       string    `json:"name" validate:"omitempty,min=2,max=100"`
	LocationID uuid.UUID `json:"location_id" validate:"omitempty"`
	Status     string    `json:"status" validate:"omitempty,oneof=online offline"`
}
