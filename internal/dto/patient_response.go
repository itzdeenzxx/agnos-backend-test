package dto

type PatientResponse struct {
	ID           string `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	FirstNameTH  string `json:"first_name_th" example:"สมชาย"`
	MiddleNameTH string `json:"middle_name_th,omitempty" example:""`
	LastNameTH   string `json:"last_name_th" example:"ใจดี"`
	FirstNameEN  string `json:"first_name_en,omitempty" example:"Somchai"`
	MiddleNameEN string `json:"middle_name_en,omitempty" example:""`
	LastNameEN   string `json:"last_name_en,omitempty" example:"Jaidee"`
	NationalID  string `json:"national_id" example:"1234567890123"`
	PassportID  string `json:"passport_id" example:"AB1234567"`
	PhoneNumber string `json:"phone_number" example:"0812345678"`
	Email       string `json:"email" example:"somchai@example.com"`
	DateOfBirth string `json:"date_of_birth" example:"1990-01-15"`
	Gender      string `json:"gender" example:"male"`
	Hospital    string `json:"hospital" example:"hospital-a"`
	PatientHN   string `json:"patient_hn" example:"HN0001"`
}

type PaginatedPatientResponse struct {
	Patients   []PatientResponse `json:"patients"`
	Page       int               `json:"page" example:"1"`
	Limit      int               `json:"limit" example:"10"`
	TotalCount int64             `json:"total_count" example:"25"`
}
