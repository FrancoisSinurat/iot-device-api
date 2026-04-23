package request

type CreateLocation struct {
	Name string `json:"name" validate:"required,min=2,max=100"`
}

type UpdateLocation struct {
	Name string `json:"name" validate:"required,min=2,max=100"`
}
