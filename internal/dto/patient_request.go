package dto

type SearchPatientRequest struct {
	NationalID  string `json:"national_id,omitempty" example:"1234567890123"`
	PassportID  string `json:"passport_id,omitempty" example:"AB1234567"`
	FirstName   string `json:"first_name,omitempty" example:"สมชาย"`
	MiddleName  string `json:"middle_name,omitempty" example:""`
	LastName    string `json:"last_name,omitempty" example:"ใจดี"`
	DateOfBirth string `json:"date_of_birth,omitempty" example:"1990-01-15"`
	PhoneNumber string `json:"phone_number,omitempty" example:"0812345678"`
	Email       string `json:"email,omitempty" example:"somchai@example.com"`
	Page        int    `json:"page,omitempty" example:"1"`
	Limit       int    `json:"limit,omitempty" example:"10"`
}
