package repository

import (
	"github.com/agnos-backend/internal/models"
	"github.com/agnos-backend/internal/utils"
	"gorm.io/gorm"
)

type PatientRepository interface {
	Create(patient *models.Patient) error
	Search(params PatientSearchParams) ([]models.Patient, int64, error)
	FindByNationalIDAndHospital(nationalID, hospital string) (*models.Patient, error)
	FindByPassportIDAndHospital(passportID, hospital string) (*models.Patient, error)
}

type PatientSearchParams struct {
	NationalID  string
	PassportID  string
	FirstName   string
	MiddleName  string
	LastName    string
	DateOfBirth string
	PhoneNumber string
	Email       string
	Hospital    string
	Pagination  utils.PaginationParams
}

type patientRepository struct {
	db *gorm.DB
}

func NewPatientRepository(db *gorm.DB) PatientRepository {
	return &patientRepository{db: db}
}

func (r *patientRepository) Create(patient *models.Patient) error {
	return r.db.Create(patient).Error
}

func (r *patientRepository) Search(params PatientSearchParams) ([]models.Patient, int64, error) {
	var patients []models.Patient
	var totalCount int64

	query := r.db.Model(&models.Patient{})

	query = query.Where("hospital = ?", params.Hospital)

	if params.NationalID != "" {
		query = query.Where("national_id = ?", params.NationalID)
	}
	if params.PassportID != "" {
		query = query.Where("passport_id = ?", params.PassportID)
	}
	if params.FirstName != "" {
		query = query.Where("(first_name_th ILIKE ? OR first_name_en ILIKE ?)", "%"+params.FirstName+"%", "%"+params.FirstName+"%")
	}
	if params.MiddleName != "" {
		query = query.Where("(middle_name_th ILIKE ? OR middle_name_en ILIKE ?)", "%"+params.MiddleName+"%", "%"+params.MiddleName+"%")
	}
	if params.LastName != "" {
		query = query.Where("(last_name_th ILIKE ? OR last_name_en ILIKE ?)", "%"+params.LastName+"%", "%"+params.LastName+"%")
	}
	if params.DateOfBirth != "" {
		query = query.Where("date_of_birth = ?", params.DateOfBirth)
	}
	if params.PhoneNumber != "" {
		query = query.Where("phone_number = ?", params.PhoneNumber)
	}
	if params.Email != "" {
		query = query.Where("email = ?", params.Email)
	}

	if err := query.Count(&totalCount).Error; err != nil {
		return nil, 0, err
	}

	err := query.
		Offset(params.Pagination.Offset).
		Limit(params.Pagination.Limit).
		Order("created_at DESC").
		Find(&patients).Error

	return patients, totalCount, err
}

func (r *patientRepository) FindByNationalIDAndHospital(nationalID, hospital string) (*models.Patient, error) {
	var patient models.Patient
	err := r.db.Where("national_id = ? AND hospital = ?", nationalID, hospital).First(&patient).Error
	if err != nil {
		return nil, err
	}
	return &patient, nil
}

func (r *patientRepository) FindByPassportIDAndHospital(passportID, hospital string) (*models.Patient, error) {
	var patient models.Patient
	err := r.db.Where("passport_id = ? AND hospital = ?", passportID, hospital).First(&patient).Error
	if err != nil {
		return nil, err
	}
	return &patient, nil
}
