package service

import (
	"context"
	"errors"

	"github.com/agnos-backend/internal/client"
	"github.com/agnos-backend/internal/dto"
	"github.com/agnos-backend/internal/models"
	"github.com/agnos-backend/internal/repository"
	"github.com/agnos-backend/internal/utils"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type PatientService interface {
	SearchPatients(ctx context.Context, req dto.SearchPatientRequest, hospital string) (*dto.PaginatedPatientResponse, error)
}

type patientService struct {
	repo           repository.PatientRepository
	hospitalClient client.HospitalClient
	logger         *zap.Logger
}

func NewPatientService(repo repository.PatientRepository, hospitalClient client.HospitalClient, logger *zap.Logger) PatientService {
	return &patientService{
		repo:           repo,
		hospitalClient: hospitalClient,
		logger:         logger,
	}
}

func (s *patientService) SearchPatients(ctx context.Context, req dto.SearchPatientRequest, hospital string) (*dto.PaginatedPatientResponse, error) {
	pagination := utils.NewPagination(req.Page, req.Limit)

	searchParams := repository.PatientSearchParams{
		NationalID:  req.NationalID,
		PassportID:  req.PassportID,
		FirstName:   req.FirstName,
		MiddleName:  req.MiddleName,
		LastName:    req.LastName,
		DateOfBirth: req.DateOfBirth,
		PhoneNumber: req.PhoneNumber,
		Email:       req.Email,
		Hospital:    hospital,
		Pagination:  pagination,
	}

	patients, totalCount, err := s.repo.Search(searchParams)
	if err != nil {
		s.logger.Error("Failed to search patients locally", zap.Error(err))
		return nil, errors.New("failed to search patients")
	}

	if totalCount == 0 && (req.NationalID != "" || req.PassportID != "") {
		s.logger.Info("No local results, calling external hospital API")
		patient, err := s.fetchFromExternalAPI(ctx, req, hospital)
		if err != nil {
			s.logger.Warn("External API call failed", zap.Error(err))
		}
		if patient != nil {
			patients = []models.Patient{*patient}
			totalCount = 1
		}
	}

	response := &dto.PaginatedPatientResponse{
		Patients:   toPatientResponses(patients),
		Page:       pagination.Page,
		Limit:      pagination.Limit,
		TotalCount: totalCount,
	}

	return response, nil
}

func (s *patientService) fetchFromExternalAPI(ctx context.Context, req dto.SearchPatientRequest, hospital string) (*models.Patient, error) {
	searchID := req.NationalID
	if searchID == "" {
		searchID = req.PassportID
	}

	externalPatient, err := s.hospitalClient.SearchPatient(ctx, searchID)
	if err != nil {
		return nil, err
	}
	if externalPatient == nil {
		return nil, nil
	}

	if externalPatient.NationalID != "" {
		existing, err := s.repo.FindByNationalIDAndHospital(externalPatient.NationalID, hospital)
		if err == nil && existing != nil {
			return existing, nil
		}
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
	}

	patient := &models.Patient{
		FirstNameTH:  externalPatient.FirstNameTH,
		MiddleNameTH: externalPatient.MiddleNameTH,
		LastNameTH:   externalPatient.LastNameTH,
		FirstNameEN:  externalPatient.FirstNameEN,
		MiddleNameEN: externalPatient.MiddleNameEN,
		LastNameEN:   externalPatient.LastNameEN,
		NationalID:   externalPatient.NationalID,
		PassportID:   externalPatient.PassportID,
		PhoneNumber:  externalPatient.PhoneNumber,
		Email:        externalPatient.Email,
		DateOfBirth:  externalPatient.DateOfBirth,
		Gender:       externalPatient.Gender,
		Hospital:     hospital,
		PatientHN:    externalPatient.PatientHN,
	}

	if err := s.repo.Create(patient); err != nil {
		s.logger.Error("Failed to cache patient locally", zap.Error(err))
		return nil, err
	}

	s.logger.Info("Patient cached locally from external API",
		zap.String("patient_hn", patient.PatientHN),
		zap.String("hospital", hospital),
	)

	return patient, nil
}

func toPatientResponses(patients []models.Patient) []dto.PatientResponse {
	responses := make([]dto.PatientResponse, 0, len(patients))
	for _, p := range patients {
		responses = append(responses, dto.PatientResponse{
			ID:           p.ID.String(),
			FirstNameTH:  p.FirstNameTH,
			MiddleNameTH: p.MiddleNameTH,
			LastNameTH:   p.LastNameTH,
			FirstNameEN:  p.FirstNameEN,
			MiddleNameEN: p.MiddleNameEN,
			LastNameEN:   p.LastNameEN,
			NationalID:   p.NationalID,
			PassportID:   p.PassportID,
			PhoneNumber:  p.PhoneNumber,
			Email:        p.Email,
			DateOfBirth:  p.DateOfBirth,
			Gender:       p.Gender,
			Hospital:     p.Hospital,
			PatientHN:    p.PatientHN,
		})
	}
	return responses
}
