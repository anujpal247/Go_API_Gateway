package dto

type CreateRoleRequestDTO struct {
	Name        string `json:"name" validate:"required,min=2,max=20"`
	Description string `json:"description" validate:"required,min=2,max=20"`
}

type UpdateRoleRequestDTO struct {
	Name        string `json:"name" validate:"required,min=2,max=20"`
	Description string `json:"description" validate:"required,min=2,max=20"`
}
