package tests

import (
	"context"
	"testing"

	"github.com/agnos-backend/internal/client"
	"github.com/agnos-backend/internal/dto"
	"github.com/agnos-backend/internal/models"
	"github.com/agnos-backend/internal/repository"
	"github.com/agnos-backend/internal/service"
	"github.com/agnos-backend/internal/utils"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type MockPatientRepository struct {
	mock.Mock
}

func (m *MockPatientRepository) Create(patient *models.Patient) error {
	args := m.Called(patient)
	return args.Error(0)
}

func (m *MockPatientRepository) Search(params repository.PatientSearchParams) ([]models.Patient, int64, error) {
	args := m.Called(params)
	return args.Get(0).([]models.Patient), args.Get(1).(int64), args.Error(2)
}

func (m *MockPatientRepository) FindByNationalIDAndHospital(nationalID, hospital string) (*models.Patient, error) {
	args := m.Called(nationalID, hospital)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Patient), args.Error(1)
}

func (m *MockPatientRepository) FindByPassportIDAndHospital(passportID, hospital string) (*models.Patient, error) {
	args := m.Called(passportID, hospital)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Patient), args.Error(1)
}

type MockHospitalClient struct {
	mock.Mock
}

func (m *MockHospitalClient) SearchPatient(ctx context.Context, searchID string) (*client.ExternalPatient, error) {
	args := m.Called(ctx, searchID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*client.ExternalPatient), args.Error(1)
}

func TestSearchPatientAuthorized(t *testing.T) {
	mockRepo := new(MockPatientRepository)
	mockClient := new(MockHospitalClient)
	logger, _ := zap.NewDevelopment()
	svc := service.NewPatientService(mockRepo, mockClient, logger)

	hospital := "hospital-a"
	patientID := uuid.New()

	patients := []models.Patient{
		{
			ID:          patientID,
			FirstNameTH: "สมชาย",
			LastNameTH:  "ใจดี",
			NationalID:  "1234567890123",
			Hospital:    hospital,
			PatientHN:   "HN0001",
		},
	}

	mockRepo.On("Search", mock.MatchedBy(func(params repository.PatientSearchParams) bool {
		return params.Hospital == hospital && params.NationalID == "1234567890123"
	})).Return(patients, int64(1), nil)

	req := dto.SearchPatientRequest{
		NationalID: "1234567890123",
		Page:       1,
		Limit:      10,
	}

	resp, err := svc.SearchPatients(context.Background(), req, hospital)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, 1, len(resp.Patients))
	assert.Equal(t, "สมชาย", resp.Patients[0].FirstNameTH)
	assert.Equal(t, hospital, resp.Patients[0].Hospital)
	assert.Equal(t, int64(1), resp.TotalCount)

	mockRepo.AssertExpectations(t)
}

func TestSearchPatientUnauthorized(t *testing.T) {
	mockRepo := new(MockPatientRepository)
	mockClient := new(MockHospitalClient)
	logger, _ := zap.NewDevelopment()
	svc := service.NewPatientService(mockRepo, mockClient, logger)

	staffHospital := "hospital-b"

	mockRepo.On("Search", mock.MatchedBy(func(params repository.PatientSearchParams) bool {
		return params.Hospital == staffHospital
	})).Return([]models.Patient{}, int64(0), nil)

	mockClient.On("SearchPatient", mock.Anything, "1234567890123").Return(nil, nil)

	req := dto.SearchPatientRequest{
		NationalID: "1234567890123",
		Page:       1,
		Limit:      10,
	}

	resp, err := svc.SearchPatients(context.Background(), req, staffHospital)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, 0, len(resp.Patients))
	assert.Equal(t, int64(0), resp.TotalCount)

	mockRepo.AssertExpectations(t)
	mockClient.AssertExpectations(t)
}

func TestSearchPatientFetchesFromExternalAPI(t *testing.T) {
	mockRepo := new(MockPatientRepository)
	mockClient := new(MockHospitalClient)
	logger, _ := zap.NewDevelopment()
	svc := service.NewPatientService(mockRepo, mockClient, logger)

	hospital := "hospital-a"

	mockRepo.On("Search", mock.MatchedBy(func(params repository.PatientSearchParams) bool {
		return params.Hospital == hospital
	})).Return([]models.Patient{}, int64(0), nil)

	externalPatient := &client.ExternalPatient{
		FirstNameTH: "สมหญิง",
		LastNameTH:  "รักดี",
		NationalID:  "9876543210123",
		PatientHN:   "HN0002",
		Gender:      "female",
	}
	mockClient.On("SearchPatient", mock.Anything, "9876543210123").Return(externalPatient, nil)

	mockRepo.On("FindByNationalIDAndHospital", "9876543210123", hospital).Return(nil, gorm.ErrRecordNotFound)

	mockRepo.On("Create", mock.AnythingOfType("*models.Patient")).
		Run(func(args mock.Arguments) {
			patient := args.Get(0).(*models.Patient)
			patient.ID = uuid.New()
		}).
		Return(nil)

	req := dto.SearchPatientRequest{
		NationalID: "9876543210123",
		Page:       1,
		Limit:      10,
	}

	resp, err := svc.SearchPatients(context.Background(), req, hospital)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, 1, len(resp.Patients))
	assert.Equal(t, "สมหญิง", resp.Patients[0].FirstNameTH)

	mockRepo.AssertExpectations(t)
	mockClient.AssertExpectations(t)
}

func TestSearchPatientWithPagination(t *testing.T) {
	mockRepo := new(MockPatientRepository)
	mockClient := new(MockHospitalClient)
	logger, _ := zap.NewDevelopment()
	svc := service.NewPatientService(mockRepo, mockClient, logger)

	hospital := "hospital-a"

	mockRepo.On("Search", mock.MatchedBy(func(params repository.PatientSearchParams) bool {
		pagination := utils.NewPagination(2, 5)
		return params.Hospital == hospital &&
			params.Pagination.Page == pagination.Page &&
			params.Pagination.Limit == pagination.Limit &&
			params.Pagination.Offset == pagination.Offset
	})).Return([]models.Patient{}, int64(12), nil)

	req := dto.SearchPatientRequest{
		Page:  2,
		Limit: 5,
	}

	resp, err := svc.SearchPatients(context.Background(), req, hospital)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, 2, resp.Page)
	assert.Equal(t, 5, resp.Limit)
	assert.Equal(t, int64(12), resp.TotalCount)

	mockRepo.AssertExpectations(t)
}
