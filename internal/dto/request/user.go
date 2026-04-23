package request

import "github.com/google/uuid"

type CreateUser struct {
	Name        string      `json:"name" validate:"required,min=2,max=100"`
	Email       string      `json:"email" validate:"required,email"`
	Password    string      `json:"password" validate:"required,min=6"`
	Role        string      `json:"role" validate:"required,oneof=admin staff"`
	LocationIDs []uuid.UUID `json:"location_ids" validate:"required,min=1"`
}

type UpdateUser struct {
	Name        string      `json:"name" validate:"omitempty,min=2,max=100"`
	Password    string      `json:"password" validate:"omitempty,min=6"`
	Role        string      `json:"role" validate:"omitempty,oneof=admin staff"`
	LocationIDs []uuid.UUID `json:"location_ids" validate:"omitempty,min=1"`
}
