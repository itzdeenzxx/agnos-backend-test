package dto

type CreateStaffRequest struct {
	Username string `json:"username" validate:"required,min=3,max=100" example:"john_doe"`
	Password string `json:"password" validate:"required,min=8,max=72" example:"secureP@ss123"`
	Hospital string `json:"hospital" validate:"required,min=1,max=100" example:"hospital-a"`
}

type LoginRequest struct {
	Username string `json:"username" validate:"required" example:"john_doe"`
	Password string `json:"password" validate:"required" example:"secureP@ss123"`
	Hospital string `json:"hospital" validate:"required" example:"hospital-a"`
}
