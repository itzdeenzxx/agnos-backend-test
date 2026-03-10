package dto

import "time"

type StaffResponse struct {
	ID        string    `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Username  string    `json:"username" example:"john_doe"`
	Hospital  string    `json:"hospital" example:"hospital-a"`
	CreatedAt time.Time `json:"created_at"`
}

type LoginResponse struct {
	Token string `json:"token" example:"eyJhbGciOiJIUzI1..."`
}
