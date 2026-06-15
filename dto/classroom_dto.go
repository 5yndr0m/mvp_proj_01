package dto

type ClassroomRequest struct {
	Name     string `json:"name" validate:"required"`
	Capacity int    `json:"capacity" validate:"required,gt=0"`
	IsUsable bool   `json:"is_usable"`
}
