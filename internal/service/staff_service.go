package service

import (
	"errors"

	"github.com/agnos-backend/internal/config"
	"github.com/agnos-backend/internal/dto"
	"github.com/agnos-backend/internal/models"
	"github.com/agnos-backend/internal/repository"
	"github.com/agnos-backend/internal/utils"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type StaffService interface {
	CreateStaff(req dto.CreateStaffRequest) (*dto.StaffResponse, error)
	Login(req dto.LoginRequest) (*dto.LoginResponse, error)
}

type staffService struct {
	repo   repository.StaffRepository
	cfg    *config.Config
	logger *zap.Logger
}

func NewStaffService(repo repository.StaffRepository, cfg *config.Config, logger *zap.Logger) StaffService {
	return &staffService{
		repo:   repo,
		cfg:    cfg,
		logger: logger,
	}
}

func (s *staffService) CreateStaff(req dto.CreateStaffRequest) (*dto.StaffResponse, error) {
	existing, err := s.repo.FindByUsername(req.Username)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		s.logger.Error("Failed to check existing username", zap.Error(err))
		return nil, errors.New("internal server error")
	}
	if existing != nil {
		return nil, errors.New("username already exists")
	}

	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		s.logger.Error("Failed to hash password", zap.Error(err))
		return nil, errors.New("internal server error")
	}

	staff := &models.Staff{
		Username:     req.Username,
		PasswordHash: hashedPassword,
		Hospital:     req.Hospital,
	}

	if err := s.repo.Create(staff); err != nil {
		s.logger.Error("Failed to create staff", zap.Error(err))
		return nil, errors.New("failed to create staff account")
	}

	s.logger.Info("Staff account created",
		zap.String("username", staff.Username),
		zap.String("hospital", staff.Hospital),
	)

	return &dto.StaffResponse{
		ID:        staff.ID.String(),
		Username:  staff.Username,
		Hospital:  staff.Hospital,
		CreatedAt: staff.CreatedAt,
	}, nil
}

func (s *staffService) Login(req dto.LoginRequest) (*dto.LoginResponse, error) {
	staff, err := s.repo.FindByUsername(req.Username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("invalid credentials")
		}
		s.logger.Error("Failed to find staff", zap.Error(err))
		return nil, errors.New("internal server error")
	}

	if !utils.CheckPassword(req.Password, staff.PasswordHash) {
		return nil, errors.New("invalid credentials")
	}

	if staff.Hospital != req.Hospital {
		return nil, errors.New("invalid credentials")
	}

	token, err := utils.GenerateToken(staff.ID.String(), staff.Hospital, s.cfg.JWTSecret)
	if err != nil {
		s.logger.Error("Failed to generate token", zap.Error(err))
		return nil, errors.New("internal server error")
	}

	s.logger.Info("Staff logged in", zap.String("username", staff.Username))

	return &dto.LoginResponse{Token: token}, nil
}
